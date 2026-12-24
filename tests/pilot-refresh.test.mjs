import test from 'node:test';
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {once} from 'node:events';
import {setTimeout as delay} from 'node:timers/promises';

// Real WebSocket handshake failures, no cameras or robot required.
test('refresh retries a busy pilot slot, then stops retrying after a bounded window', async t => {
  const server = createServer();
  let attempts = 0;
  server.on('upgrade', (_, socket) => {
    attempts++;
    socket.end('HTTP/1.1 409 Conflict\r\nConnection: close\r\nContent-Length: 0\r\n\r\n');
  });
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  t.after(() => server.close());
  const status = {};
  globalThis.location = {protocol:'http:', host:`127.0.0.1:${server.address().port}`};
  globalThis.document = {getElementById: () => status};
  globalThis.setInterval = () => {};
  globalThis.fetch = async () => ({ok:true, json:async () => null});
  const timeout = globalThis.setTimeout;
  globalThis.setTimeout = (fn,ms,...args) => timeout(fn,Math.min(ms,20),...args);
  t.after(() => {globalThis.setTimeout = timeout;});
  await import('../pilot/js/webrtc.js');
  await delay(600);
  assert.ok(attempts > 1, `only ${attempts} connection attempt`);
  assert.ok(attempts <= 6, `unbounded retries: ${attempts}`);
  assert.match(status.textContent,/Failed/);
});
