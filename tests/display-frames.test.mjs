'use strict';
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

const script = readFileSync(new URL('../pilot/display.html', import.meta.url), 'utf8').split('<script>')[1].split('</script>')[0];

test('kiosk recovers a silent freeze once, without looping or resetting healthy video', async () => {
  let time = 0, frame, poll, retry, ws, closes = 0;
  const video = Object.assign(new EventTarget(), {
    play: async () => {},
    requestVideoFrameCallback(fn) { frame = fn; return 1; },
    cancelVideoFrameCallback() { frame = null; },
  });
  vm.runInNewContext(script, {
    document: {getElementById: id => id === 'pilotVideo' ? video : new EventTarget()},
    location: {}, performance: {now: () => time}, MediaStream: class {},
    setInterval(fn) { poll = fn; return 1; }, clearInterval() { poll = null; },
    setTimeout(fn, ms) { if (ms === 1000) retry = fn; }, clearTimeout() {},
    WebSocket: class {
      static OPEN = 1; readyState = 1;
      constructor() { ws = this; }
      send() {}
      close() { closes++; this.onclose({code: 1000}); }
    },
    RTCPeerConnection: class {
      connectionState = 'connected';
      setRemoteDescription() { this.ontrack({track: {kind: 'video'}}); this.onconnectionstatechange(); }
      createAnswer() { return {sdp: 'answer'}; }
      setLocalDescription() {}
      close() {}
    },
  });
  async function connect() {
    ws.onopen(); await new Promise(setImmediate);
    await ws.onmessage({data: JSON.stringify({type: 'offer', sdp: 'offer'})});
    video.dispatchEvent(new Event('playing'));
  }
  function advance(ms, present = false) {
    time += ms;
    if (present) frame?.(time, {presentedFrames: time, width: 480, height: 640});
    poll?.();
  }
  await connect();
  for (let i = 0; i < 70; i++) advance(1000, true);
  assert.equal(closes, 0);
  advance(4000);
  assert.equal(closes, 1);
  assert.equal(frame, null);
  assert.equal(poll, null);
  retry(); await connect();
  advance(10000);
  assert.equal(closes, 1);
  for (let i = 0; i < 12; i++) advance(1000, true);
  advance(4000);
  assert.equal(closes, 2);
});
