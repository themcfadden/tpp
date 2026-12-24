// Mute buttons. The choice outlives reconnects until the page is reloaded.
const muted = {mic: false, robot: false};
let micStream;

export function applyMutes() {
  // A disabled track sends silence, so nothing from the pilot reaches the robot.
  micStream?.getAudioTracks?.().forEach(track => { track.enabled = !muted.mic; });
  const robotAudio = document.getElementById('robotAudio');
  if (robotAudio) robotAudio.muted = muted.robot;
}

export function setMicStream(stream) {
  micStream = stream;
  applyMutes();
}

for (const [id, key, on, off] of [
  ['muteMicButton', 'mic', 'Mic off', 'Mute mic'],
  ['muteRobotButton', 'robot', 'Robot off', 'Mute robot'],
]) {
  const button = document.getElementById(id);
  button?.addEventListener?.('click', () => {
    muted[key] = !muted[key];
    button.textContent = muted[key] ? on : off;
    button.setAttribute('aria-pressed', String(muted[key]));
    applyMutes();
  });
  // Space is the STOP key; it must not also toggle a focused mute button.
  button?.addEventListener?.('keyup', e => { if (e.code === 'Space') e.preventDefault(); });
}
