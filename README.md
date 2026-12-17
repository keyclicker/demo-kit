<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)"
            srcset="docs/images/logo-dark.svg">
    <img src="docs/images/logo.svg" alt="demo-kit" width="281">
  </picture>
</p>

<p align="center">
  Let your coding agent show you what changed.
</p>

<p align="center">
  <a href="#installation">
    <img src="docs/images/badge-go.svg" alt="Go"></a>
  <a href="#installation">
    <img src="docs/images/badge-linux.svg" alt="Linux"></a>
  <a href="#license">
    <img src="docs/images/badge-license.svg" alt="AGPL-3.0"></a>
</p>

<p align="center">
  <a href="#installation">Install</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#record-a-screen">Record a screen</a>
</p>

A pull request touches forty files. The interesting part is one line.
demo-kit lets your agent point to that line, explain it out loud and
show the change running, all in a short video.

Give each scene a picture and a line to say. `demo` draws code, runs
terminal commands and cuts recordings to fit the narration. The result
is an MP4 with captions and chapters.

![A code review highlighting one line of a diff](docs/images/preview.png)

<p align="center">
  <em>The narration points to the line that updates the browser URL.</em>
</p>

## Installation

On Linux with systemd, clone the repo and run the [installer][install].
It asks before installing system packages, building the Go tools and
linking the agent skills.

```sh
git clone https://github.com/keyclicker/demo-kit.git
cd demo-kit
./install.sh
```

Put `~/.local/bin` on your `PATH`. [Configure speech][speech] before
building a video. The default sends narration text to OpenRouter and
needs `OPENROUTER_API_KEY`. You can also use a local speech server.

## Quick start

Ask an agent with the `demo` skill to **show the most recent commit in
a narrated walkthrough**. Or save this scene as `demo.json` in a Git
checkout and render it yourself.

```json
{
  "title": "The last commit",
  "scenes": [
    {
      "term": { "run": ["git show --stat -1 --oneline"] },
      "say": "Here's what changed in the last commit."
    }
  ]
}
```

```sh
demo build demo.json
```

Open `demo.mp4` beside the script. Terminal commands run for real in
the current working directory, even on a rebuild. Review scripts before
you run them.

The [recorder walkthrough](docs/walkthrough.md) combines a clip,
terminal commands, highlighted code and a diff in one video.

## Record a screen

Use `desk` for a temporary X display and `deskview` to watch it live.
Each agent can have its own display, even on a headless Linux machine.
A separate display still runs with your user account's permissions.

See the [screen guide][screens] for recording controls and the
[script reference][script] for combining footage with code and diffs.

## Status

Early and in daily use. The [installer](docs/install.md) covers the
supported distributions. The bundled skills cover [making videos][script],
[desktop control](skills/x11-computer-use/SKILL.md) and
[browser control](skills/hybrid-browser/SKILL.md).

See [AGENTS.md](AGENTS.md) for how the tools fit together.

## License

[AGPL-3.0-only][license]. The distribution includes the noVNC client
(MPL-2.0), pako (MIT) and JetBrains Mono (SIL Open Font License).

[install]: docs/install.md
[speech]: docs/config.md#speech
[screens]: docs/screens.md
[script]: skills/demo/SKILL.md
[license]: LICENSE

<!-- SPDX-License-Identifier: AGPL-3.0-only -->
