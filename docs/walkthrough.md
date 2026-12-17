# Walk through a change

This example combines a clip, a live terminal, a code listing and a
diff. It illustrates a change to the recorder in this repository.

Before rendering, [configure speech](config.md#speech), save the script
as `demo.json` in the checkout and put your clip at `artifacts/tour.mp4`.
Replace `:20` with a [display you are recording](screens.md). The
terminal scene really pauses that recording. Run this on a branch
with changes relative to `origin/master`. Adjust the file and line
numbers to match the code you want to show.

```json
{"title": "Pausing a recording", "scenes": [
  {"clip": "artifacts/tour.mp4", "from": 3, "to": 20,
   "say": "Here's the new pause button."},

  {"term": {"run": ["desk rec pause :20", "desk ls"]}, "steps": [
    {"say": "Agents use the command."},
    {"say": "And desk ls shows it paused."}]},

  {"code": {"file": "cmd/desk/rec.go", "lines": [545, 569]}, "steps": [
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

Speech is cached per line, so a rebuild can reuse unchanged lines.
See the [demo skill](../skills/demo/SKILL.md) for the full format.
