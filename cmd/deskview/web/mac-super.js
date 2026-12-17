import Key from "./novnc/core/input/keysym.js";

const modifiers = new Map([
  ["ControlLeft", Key.XK_Control_L],
  ["AltLeft", Key.XK_Alt_L],
  ["MetaLeft", Key.XK_Super_L],
  ["ShiftLeft", Key.XK_Shift_L],
  ["ShiftRight", Key.XK_Shift_R],
]);

// Capture before noVNC swaps Command and Option and synthesizes key-ups
// for keys pressed under Command. Leave ordinary keys to noVNC.
export function macSuper(screen, rfb) {
  const held = new Set();
  const sent = new Set();
  let chord = false;
  const listeners = new AbortController();
  const options = { capture: true, signal: listeners.signal };

  function send(code, down) {
    if (sent.has(code) === down) return;
    rfb.sendKey(modifiers.get(code), code, down);
    if (down) sent.add(code);
    else sent.delete(code);
  }

  function handle(event) {
    if (rfb.viewOnly || !modifiers.has(event.code)) return;

    event.preventDefault();
    event.stopPropagation();
    if (event.type === "keydown") held.add(event.code);
    else held.delete(event.code);

    // Left Command may arrive as Ctrl+Option+Command in any order.
    // Release extra modifiers before the next ordinary key goes through.
    // Keep them suppressed through staggered key-ups too.
    const ctrl = held.has("ControlLeft");
    const alt = held.has("AltLeft");
    if (ctrl && alt && held.has("MetaLeft")) chord = true;
    if (!ctrl && !alt) chord = false;

    for (const code of modifiers.keys()) {
      const extra = code === "ControlLeft" || code === "AltLeft";
      send(code, held.has(code) && !(chord && extra));
    }
  }

  // Release modifiers even if focus or control changes during a chord.
  function release() {
    for (const code of sent) send(code, false);
    held.clear();
    chord = false;
  }

  screen.addEventListener("keydown", handle, options);
  screen.addEventListener("keyup", handle, options);
  screen.addEventListener("blur", release, options);
  window.addEventListener("blur", release, options);
  rfb.addEventListener("disconnect", () => listeners.abort());
  return release;
}
