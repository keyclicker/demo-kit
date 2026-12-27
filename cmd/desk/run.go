package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	flag "github.com/spf13/pflag"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/keyclicker/demo-kit/internal/encode"
)

const background = "#2b2f36"

// cmdRun is the main process of a desk-N unit: it runs Xvnc, xfwm4 and
// the display's sink, registers the token, and exits once its owner does.
// Recording is desk-rec-N's job (rec.go). `desk cleanup` undoes it on stop.
func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	ownerArg := fs.String("owner", "", "owning process, PID:START")
	fs.Parse(args)
	args = fs.Args()

	if len(args) != 2 {
		return errors.New("usage: desk run --owner PID:START N WxH")
	}

	owner, err := parseOwnerArg(*ownerArg)
	if err != nil {
		return err
	}

	n, err := parseDisplay(args[0])
	if err != nil {
		return err
	}

	size := args[1]
	if !sizeRE.MatchString(size) {
		return fmt.Errorf("size %q: want WxH", size)
	}

	display := ":" + strconv.Itoa(n)

	// ---- X authority ----

	// Agents' clients read ~/.Xauthority by default, so the cookie goes
	// there; Xvnc gets its own copy in the private runtime dir.
	userAuth, err := xauthority(display)
	if err != nil {
		return err
	}
	serverAuth := serverAuthPath(n)

	// For the whole process: xgb (maximize.go) and children alike
	if err := os.Setenv("XAUTHORITY", userAuth); err != nil {
		return err
	}

	cookie := make([]byte, 16)
	rand.Read(cookie)

	add := fmt.Sprintf("add %s MIT-MAGIC-COOKIE-1 %s", display,
		hex.EncodeToString(cookie))
	for _, file := range []string{serverAuth, userAuth} {
		if err := xauth(file, add); err != nil {
			return err
		}
	}

	// ---- X server ----

	xvncArgs := []string{display, "-auth", serverAuth,
		"-geometry", size, "-depth", "24"}

	// GPU buffers from apps through DRI3, so GL never hits llvmpipe
	if node := xvncRenderNode(); node != "" {
		xvncArgs = append(xvncArgs, "-rendernode", node)
	}

	xvncArgs = append(xvncArgs,
		"-localhost", "-rfbport", strconv.Itoa(basePort+n),
		"-SecurityTypes", "None", "-AlwaysShared",
		"-desktop", "desk "+display,

		// Deskview gates keyboard and pointer input per connection.
		// Keep clipboard writes and remote resizing off for everyone.
		"-AcceptCutText=0", "-AcceptSetDesktopSize=0",
	)

	xvnc := exec.Command(xvncBinary(), xvncArgs...)
	xvnc.Stdout = os.Stderr
	xvnc.Stderr = os.Stderr

	if err := xvnc.Start(); err != nil {
		return err
	}

	exited := make(chan error, 1)
	go func() { exited <- xvnc.Wait() }()

	if err := waitForServer(n, exited); err != nil {
		return err
	}

	// ---- Session ----

	env := append(os.Environ(), "DISPLAY="+display)

	root := exec.Command("xsetroot", "-solid", background)
	root.Env = env
	if err := root.Run(); err != nil {
		log.Printf("xsetroot: %v", err)
	}

	// desk.wm; keep compositing off: Xvnc's DRI3 path glitches under
	// compositors. Systemd reaps it with the unit's cgroup.
	wm := exec.Command(cfg.Desk.WM[0], cfg.Desk.WM[1:]...)
	wm.Env = env
	if err := wm.Start(); err != nil {
		log.Printf("%s: %v", cfg.Desk.WM[0], err)
	}

	// Listed apps open maximized (maximize.go)
	go func() {
		if err := maximizeNew(display); err != nil {
			log.Printf("maximize: %v", err)
		}
	}()

	// ---- Frame clock ----

	clock, err := holdFrameClock(basePort + n)
	if err != nil {
		log.Printf("frame clock: %v (vsynced apps run at 1 fps)", err)
	} else {
		defer clock.Close()
	}

	// ---- Sound ----

	// No sink is no reason to lose the desktop: recordings go silent
	if err := startSink(n); err != nil {
		log.Printf("sound: %v (recordings without it)", err)
	}

	stopAll := func() {
		xvnc.Process.Signal(syscall.SIGTERM)
		<-exited
	}

	// ---- Register ----

	if err := writeToken(n, owner); err != nil {
		stopAll()
		return err
	}

	if err := notify("READY=1"); err != nil {
		return err
	}

	// ---- Wait ----

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	ownerGone := make(chan struct{})
	go watchOwner(owner, ownerGone)

	select {
	case <-stop:
		stopAll()
		return nil

	case <-ownerGone:
		log.Printf("owner %s exited, closing", owner)

		// The recording first: After= orders only stop jobs, and this
		// exit isn't one. Blocks until its video is joined. Unsure if
		// it runs: stop it anyway, a lost video is worse than a log.
		alive, err := unitAlive(recUnitName(n))
		if err != nil {
			log.Print(err)
		}

		if alive || err != nil {
			rec := exec.Command("systemctl", "--user", "stop",
				recUnitName(n))
			if err := rec.Run(); err != nil {
				log.Printf("stop %s: %v", recUnitName(n), err)
			}
		}

		stopAll()
		return nil

	case err := <-exited:
		return fmt.Errorf("Xtigervnc exited: %v", err)
	}
}

