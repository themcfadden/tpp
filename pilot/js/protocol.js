// The Pi issues 20 challenges/s. Never queue a stream of old positions.
export const channels = {};
let owner, tick = 0, epoch = -1;
let x = 0, y = 0;
const aim = {}; // latest unsent pose per target

function sendOn(dc, payload) {
  if (dc?.readyState !== 'open') return;
  try { dc.send(JSON.stringify(payload)); }
  catch (err) { console.warn('[control] send failed:', err); }
}

export function respond(dc, data) {
  if (dc !== channels.drive || dc.readyState !== 'open') return;
  let b;
  try { b = JSON.parse(data); } catch { return; }
  if (!Number.isSafeInteger(b?.tick) || b.tick < 1 ||
      !Number.isSafeInteger(b.epoch) || b.epoch < 0) return;
  if (owner === dc && (b.tick <= tick || b.epoch < epoch)) return;
  if (owner !== dc || b.epoch !== epoch) {
    owner = dc;
    epoch = b.epoch;
    x = y = 0;
    delete aim.camera; delete aim.pointer;
    window.dispatchEvent(new Event('tpp-reset'));
  }
  tick = b.tick;
  if (dc.bufferedAmount || document.hidden || !document.hasFocus()) return;
  sendOn(dc, {type:'drive', tick, epoch, x, y});
  // One aim message per target per tick, so the last position is never lost.
  for (const [target, pose] of Object.entries(aim)) {
    if (channels.servo?.readyState !== 'open' || channels.servo.bufferedAmount) break;
    sendOn(channels.servo, {type:`${target}_aim`, tick, epoch, ...pose});
    delete aim[target];
  }
}

export function sendDrive(turn, forward) {
  if (owner !== channels.drive || !owner) return;
  x = turn;
  y = forward;
}

export function sendStop() {
  x = y = 0;
  delete aim.camera; delete aim.pointer;
  sendOn(channels.drive, {type:'stop'});
  // Reserved reliable channel. Laser activation is deliberately unsupported.
  sendOn(channels.laser, {type:'stop'});
}

export function sendAim(target, pan, tilt) {
  if (owner !== channels.drive || !owner) return;
  aim[target] = {pan, tilt};
}
