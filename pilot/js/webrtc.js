// webrtc.js — RTCPeerConnection setup, signaling, and media management.

import { channels, respond }        from './protocol.js';
import { setStatus, handleRobotStatus, startDisplayHealthPolling } from './ui.js';
import { applyMutes, setMicStream } from './audio.js';

function websocketUrl(path) {
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${proto}//${location.host}${path}`;
}

const SIGNAL_URL = websocketUrl('/ws');

const iceConfig = {
  iceServers: [
    { urls: 'stun:stun.l.google.com:19302' },
    // TODO: add TURN server credentials here when deploying cross-internet
  ],
  bundlePolicy:   'max-bundle',
  rtcpMuxPolicy:  'require',
};

// Refresh can overlap teardown of the previous pilot. Never evict it;
// retry briefly, then yield rather than waiting indefinitely for control.
const retryDelays = [250, 500, 1000, 2000, 3000];
function start(attempt = 0) {
  startDisplayHealthPolling();
  setStatus('connecting');
  const ws = new WebSocket(SIGNAL_URL);
  let pc, localStream, ended = false;

  function finish(err) {
    if (ended) return;
    ended = true;
    ws.onclose = ws.onerror = ws.onmessage = ws.onopen = null;
    ws.close();
    if (pc) {
      pc.onconnectionstatechange = pc.onicecandidate = pc.ontrack = null;
      for (const dc of Object.values(channels)) dc.onmessage = dc.onopen = dc.onclose = null;
      pc.close();
    }
    localStream?.getTracks().forEach(track => track.stop());
    if (attempt >= retryDelays.length) {
      console.error('WebRTC start failed:', err);
      setStatus('failed');
      return;
    }
    setStatus('connecting');
    setTimeout(() => start(attempt + 1), retryDelays[attempt]);
  }

  // Install handlers before the handshake, permissions prompt or ICE gathering.
  ws.onerror = ws.onclose = finish;
  ws.onopen = () => negotiate().catch(finish);

  async function negotiate() {
    pc = new RTCPeerConnection(iceConfig);
    reportVideo(pc);
    // ── Data channels (created before offer so they appear in the SDP) ────────
    channels.drive  = pc.createDataChannel('drive',  { ordered: false, maxRetransmits: 0 });
    channels.servo  = pc.createDataChannel('servo',  { ordered: false, maxRetransmits: 0 });
    channels.laser  = pc.createDataChannel('laser',  { ordered: true  });
    channels.status = pc.createDataChannel('status', { ordered: true  });
    channels.logs   = pc.createDataChannel('logs',   { ordered: true  });

    const drive = channels.drive;
    drive.onmessage = e => respond(drive, e.data);
    channels.drive.onopen  = () => { console.log('[webrtc] drive channel open'); setStatus('connected'); };
    channels.drive.onclose = () => finish(new Error('drive channel closed'));
    channels.servo.onopen  = () => console.log('[webrtc] servo channel open');
    channels.laser.onopen  = () => console.log('[webrtc] laser channel open');
    channels.status.onopen = () => console.log('[webrtc] status channel open');
    channels.status.onmessage = e => { console.log('[webrtc] ← status:', e.data); handleRobotStatus(e.data); };
    channels.logs.onopen    = () => console.log('[webrtc] logs channel open — robot log output will appear here');
    channels.logs.onmessage = e => console.log('[robot]', e.data.trimEnd());

    // ── Receive robot video + audio ───────────────────────────────────────────
    const robotVideo = document.getElementById('robotVideo');
    const robotAudio = document.getElementById('robotAudio');
    let   videoTrackCount = 0;

    pc.ontrack = (event) => {
      console.log('[webrtc] ontrack:', event.track.kind, 'id=' + event.track.id, 'readyState=' + event.track.readyState);
      event.track.onended = () => console.warn('[webrtc] robot', event.track.kind, 'track ended id=' + event.track.id);
      if (event.track.kind === 'video') {
        // First video track is the main camera; additional tracks could be added later.
        if (videoTrackCount === 0) {
          robotVideo.muted = true; // video only; iOS autoplays muted video
          robotVideo.srcObject = new MediaStream([event.track]);
          // Low Power Mode and similar can refuse autoplay: retry on a tap.
          document.addEventListener('pointerdown', () => robotAudio.play().then(() => robotVideo.play()).catch(() => {}));
          robotVideo.play().catch(e => console.warn('[webrtc] robotVideo autoplay blocked:', e));
        }
        videoTrackCount++;
      } else if (event.track.kind === 'audio') {
        robotAudio.srcObject = new MediaStream([event.track]);
        applyMutes(); // unmuted unless the pilot chose "Mute robot"
        robotAudio.play().catch(e => console.warn('audio autoplay blocked:', e));
      }
    };

    // Declare that we want to receive robot video + audio.
    pc.addTransceiver('video', { direction: 'recvonly' });
    pc.addTransceiver('audio', { direction: 'recvonly' });

    // ── Pilot's own camera + mic → robot screen ───────────────────────────────
    try {
      localStream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: 'user', width: { ideal: 640 }, height: { ideal: 480 } },
        audio: true,
      });
      if (ended) {
        localStream.getTracks().forEach(track => track.stop());
        return;
      }
      setMicStream(localStream);
      document.getElementById('localVideo').srcObject = localStream;
      localStream.getTracks().forEach(track => pc.addTrack(track, localStream));
    } catch (err) {
      console.warn('getUserMedia failed (control-only mode):', err);
    }

    if (ended) return;

    // ── ICE candidates: trickle from browser → robot ─────────────────────────
    pc.onicecandidate = (e) => {
      if (!e.candidate) return;
      ws.send(JSON.stringify({
        type:          'ice-candidate',
        candidate:     e.candidate.candidate,
        sdpMid:        e.candidate.sdpMid,
        sdpMLineIndex: e.candidate.sdpMLineIndex,
      }));
    };

    pc.onconnectionstatechange = () => {
      const state = pc.connectionState;
      console.log('WebRTC connection state:', state);
      if (state === 'connected') { attempt = 0; setStatus('connected'); }
      if (state === 'disconnected' || state === 'failed') setStatus(state);
    };

    // ── Create offer and send to robot ───────────────────────────────────────
    const offer = await pc.createOffer();
    await pc.setLocalDescription(offer);

    // Wait for all ICE candidates to be gathered (avoids multiple round-trips on LAN).
    await waitForIceGathering(pc);
    if (ended) return;

    ws.send(JSON.stringify({ type: 'offer', sdp: pc.localDescription.sdp }));

    // ── Signaling loop: process messages from robot ───────────────────────────
    // ICE candidates from the robot may arrive before the answer is processed
    // (trickle ICE race), so queue them and drain once remote desc is set.
    let remoteDescSet = false;
    const pendingCandidates = [];

    ws.onmessage = async (event) => {
      const msg = JSON.parse(event.data);
      switch (msg.type) {
        case 'answer':
          await pc.setRemoteDescription({ type: 'answer', sdp: msg.sdp });
          remoteDescSet = true;
          for (const c of pendingCandidates) {
            await pc.addIceCandidate(c).catch(e => console.warn('[webrtc] addIceCandidate (queued):', e));
          }
          pendingCandidates.length = 0;
          break;
        case 'ice-candidate':
          if (msg.candidate) {
            const init = { candidate: msg.candidate, sdpMid: msg.sdpMid, sdpMLineIndex: msg.sdpMLineIndex };
            if (remoteDescSet) {
              await pc.addIceCandidate(init).catch(e => console.warn('[webrtc] addIceCandidate:', e));
            } else {
              pendingCandidates.push(init);
            }
          }
          break;
      }
    };
  }
}

