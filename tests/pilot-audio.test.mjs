import test from 'node:test';
import assert from 'node:assert/strict';

const element = () => {
  const events = {};
  return {textContent: '', attributes: {}, muted: false,
    addEventListener: (name, fn) => { events[name] = fn; },
    setAttribute(name, value) { this.attributes[name] = value; },
    click: () => events.click()};
};
const ids = {muteMicButton: element(), muteRobotButton: element(), robotAudio: element()};
globalThis.document = {getElementById: id => ids[id]};
const {setMicStream, applyMutes} = await import('../pilot/js/audio.js');
const stream = () => { const track = {enabled: true}; return {track, getAudioTracks: () => [track]}; };

test('each button mutes one direction and the choice survives a reconnect', () => {
  const first = stream();
  setMicStream(first);
  ids.muteMicButton.click();
  assert.equal(first.track.enabled, false);
  assert.equal(ids.robotAudio.muted, false);
  assert.equal(ids.muteMicButton.attributes['aria-pressed'], 'true');

  ids.muteRobotButton.click();
  const second = stream();
  setMicStream(second);
  applyMutes();
  assert.equal(second.track.enabled, false);
  assert.equal(ids.robotAudio.muted, true);

  ids.muteMicButton.click();
  ids.muteRobotButton.click();
  assert.equal(second.track.enabled, true);
  assert.equal(ids.robotAudio.muted, false);
});
