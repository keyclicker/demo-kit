# Config

One file, `~/.config/demo-kit/config.toml`, every key optional.
`desk config` prints the config in effect; `desk config record.dir` one
value. Typos are errors. All keys, with their defaults:

```toml
[desk]
size = "1280x960"                   # desk new's screen
wm = ["xfwm4", "--compositor=off", "--sm-client-disable"]
host_display = ":0"                 # your own display, for desk claim
host_vnc = ""                       # its VNC (e.g. "127.0.0.1:5900"),
                                    # for an interactive deskview tab

[video]                             # desk rec and demo build
render_node = "auto"                # GPU: "auto", a /dev/dri path, ""
encoder = "auto"                    # VAAPI if it works, else x264

[browser]
command = ["chromium"]              # any Chromium; install.sh sets it
main_profile = "~/.config/chromium" # desk browser --profile main

[record]
dir = "~/.local/share/demo-kit/recordings"
audio = true                        # sound too: needs PipeWire with
                                    # pipewire-pulse, else video only

[demo]
dir = "~/.local/share/demo-kit/demos"   # demo workspaces
scratch = "~/.cache/demo-kit/scratch"   # previews, contact sheets
sink = ""                               # demo say's output; "" = default

[tts]                               # narration: OpenAI-compatible speech
url = "https://openrouter.ai/api/v1"    # POST {url}/audio/speech
key_env = "OPENROUTER_API_KEY"          # env var of its key; "" = none
model = "google/gemini-3.8-flash-tts"
voice = "Umbriel"                       # demo voices lists Gemini's
instructions = "Adult male voice. ..."  # delivery direction; "" = none
tempo = 1.2                             # speed-up, pitch kept (0.5-4)

[deskview]
addr = "127.0.0.1:8737"
mac_super = false                   # Mac ⌘ or ⌃⌥⌘ → Super, left ⌥ → Alt
audio = true
audio_sink = ""                     # "" = the default output
hosts = []                          # names a proxy serves it under

[publish]
root = "~/.local/share/demo-kit"    # deskview serves it at /files/
url = ""                            # its public URL: links in output
```

Secrets never go in the config: they come from the environment, or from
`~/.config/demo-kit/.env` beside it (`KEY=VALUE` lines, `chmod 600`;
the environment wins). `.env` values stay inside demo-kit: they never
reach the programs it runs, and term scenes run without the TTS key's
variable even when your shell exports it.

## Speech

The default is Gemini TTS through [OpenRouter](https://openrouter.ai):
the narration's text goes there. It needs a key, once, readable only by
you:

```sh
(umask 077; echo 'OPENROUTER_API_KEY=sk-or-...' >> ~/.config/demo-kit/.env)
```

Any OpenAI-compatible speech server works instead. A local one
(Kokoro-FastAPI here), no key:

```toml
[tts]
url = "http://127.0.0.1:8880/v1"
key_env = ""
model = "kokoro"
voice = "am_michael"
instructions = ""
```

One run in another voice, the config left alone: `demo build` and
`demo say` take every `[tts]` key as a flag (`-h` lists them). A
script's own `voice` still wins over them.

```sh
demo build --voice af_heart demo.json

# another engine: say which, and its voice
demo build --tts-url https://openrouter.ai/api/v1 \
  --tts-key-env OPENROUTER_API_KEY \
  --model google/gemini-3.8-flash-tts --voice Umbriel --tempo 1.2 \
  demo.json
```

## More of demo

The script format: `demo build -h` and the `demo` skill. Also:

```sh
demo frames demo.mp4               # contact sheet, to check a video
demo say "a line"                  # speak it
demo voices                        # the voices Gemini takes
demo code FILE                     # the drawn code, as a PNG
```
