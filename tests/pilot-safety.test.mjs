import test from 'node:test';
import assert from 'node:assert/strict';
import * as protocol from '../pilot/js/protocol.js';

const {channels} = protocol;
const events = new EventTarget();
const stop = new EventTarget();
const pad = {style:{}, addEventListener(){}, classList:{toggle(){}}};
globalThis.window = events;
globalThis.document = Object.assign(events, {hasFocus:()=>true, getElementById:id => id==='stopButton'?stop:pad});
let frame;
globalThis.requestAnimationFrame = fn => {frame = fn;};
const sent = [], reliable = [];
const channel = out => ({readyState:'open', send:s=>out.push(JSON.parse(s))});
channels.drive = channel(sent);
channels.laser = channel(reliable);
await import('../pilot/js/controls.js');
const press = (code,repeat=false) => events.dispatchEvent(Object.assign(new Event('keydown'), {code,repeat}));
function beat(tick,epoch=0,dc=channels.drive){
  protocol.respond(dc,JSON.stringify({tick,epoch}));
  return sent.at(-1);
}

test('no legacy drive or laser-on before a robot challenge',()=>{
  press('KeyW');press('KeyL');frame();
  assert.ok(!sent.some(c=>c.type==='drive'));
  assert.ok(!reliable.some(c=>c.on));
});

test('echo fresh ticks, clear held input on stop, blur, expiry and peer change',()=>{
  assert.equal(beat(1).y,0);
  press('KeyW'); frame();
  assert.deepEqual(beat(2),{type:'drive',tick:2,epoch:0,x:0,y:1});
  assert.equal(beat(3).y,1);
  const n=sent.length;beat(2);beat(3);assert.equal(sent.length,n);
  events.dispatchEvent(new Event('blur'));
  assert.equal(sent.at(-1).type,'stop');assert.equal(reliable.at(-1).type,'stop');
  frame();assert.equal(beat(4).y,0);
  press('KeyW');frame();assert.equal(beat(5).y,1);
  assert.equal(beat(6,1).y,0);press('KeyW',true);frame();assert.equal(beat(7,1).y,0);
  press('KeyW');frame();assert.equal(beat(8,1).y,1);
  const old=channels.drive;channels.drive=channel(sent);
  assert.equal(beat(1).y,0);const count=sent.length;beat(9,1,old);assert.equal(sent.length,count);
  press('KeyW');frame();stop.dispatchEvent(new Event('click'));frame();assert.equal(beat(2).y,0);
  press('KeyW');frame();press('Space');frame();assert.equal(beat(3).y,0);
});

test('aim sends the latest pose once per tick and STOP discards it',()=>{
  const aims=[];channels.servo=channel(aims);
  beat(20,5);
  protocol.sendAim('camera',10,5);protocol.sendAim('camera',30,15);protocol.sendAim('pointer',-9,0);
  beat(21,5);beat(22,5);
  assert.deepEqual(aims,[{type:'camera_aim',tick:21,epoch:5,pan:30,tilt:15},{type:'pointer_aim',tick:21,epoch:5,pan:-9,tilt:0}]);
  protocol.sendAim('camera',1,1);protocol.sendStop();beat(23,5);
  assert.equal(aims.length,2);
});

test('a held pointer aim repeats each tick and stops on release',()=>{
  const aims=[];channels.servo=channel(aims);
  beat(30,6);
  protocol.sendAim('pointer',5,5,true);
  beat(31,6);beat(32,6);
  assert.equal(aims.length,2);
  assert.deepEqual(aims[1],{type:'pointer_aim',tick:32,epoch:6,pan:5,tilt:5});
  protocol.releaseAim('pointer');beat(33,6);
  assert.equal(aims.length,2);
});
