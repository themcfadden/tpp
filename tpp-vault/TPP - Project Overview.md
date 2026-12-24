---
title: TPP - Project Overview
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Project Overview

## Owner's goal
Control a Raspberry Pi 4 telepresence robot from a remote computer over the internet using a web browser and WebRTC. The robot uses a **USB webcam**, not the CSI camera described in the README.

## Existing design at `838fd1a` — source inspection only
- `robot/`: Go and Pion handle signaling, WebRTC, webcam capture, microphone input and hardware commands. Video capture prefers MJPEG, with software VP8 encoding. Audio uses Opus.
- `pilot/`: the browser shows the robot feed and sends pilot media and controls. A second local WebRTC connection forwards pilot audio and video to Chromium on the robot display.
- `robot/internal/hardware/`: Maestro servo and laser control; drive defaults to no-op. The UART framing still needs confirmation against actual hardware.
- `deploy/`: user services and kiosk launch scripts. Their presence does not establish what is running on the Pi.

Source: `/home/mattmc/MattMcFadden/Projects/tpp`. This vault is the `tpp-vault/` directory beneath it. Start with [[TPP - Agent Start Here]]. See [[TPP - Decisions and Questions]] before treating any proposed change as settled.
