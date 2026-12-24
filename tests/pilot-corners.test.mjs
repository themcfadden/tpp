import test from 'node:test';
import assert from 'node:assert/strict';
import {channels, respond} from '../pilot/js/protocol.js';

const elements = new Map();
function element(id) {
  if (!elements.has(id)) elements.set(id, Object.assign(new EventTarget(), {
    style: {}, setPointerCapture() {},
    getBoundingClientRect: () => ({left:0, top:0, width:100, height:100}),
  }));
  return elements.get(id);
}
globalThis.window = new EventTarget();
globalThis.document = Object.assign(new EventTarget(), {getElementById:element, hasFocus:()=>true});
globalThis.requestAnimationFrame = () => {};
await import('../pilot/js/controls.js');
const messages = [];
channels.drive = channels.servo = {readyState:'open', send:data=>messages.push(JSON.parse(data))};
let tick = 0;
function beat() { respond(channels.drive, JSON.stringify({tick:++tick, epoch:0})); }
beat();
for (const role of ['camera','pointer','drive']) {
  test(`${role} reaches both limits at every corner`, () => {
    const pad = element(role+'Pad');
    for (const x of [-1,1]) for (const y of [-1,1]) {
      pad.dispatchEvent(Object.assign(new Event('pointerdown'), {clientX:50+50*x,clientY:50+50*y}));
      beat();
      const m = messages.at(-1);
      pad.dispatchEvent(new Event('pointerup'));
      if (role==='drive') assert.deepEqual([m.type,m.x,m.y],['drive',x,-y]);
      else assert.deepEqual([m.type,m.pan,m.tilt],[role+'_aim',-90*x,45*y]);
    }
  });
}
