# Install

```sh
git clone https://github.com/keyclicker/demo-kit
cd demo-kit
./install.sh
```

`install.sh` asks before each step, and is safe to rerun:

1. System packages with `sudo`: TigerVNC, xfwm4, ffmpeg, xdotool, scrot,
   ImageMagick, PipeWire tools, Chromium, Go. Debian, Ubuntu, Fedora,
   RHEL 9, Arch and their derivatives. Fedora and RHEL get ffmpeg from
   RPM Fusion, RHEL also EPEL and CRB, but no scrot (screenshots use
   ImageMagick's `import`); EL 10 lacks packages and is refused. Ubuntu
   gets Chromium from Flathub (no snap).
2. `go build` of `desk`, `demo` and `deskview` into `~/.local/bin`.
3. A starter config, the `deskview` user service, and the skills linked
   into `~/.claude/skills`, `~/.codex/skills` and
   `~/.gemini/config/skills`.

Flags: `--yes` (no questions), `--no-deps` (skip packages),
`--only desk,demo` (build a subset).

Needs: Linux with systemd, Go 1.21+ (it fetches the newer toolchain
itself). The host may run X11, Wayland or nothing at all: desk displays
are their own X servers.

Not installed: [agent-browser](https://github.com/vercel-labs/agent-browser),
which the `hybrid-browser` skill pairs with `desk browser`. See its
README.

## Agent skills

`install.sh` links them; or link `skills/*` into your agent's skills
directory yourself.

- `demo`: when and how to make a demo video, and how to reply with it
- `x11-computer-use`: the computer-use toolset as X11 commands on a desk
  display
- `hybrid-browser`: agent-browser for reading and clicking, X11 for the
  rest

## Hacking

`go test ./...`, then `./install.sh --no-deps --yes`. How each piece
works, and why, is in [AGENTS.md](../AGENTS.md).
