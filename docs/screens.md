# Screens: desk, desk browser, deskview

What `demo` films, and where you watch it happen.

## desk

```sh
D=$(desk new)                      # a 1280x960 display, recording
DISPLAY=$D setsid -f xterm         # anything X11 runs on it
desk ls                            # displays, owners, recordings
desk rm $D                         # stop; prints the video's path
```

`desk new` takes about a second.

- Its own X server (TigerVNC) and window manager, rendering on your GPU.
  Agents drive it with plain X11 tools: `xdotool`, `scrot`.
- It records from the first frame until `desk rm`: H.264, encoded on
  the GPU (VAAPI) when that works, else x264. `desk rec pause` leaves a
  stretch out; `desk new --no-rec` and `desk rec start -o FILE` record
  by hand. Nothing prunes `record.dir`: that's yours to do.
- It belongs to the agent process that made it and goes away with it.
  Agents can each hold several, and a crashed one leaves nothing behind.
- It has its own PipeWire sink (an audio output), `desk-20` for `:20`.
  Start apps with `PULSE_SINK=desk-20` and their sound lands in its
  recording (and still plays on your output).

When a virtual display isn't enough, an agent can borrow yours: `desk
claim` goes through if you've been idle for 10 minutes, and otherwise
tells the agent to ask you first. `desk release` gives it back. X11
sessions only.

It isn't a sandbox. An agent on a desk display is still a process
running as you, with your files and your network. Keep whatever
isolation you already use around the agent itself.

## desk browser

```sh
P=$(desk browser start --display $D https://example.com)
agent-browser connect $P           # the port it printed
desk browser stop $P
```

`desk browser` runs your own Chromium with no automation flags, so
checks on `navigator.webdriver` pass. That's all it does: no fingerprint
spoofing, no captcha solving. The agent still gets a DevTools port, for
[agent-browser](https://github.com/vercel-labs/agent-browser) to read
and click through, and the display's mouse and keyboard for what
DevTools can't do: drags, canvases, native dialogs.

Each start gets a fresh profile, deleted on stop, so any number run in
parallel. `--profile main` uses your own profile instead: the agent is
then logged in as you, so only when you mean it (and close your own
Chromium first: one browser per profile). The browser's sound goes to
the display's recording without setting `PULSE_SINK`.

## deskview

Open `http://127.0.0.1:8737/`. Every display is a live tab. Agent
displays start in **👁 view only**. Click that button to send mouse
and keyboard input, then click **🖱 control** to go back to watching.
Each viewer chooses independently. Reconnecting resets agent tabs to
view-only. Desktops started before this change need a restart to accept
input. Set `desk.host_vnc` to include your own display, which starts
interactive. 🔊 plays the session's sound.

It also serves `publish.root` at `/files/`, so you can open recordings
and demos from the same page.

### From another machine

`deskview` listens on loopback only, and has no login: anyone who reaches
it can control every listed desktop. The view-only toggle prevents
accidental input. It is not an access control.
Put something with auth in front of it, for example
[Tailscale](https://tailscale.com/kb/1242/tailscale-serve):

```sh
tailscale serve --bg --set-path /desktops http://127.0.0.1:8737
```

or an SSH tunnel: `ssh -L 8737:127.0.0.1:8737 host`. Every URL in the
page is relative, so a path prefix works.

deskview answers only requests for `localhost` or an IP address (any
port), so a web page that rebinds its own name to your loopback can't
read it. A proxy that passes on the public name, in `Host` as
`tailscale serve` does or in `X-Forwarded-Host`, needs that name in
`deskview.hosts`, else every request is a 403 naming the setting. List
each name you open it under (a tailnet's short name is another one):

```toml
[deskview]
hosts = ["box.tailnet-name.ts.net"]
```

An SSH tunnel needs nothing. Then set `publish.url` to the
public URL of `/files/`, and `desk` and `demo` print links to their
videos.

## Headless machines

No monitor, no speakers? Sound still works: add the virtual speaker in
[`examples/pipewire-null-sink.conf`](../examples/pipewire-null-sink.conf)
and set `deskview.audio_sink` and `demo.sink` to `desktop-speaker`. Without
PipeWire, everything but sound works.

## Troubleshooting

- `desk new` fails: `journalctl --user -u desk-20` (the display number)
- No GPU acceleration: `desk config video.render_node`; TigerVNC before
  1.14 has no `-rendernode` and falls back to software GL
- Recordings use x264 on a GPU machine: VAAPI's test encode failed;
  `video.encoder = "vaapi"` shows why
- `desk claim :0` refuses: the host runs Wayland; use `desk new`
- A recording has no sound: `journalctl --user -u desk-rec-20` says
  why; the app needs `PULSE_SINK=desk-20`
