import test from 'node:test';
import assert from 'node:assert/strict';
import {setTimeout as delay} from 'node:timers/promises';

test('socket loss during camera startup releases late tracks and sends one replacement offer', async () => {
  let socket, attempts = 0, stopped = 0, offers = 0, closed = 0;
  globalThis.location = {protocol:'http:',host:'localhost'};
  globalThis.document = {getElementById: () => ({})};
  globalThis.setInterval = () => {};
  globalThis.fetch = async () => ({ok:true,json:async () => null});
  globalThis.WebSocket = class {
    constructor(){socket=this; attempts++;queueMicrotask(()=>this.onopen());}
    close(){this.onclose?.();}
    send(data){if(JSON.parse(data).type==='offer') offers++;}
  };
  globalThis.RTCPeerConnection = class {
    iceGatheringState='complete'; localDescription={sdp:'test'};
    createDataChannel(){return {};}
    addTransceiver(){} addTrack(){} createOffer(){} setLocalDescription(){}
    close(){closed++;}
  };
  Object.defineProperty(navigator,'mediaDevices',{value:{getUserMedia:async()=>{
    if(attempts===1) socket.close();
    return {getTracks:()=>[{stop(){stopped++;}}]};
  }}});
  await import('../pilot/js/webrtc.js');
  await delay(600);
  assert.deepEqual({attempts,stopped,offers,closed},{attempts:2,stopped:1,offers:1,closed:1});
});
