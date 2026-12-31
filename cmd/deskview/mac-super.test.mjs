// Run with node --test cmd/deskview/mac-super.test.mjs (Node 22+).
import assert from "node:assert/strict";
import test from "node:test";
import { macSuper } from "./web/mac-super.js";

const ctrl = "ControlLeft";
const alt = "AltLeft";
const meta = "MetaLeft";

function keyboard() {
  globalThis.window = new EventTarget();
  const screen = new EventTarget();
  const rfb = new EventTarget();
  const down = new Set();
  rfb.sendKey = (sym, code, pressed) => {
    assert.ok(sym);
    if (pressed) down.add(code);
    else down.delete(code);
  };
  const release = macSuper(screen, rfb);

  function key(code, pressed = true) {
    const type = pressed ? "keydown" : "keyup";
    const event = new Event(type, { cancelable: true });
    event.code = code;
    return screen.dispatchEvent(event);
  }
  return { key, down, release, rfb };
}

test("collapse the chord regardless of key order and preserve Shift", () => {
  for (const order of [[ctrl, alt, meta], [meta, alt, ctrl], [alt, meta, ctrl]]) {
    const { key, down } = keyboard();
    for (const code of order) key(code);
    assert.deepEqual(down, new Set([meta]));
    key("ShiftRight");
    assert.equal(key("KeyR"), true);
    assert.deepEqual(down, new Set([meta, "ShiftRight"]));
    for (const code of order) key(code, false);
    assert.deepEqual(down, new Set(["ShiftRight"]));
    window.dispatchEvent(new Event("blur"));
    assert.equal(down.size, 0);
  }
});

test("preserve Ctrl+Alt and release on switching to view-only", () => {
  const { key, down, release, rfb } = keyboard();
  key(ctrl);
  key(alt);
  assert.deepEqual(down, new Set([ctrl, alt]));
  release();
  rfb.viewOnly = true;
  assert.equal(key(meta), true);
  assert.equal(down.size, 0);
  rfb.dispatchEvent(new Event("disconnect"));
  rfb.viewOnly = false;
  assert.equal(key(ctrl), true);
});