// Report received video to the robot's log: the first 20 s of a session, then
// only while no new frames are arriving.
function reportVideo(pc) {
  const logs = channels, start = Date.now();
  let last = 0, rotated = 0;
  // iOS Safari can stop drawing a WebRTC video after the phone is rotated,
  // although frames keep arriving. Reattaching the stream restarts it.
  const onRotate = () => {
    rotated = 3; // also report the next few samples
    setTimeout(() => {
      const video = document.getElementById('robotVideo');
      if (!video?.srcObject) return;
      video.srcObject = video.srcObject;
      video.play().catch(e => console.warn('[webrtc] replay after rotation:', e));
    }, 500);
  };
  globalThis.addEventListener?.('orientationchange', onRotate);
  const timer = setInterval(async () => {
    if (pc.connectionState === 'closed') {
      clearInterval(timer);
      globalThis.removeEventListener?.('orientationchange', onRotate);
      return;
    }
    const stats = await pc.getStats?.();
    let v;
    stats?.forEach(s => { if (s.type === 'inbound-rtp' && s.kind === 'video') v = s; });
    const decoded = v?.framesDecoded ?? 0, stalled = decoded === last;
    last = decoded;
    if ((Date.now() - start > 20000 && !stalled && !rotated) || logs.logs?.readyState !== 'open') return;
    const video = document.getElementById('robotVideo');
    logs.logs.send(`t=${Math.round((Date.now() - start) / 1000)} packets=${v?.packetsReceived ?? 0} lost=${v?.packetsLost ?? 0} ` +
      `frames=${v?.framesReceived ?? 0} decoded=${decoded} key=${v?.keyFramesDecoded ?? 0} pli=${v?.pliCount ?? 0} ` +
      `rotated=${rotated ? (rotated--, 1) : 0} paused=${video?.paused} size=${video?.videoWidth}x${video?.videoHeight} ice=${pc.iceConnectionState}`);
  }, 2000);
}

function waitForIceGathering(pc) {
  return new Promise(resolve => {
    if (pc.iceGatheringState === 'complete') return resolve();
    const check = () => {
      if (pc.iceGatheringState === 'complete') {
        pc.removeEventListener('icegatheringstatechange', check);
        resolve();
      }
    };
    pc.addEventListener('icegatheringstatechange', check);
    // Safety timeout: don't wait more than 2 seconds on LAN.
    setTimeout(resolve, 2000);
  });
}

// Auto-start when the page loads.
start();