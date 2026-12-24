// controls.js — Joystick, keyboard, and gamepad input handling.
// All input is routed through protocol.js — never touches the DOM directly
// except to move knobs.

import { sendDrive, sendStop, sendAim, releaseAim } from './protocol.js';

const cameraKnob = document.getElementById('cameraKnob');

function setCameraKnob(nx, ny) {
  cameraKnob.style.left = `${50 + nx * 35}%`;
  cameraKnob.style.top  = `${50 + ny * 35}%`;
}

function updateCameraPose(pan, tilt) {
  const camPan = Math.max(-90, Math.min(90, pan));
  const camTilt = Math.max(-45, Math.min(45, tilt));
  sendAim('camera', camPan, camTilt);
}

// ── Joystick (custom pointer-events, zero dependencies) ──────────────────────

const cancelPads = [];
function attachPad(padId, knobId, onMove, onRelease, opts = {}) {
  const pad  = document.getElementById(padId);
  const knob = document.getElementById(knobId);
  let active = false;
  const resetX = opts.resetX ?? 0;
  const resetY = opts.resetY ?? 0;
  const resetOnRelease = opts.resetOnRelease ?? true;


  function setKnobPosition(nx, ny) {
    knob.style.left = `${50 + nx * 35}%`;
    knob.style.top  = `${50 + ny * 35}%`;
  }

  function handleMove(clientX, clientY) {
    const rect   = pad.getBoundingClientRect();
    const cx     = rect.left + rect.width  / 2;
    const cy     = rect.top  + rect.height / 2;
    const maxR   = rect.width * 0.35;
    let dx = clientX - cx;
    let dy = clientY - cy;
    const dist = Math.hypot(dx, dy);
    if (dist > maxR) { dx *= maxR / dist; dy *= maxR / dist; }
    const nx = dx / maxR;   // -1..1
    const ny = dy / maxR;   // -1..1
    setKnobPosition(nx, ny);
    onMove(nx, ny);
  }

  pad.addEventListener('pointerdown', e => {
    active = true;
    pad.setPointerCapture(e.pointerId); // keep tracking if finger slides off

    handleMove(e.clientX, e.clientY);
  });
  pad.addEventListener('pointermove', e => { if (active) handleMove(e.clientX, e.clientY); });

  const release = () => {
    if (!active) return;
    active = false;
    if (resetOnRelease) {
      setKnobPosition(resetX, resetY);
    }
    onRelease();
  };
  cancelPads.push(release);
  pad.addEventListener('lostpointercapture', release);
  pad.addEventListener('pointerup',     release);
  pad.addEventListener('pointercancel', release);
}

// Drive pad: push joystick → send drive command; release → stop.
attachPad('drivePad', 'driveKnob',
  (x, y) => sendDrive(x, -y),   // invert Y: up = forward
  ()     => sendStop()
);

// Camera pad: push joystick → send servo absolute position; hold last on release.
attachPad('cameraPad', 'cameraKnob',
  (x, y) => {
    updateCameraPose(
      Math.round(-x * 90),
      Math.round(y * 45),
    );
  },
  () => {},  // hold last position on release
  {
    resetOnRelease: false,
  }
);

// Pointer pad: aims only while held. On release the knob returns to bottom
// centre and the robot parks the pointer there. No switch output.
attachPad('pointerPad', 'pointerKnob',
  (x, y) => sendAim('pointer', Math.round(-x * 90), Math.round(y * 45), true),
  () => releaseAim('pointer'),
  { resetX: 0, resetY: 1 }
);

// The camera label is a button that centres the camera.
const centerButton = document.getElementById('cameraCenter');
centerButton?.addEventListener?.('pointerdown', e => e.stopPropagation()); // not a joystick drag
centerButton?.addEventListener?.('click', () => {
  updateCameraPose(0, 0);
  setCameraKnob(0, 0);
});
// Space is the STOP key; it must not also press a focused button.
centerButton?.addEventListener?.('keyup', e => { if (e.code === 'Space') e.preventDefault(); });