// waitForServer blocks until display n accepts connections, or fails
// when Xvnc exits or takes too long.
func waitForServer(n int, exited <-chan error) error {
	socket := fmt.Sprintf("/tmp/.X11-unix/X%d", n)
	deadline := time.After(15 * time.Second)

	for !exists(socket) {
		select {
		case err := <-exited:
			return fmt.Errorf("Xtigervnc exited during startup: %v", err)
		case <-deadline:
			return errors.New("Xtigervnc: no X socket after 15s")
		case <-time.After(50 * time.Millisecond):
		}
	}

	return nil
}

// watchOwner closes gone once the owner process exits.
func watchOwner(owner Owner, gone chan<- struct{}) {
	for owner.Alive() {
		time.Sleep(2 * time.Second)
	}

	close(gone)
}

// writeToken registers display n with websockify, atomically.
func writeToken(n int, owner Owner) error {
	tmp := tokenPath(n) + ".tmp"
	data := []byte(tokenFile(n, owner))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmp, tokenPath(n))
}

// xauthority is the file display's cookie is in. A desk display's is
// ~/.Xauthority, where desk run writes it and agents' clients look by
// default; any other display's, the caller's own ($XAUTHORITY, set by
// GDM, SDDM or mutter's Xwayland, else ~/.Xauthority).
func xauthority(display string) (string, error) {
	if _, err := parseDisplay(display); err != nil {
		if auth := os.Getenv("XAUTHORITY"); auth != "" {
			return auth, nil
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".Xauthority"), nil
}

// xauth runs xauth commands on file, fed on stdin (`source -`): argv
// is world-readable in /proc, a cookie must not be. xauth locks the
// file itself.
func xauth(file string, commands ...string) error {
	cmd := exec.Command("xauth", "-q", "-f", file, "source", "-")
	cmd.Stdin = strings.NewReader(strings.Join(commands, "\n") + "\n")
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xauth %s: %w", file, err)
	}

	return nil
}

// notify sends an sd_notify state to systemd, if it is listening.
func notify(state string) error {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return nil
	}

	// Go maps a leading "@" to Linux's abstract socket namespace
	conn, err := net.Dial("unixgram", socket)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Write([]byte(state))
	return err
}

// cmdCleanup is a desk-N unit's ExecStopPost: it runs after every stop,
// crashes included, and removes what cmdRun registered.
func cmdCleanup(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: desk cleanup N")
	}

	n, err := parseDisplay(args[0])
	if err != nil {
		return err
	}

	os.Remove(tokenPath(n))
	os.Remove(serverAuthPath(n))

	display := ":" + strconv.Itoa(n)
	if auth, err := xauthority(display); err == nil {
		xauth(auth, "remove "+display)
	}

	// A killed Xvnc leaves its lock and socket; keep a live server's
	lock := fmt.Sprintf("/tmp/.X%d-lock", n)
	if !lockHolderAlive(lock) {
		os.Remove(lock)
		os.Remove(fmt.Sprintf("/tmp/.X11-unix/X%d", n))
	}

	return nil
}

// xvncBinary is TigerVNC's X server: Xtigervnc on Debian (where Xvnc
// may be another VNC's), Xvnc elsewhere.
func xvncBinary() string {
	if _, err := exec.LookPath("Xtigervnc"); err == nil {
		return "Xtigervnc"
	}
	return "Xvnc"
}

// xvncRenderNode is video.render_node, if this Xvnc takes -rendernode
// (TigerVNC 1.14+); "" means software GL.
func xvncRenderNode() string {
	node, err := encode.RenderNode(cfg.Video.RenderNode)
	if err != nil {
		log.Print(err)
		return ""
	}
	if node == "" {
		return ""
	}

	help, _ := exec.Command(xvncBinary(), "-help").CombinedOutput()
	if !strings.Contains(string(help), "-rendernode") {
		log.Printf("%s has no -rendernode: software GL", xvncBinary())
		return ""
	}

	return node
}

// serverAuthPath is Xvnc's private copy of display n's cookie.
func serverAuthPath(n int) string {
	return filepath.Join(os.Getenv("XDG_RUNTIME_DIR"),
		fmt.Sprintf("desk-%d.xauth", n))
}

// lockHolderAlive reports whether the PID in an X lock file still runs.
func lockHolderAlive(lock string) bool {
	data, err := os.ReadFile(lock)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}

	return syscall.Kill(pid, 0) == nil
}
