# demo-kit

**Let your coding agent show you, instead of telling you.**

![Frames of a demo an agent built: a diff, walked through](docs/hero.webp)

Your agent finishes and hands you a forty-file diff and a summary you
skim. With demo-kit it answers with a short narrated video instead: the
code, the diff, a terminal, the app itself, and a voice pointing at what
matters.

"demo" is only the catchy name. It's how an agent talks to you: here's
the feature, here's the pull request, here's how this codebase works,
here's what I did while you were away.

## One small JSON

It has to be cheap for the agent, or it won't bother. A video is one
file: a list of scenes, each a picture and the line to say over it.

```json
{"title": "Pausing a recording", "scenes": [
  {"clip": "artifacts/tour.mp4", "from": 3, "to": 20,
   "say": "Here's the new pause button."},

  {"term": {"run": ["desk rec pause :20", "desk ls"]}, "steps": [
    {"say": "Agents use the command."},
    {"say": "And desk ls shows it paused."}]},

  {"code": {"file": "cmd/desk/rec.go", "lines": [528, 570]}, "steps": [
    {"say": "A pause closes the segment on disk.", "focus": [545, 551]},
    {"say": "Stop joins them.", "focus": [561, 569],
     "marks": ["joinSegments"]}]},

  {"code": {"diff": ["origin/master...HEAD"]},
   "say": "And that's the whole change."}
]}
```

```sh
demo build demo.json     # demo.mp4: voice, captions, chapters
```

No timeline, no ffmpeg by hand. `demo` makes the speech before it draws
anything, so it knows how long every line is, and fits the pictures to
it:

- `clip`: a screen recording. Idle frames go, it speeds up to fit the
  line, and a step can `zoom` into what it talks about
- `term`: commands, run on every build and typed as the voice gets to
  each one
- `code`: a file, a diff or a file tree, drawn from the repo. `focus`
  lights lines, `marks` box exact words
- `image`, `slide`: a diagram or a screenshot, a title card

Speech is cached per line, so a rebuild pays only for what changed. A
75-second video here: `built in 12.3s`, two cents of speech.

You don't write these. The `demo` skill teaches Claude Code and Codex
when and how, so you ask:

> Make a demo of this PR.

> Explain how the recorder works.

## Install

```sh
git clone https://github.com/keyclicker/demo-kit
cd demo-kit
./install.sh
```

It asks before each step: system packages (ffmpeg, TigerVNC, Chromium,
Go and friends), `go build` into `~/.local/bin`, a starter config, the
skills. Linux with systemd; [details](docs/install.md).

Narration needs a speech key, or a local TTS server
([config](docs/config.md#speech)):

```sh
(umask 077; echo 'OPENROUTER_API_KEY=sk-or-...' >> ~/.config/demo-kit/.env)
```

## Also in the kit

To film a real app, an agent needs a screen. These come along, and work
on their own ([screens](docs/screens.md)):

- `desk`: a throwaway X display per agent, on the GPU, recorded to mp4,
  gone when the agent exits
- `desk browser`: a stock Chromium on it, no automation flags, for
  [agent-browser](https://github.com/vercel-labs/agent-browser)
- `deskview`: a web page with a live tab per display, to watch agents
  work
- `skills/`: `demo`, `x11-computer-use`, `hybrid-browser`

It isn't a sandbox: an agent on a desk display is still a process
running as you.

## Status

Early. I run it daily on one machine; CI installs it on Debian, Ubuntu,
Fedora, Rocky and Arch. Issues and PRs welcome. How each piece works,
and why: [AGENTS.md](AGENTS.md).

## License

[AGPL-3.0-only](LICENSE). Bundled: noVNC's client and pako (MPL-2.0, MIT;
`cmd/deskview/web/novnc`), JetBrains Mono (OFL, `cmd/demo/fonts`).

<!-- SPDX-License-Identifier: AGPL-3.0-only -->