// ── Keyboard (WASD / Arrow keys) ─────────────────────────────────────────────

const heldKeys = new Set();
document.addEventListener('keydown', e => {
  if (e.repeat) return;
  const nav = ['KeyW','KeyA','KeyS','KeyD','ArrowUp','ArrowDown','ArrowLeft','ArrowRight'];
  if (nav.includes(e.code)) { e.preventDefault(); heldKeys.add(e.code); }
  if (e.code === 'Space')  { e.preventDefault(); releaseControls(); }
});
document.addEventListener('keyup', e => {
  heldKeys.delete(e.code);
});

let lastKX = 0, lastKY = 0;
function keyboardLoop() {
  let x = 0, y = 0;
  if (heldKeys.has('KeyW') || heldKeys.has('ArrowUp'))    y += 1;
  if (heldKeys.has('KeyS') || heldKeys.has('ArrowDown'))  y -= 1;
  if (heldKeys.has('KeyA') || heldKeys.has('ArrowLeft'))  x -= 1;
  if (heldKeys.has('KeyD') || heldKeys.has('ArrowRight')) x += 1;
  if (x !== lastKX || y !== lastKY) {
    if (x === 0 && y === 0) sendStop();
    else sendDrive(x, y);
    lastKX = x; lastKY = y;
  }
  requestAnimationFrame(keyboardLoop);
}
requestAnimationFrame(keyboardLoop);

// ── Gamepad API ───────────────────────────────────────────────────────────────
// Left stick (axes 0/1): drive. Right stick (axes 2/3): camera pan/tilt.
const DEADZONE = 0.08;
let gpLX = 0, gpLY = 0, gpRX = 0, gpRY = 0;
let polling = false;
let waitForNeutral = true;

// Best effort only: the robot must also expire input independently.
function clearInputs() {
  heldKeys.clear();
  lastKX = lastKY = gpLX = gpLY = 0;
  waitForNeutral = true;
  for (const cancel of cancelPads) cancel();
}
function releaseControls() {
  clearInputs();
  sendStop();
}
window.addEventListener('tpp-reset', clearInputs);
document.getElementById('stopButton').addEventListener('click', releaseControls);
window.addEventListener('blur', releaseControls);
window.addEventListener('pagehide', releaseControls);
window.addEventListener('gamepaddisconnected', releaseControls);
document.addEventListener('visibilitychange', () => {
  if (document.hidden) releaseControls();
});

function pollGamepad() {
  if (document.hidden || !document.hasFocus()) return requestAnimationFrame(pollGamepad);
  const gamepads = navigator.getGamepads ? navigator.getGamepads() : [];
  for (const gp of gamepads) {
    if (!gp) continue;

    const lx = applyDeadzone(gp.axes[0]);
    const ly = applyDeadzone(gp.axes[1]);
    const rx = applyDeadzone(gp.axes[2]);
    const ry = applyDeadzone(gp.axes[3]);

    if (waitForNeutral) {
      if (lx || ly || rx || ry) break;
      waitForNeutral = false;
    }
    if (lx !== gpLX || ly !== gpLY) {
      gpLX = lx; gpLY = ly;
      if (lx === 0 && ly === 0) sendStop();
      else sendDrive(lx, -ly); // invert Y
    }
    if (rx !== gpRX || ry !== gpRY) {
      gpRX = rx; gpRY = ry;
      updateCameraPose(
        Math.round(-rx * 90),
        Math.round(ry * 45),
      );
      setCameraKnob(rx, ry);
    }

    break; // only one gamepad may supply input
  }
  requestAnimationFrame(pollGamepad);
}

window.addEventListener('gamepadconnected', e => {
  if (polling) return;
  polling = true;
  console.log(`Gamepad connected: ${e.gamepad.id}`);
  requestAnimationFrame(pollGamepad);
});

function applyDeadzone(v) {
  return Math.abs(v) > DEADZONE ? v : 0;
}
