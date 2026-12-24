---
title: TPP - Project Overview
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Project Overview

## Owner's goal
Control a Raspberry Pi 4 telepresence robot from a remote computer over the internet using a web browser and WebRTC. The robot uses a **USB webcam**, not the CSI camera described in the README.

## Current bench · 2026-12-24 · `tppv4` at `5820388`
- **Connect:** With Tailscale connected, open https://tpp.taile0e0db.ts.net/ and allow camera and microphone access. Close any other pilot tab first. Tailscale Serve proxies HTTPS to loopback port 8080; no SSH tunnel is needed. This is not public access.
- **Pi → pilot:** Go/Pion serves the browser UI and handles WebRTC. FFmpeg feeds webcam MJPEG to the Pi hardware H.264 encoder. In a short 640×480 comparison the pilot received 29.1 fps versus 11.7 with software VP8. See [[TPP - Build Journal#2026-12-24 · Hardware H.264 video|measurements and rollback]]. Audio uses Opus.
- **Pilot → Pi:** A second WebRTC connection relays the pilot to Chromium on the robot’s HDMI screen and speakers. The kiosk checks presented frames and can reconnect independently of pilot controls. Repeated iPhone rotations still need confirmation.
- **Controls:** Camera, Pointer and Drive use square pads. CENTER CAMERA requests calibrated center. Mute mic sends silence; Mute robot silences local playback. STOP and input expiry are software safeguards, not an independent emergency stop.
- **Hardware:** Mini Maestro 12 controls four loose 5 V SG90s. Bench roles: camera pan/tilt 0/1, pointer pan/tilt 2/3. Pointer parking can move servos at startup. No emitter is fitted, and drive is simulated. Final mechanics and travel limits are not validated.
- **Deployment:** `make deploy` targets `~/tppv4` on the Pi. User services `tppv4-robot` and `tppv4-kiosk` run the server and display. Machine settings stay in `~/tppv4/robot.env` and `~/servo-calibration.json`. See [[TPP - Handoff and Work Queue]] for the next check.

Source: `/home/mattmc/MattMcFadden/Projects/tpp`. This vault is the `tpp-vault/` directory beneath it. Start with [[TPP - Agent Start Here]]. See [[TPP - Decisions and Questions]] before treating any proposed change as settled.
