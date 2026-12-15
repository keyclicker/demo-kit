---
name: x11-computer-use
description: Use for computer use on X11.
---

Work on your own disposable `desk` display.

    desk new       # → :20 (1280x960, GPU)
    desk rm :20    # saves the recording and prints its URL

Use the display number returned by `desk new` in place of `:20`.
Prefix each GUI command with `DISPLAY=:20`. Shell state may reset.
Start apps detached with `setsid -f`.
For more options, see `desk --help`.

## Keep apps on your display

- Chromium — use `desk browser start --display :20` (see `hybrid-browser`).
  Give other browsers a fresh profile to avoid reusing the user’s window.
- Audio — set `PULSE_SINK=desk-20` for apps on `:20`.

## Tools

- xdotool — mouse, keyboard and window management
- scrot — screenshots
- ImageMagick (import) — screenshots and cropping

Focus the target window and field before typing. Batch related actions,
then check the result with a fresh screenshot. Use a unique filename
per display and capture so concurrent agents never overwrite each other.

## User desktop

Before using the user’s display (usually `:0`), run `desk claim`.
Exit 3 means the user is active. Ask before using `desk claim --force`.
Start recording with `desk rec start :0`. Finish with `desk release`,
which stops the recording. Leave requested apps open.

## Recordings

`desk new` records automatically. Finish with `desk rm :20`.
Send the video and its URL unless the user opts out.
Never delete recordings. They are the user’s history.
