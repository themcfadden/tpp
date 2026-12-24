---
title: TPP - Build Journal
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Build Journal

## 2026-12-24 · Initial project record
- Reviewed source at `tppv4` / `838fd1a`. The earlier review was static: Go was absent locally and the Pi and Linux test host were unreachable. No build, runtime, thermal or hardware results were obtained. Performance expectations remain hypotheses.
- Created the repository entry point and [[TPP - Agent Start Here]] with linked planning and handoff notes. Captured review follow-ups in [[TPP - Roadmap and Backlog]]. No robot code, deployment or hardware changes.

## 2026-12-24 · Vault versioning and review follow-up
- Prepared `AGENTS.md` and `tpp-vault/` for tracking together on `tppv4`. Vault-local ignore rules keep Obsidian settings, trash and the starter tutorial local. See [[TPP - Decisions and Questions]].
- Expanded [[TPP - Roadmap and Backlog]] into 24 distinct tasks with acceptance checks. Updated [[TPP - Handoff and Work Queue]]. Verified note links and unique checklist IDs. No application changes, runtime checks or deployments.

## 2026-12-24 · First safety changes (TPP-01/02/03)
- Owner connected the Raspberry Pi. Read-only display health reported waiting-for-pilot. SSH public-key authentication was rejected. No pilot session, capture, install or deployment on the robot.
- Host baseline `f6bd842`: verified Go 1.26.3 archive and installed under `MattMcFadden/System/toolchains/tpp`. Original race suite passed. New regression tests failed before fixes: laser state survived emergency stop, signaling close missed stop, second pilot admitted, browser blur missed stop.
- Working tree: `robot/internal/control/dispatcher.go` serializes commands and attempts both stops; `robot/internal/webrtc/peer.go` adds exclusive pilot admission and teardown stop; `pilot/js/controls.js` releases inputs. Added adjacent Go tests and `tests/pilot-safety.test.mjs`.
- Host `go build ./...`, `go vet ./...`, `go test -race -count=3 ./...` in robot and Node focus-loss test passed. Loopback sockets and fake devices only. No proof of physical shutdown. A half-open socket can still occupy the slot. Remaining: drive and laser expiry, stale callbacks, shutdown, signaling writer, real browser tests and Pi baseline.

## 2026-12-24 · TPP-01 Pi deployment
- SSH working. Pi 4 B rev 1.4, Debian 13 arm64, Go 1.26.3, libvpx 1.15.0, ALSA 1.2.14. Idle sample 34.5 °C, throttled 0x0. Webcam 048e:0880, /dev/video0, USB audio capture. Advertised 720p MJPEG 30 fps or YUYV 10 fps; no direct H.264. Pi /dev/video11 advertises H.264. No live call benchmark.
- Mini Maestro 12 detected. Root config maps camera 2/3, laser aim 0/1, switch 4; nested config maps 0/1, 3/4, 2 respectively. Neither proves wiring. Keep disconnected from servo power until ratings and startup behavior verified. Proposed wiring: USB logic, separate rated VSRV supply, VSRV=VIN open. [Pololu guide pp. 13,16](https://www.pololu.com/docs/pdf/0J40/maestro.pdf).
- Verified backup `/home/mattmc/tpp-backup-l0tHjiGf`. Original ~/tppv4 untouched. Built working tree based on f6bd842 in `/home/mattmc/tpp-dev-RiFuLg5r`. Native control, WebRTC and Maestro tests passed. Systemd user drop-in `tppv4-robot.service.d/90-development.conf` selects this directory; regular make deploy still targets old tree. Verified running executable, MAESTRO_PORT=none and MOTOR_DRIVER=noop, served JS and waiting-for-pilot. Both services active. Removing drop-in would restore old hardware access; never roll back powered.

## 2026-12-24 · Bench readiness
- Owner reports servo supply connected; final hardware deferred. See [[TPP - Decisions and Questions]]. Both Pi services active, MAESTRO_PORT=none and MOTOR_DRIVER=noop verified. Temporary loopback SSH forward returned waiting-for-pilot, then closed. No media session or actuation.
- Pi race runtime aborted before tests (39-bit VMA vs 48 required); use host race checks and native Pi ordinary tests. Next: two-way bench call with actuator power disconnected.

## 2026-12-24 · Pilot preflight
Omen detects USB CAMERA 32e6:9221 as default video and mono audio input. Loopback-only forward on port 18080 returned waiting-for-pilot. Pi still has Maestro disabled and no-op drive. No capture or call verified yet.

## 2026-12-24 · TPP-01c first LAN call
Owner confirms video both ways, Pi → omen audio and acceptable perceived lag, but not omen → Pi sound. Pi reports both tracks playing. Chrome capture active on omen. Pi Chromium routed to analog headphone jack, unmuted. Output monitor peak 5636 (signed 16-bit; non-silent, no audio saved). HDMI-A-2 connected and reports audio capability but no HDMI playback sink active. Confirm speaker wiring before routing; no changes made.

Pi V4L2 MJPEG 640×480 configured 30 fps (not measured delivery). Ten-second sample: 51.5% total busy, robot 125.0% of one core and 85.4 MiB PSS, kiosk 51.7% of one core and 169.6 MiB PSS. 49.6 °C, throttled 0x0. No browser stats or measured end-to-end latency yet.

## 2026-12-24 · HDMI audio routing
Owner confirmed display speakers. HDMI-A-2 active, vc4hdmi1. Raw Pro Audio failed on IEC958_SUBFRAME_LE; restored off profile. Created live PipeWire adapter `tpp_hdmi` using `hdmi:vc4hdmi1`, selected default at 45%, restored Chromium stream to 100%. Both links active; ALSA running stereo 48 kHz; nonzero monitor peak. No call restart. Await audibility confirmation before persisting adapter. No boot verification.

## 2026-12-24 · Two-way bench audio confirmed
Owner confirmed audible audio in both directions. Installed `deploy/pipewire/90-tpp-hdmi.conf` under `~/.config/pipewire/pipewire.conf.d/` on Pi. Compared bytes, verified `pw-config` merged the adapter and WirePlumber saved tpp_hdmi as default. Live stereo links active at 45%. No restart during call; reboot and reconnect remain unverified.

## 2026-12-24 · TPP-03c refresh failure
First refresh lost the call. Pi log shows normal WebSocket close 1001, no subsequent accepted pilot; tunnel and process healthy. Busy-slot rejection is plausible but not logged. Reproduced failure to retry a rejected WebSocket and a close during camera setup in tests/pilot-refresh.test.mjs and tests/pilot-startup.test.mjs. Updated pilot/js/webrtc.js with bounded retries and cleanup. All three Node tests passed. Backed up old JS as webrtc-before-refresh.FgK3UHWQ in active Pi development directory; deployed only JS and compared served bytes via tunnel. No restart. Await real refresh trial.

## 2026-12-24 · TPP-03c refresh retest passed
Owner confirmed refresh recovery. Pi logs show three successive session closures followed by new connections and kiosk video-playing confirmations. Latest health: connected, both media elements playing. This verifies refresh, not every recovery case.

## 2026-12-24 · TPP-03c browser restart passed
Owner confirmed successful recovery after browser restart. Pi health independently showed an active, connected session with both audio and video playing. No service restart or deployment required. Network loss and device removal are separate, untested cases.

## 2026-12-24 · Safety checkpoint and roadmap reconciliation
Paused TPP-02 at the owner's request to update the backlog. On omen, uncommitted changes atop `f6bd842` in `robot/internal/control/{dispatcher.go,watchdog.go,watchdog_test.go}` only for this watchdog increment. Local Pion loopback with fake motor exercised 50 ms challenges, neutral before movement, reliable stop, laser-on rejection and loss of input with the channel still open. `TestLostStop` passed. No physical timing measured. Browser heartbeat replies not implemented; this version is not deployed.

Recheck: `go build ./...` and `go vet ./...` passed. `go test -race -count=1 -v ./...` failed in `TestShutdownRevokesLateCommands`: a revoked callback produced drive after emergency stop. This is a behavioral failure, not a reported data race. Emergency stop, second pilot rejection and signaling-close tests passed. All three `node --test tests/*.test.mjs` tests passed. Do not enable hardware. See [[TPP - Roadmap and Backlog]].

## 2026-12-24 · Watchdog and pilot deployment
- Working tree atop `f6bd842`, not committed. Changed `robot/internal/control/`, `robot/internal/webrtc/`, `robot/cmd/robot/main.go`, `pilot/` and `tests/pilot-safety.test.mjs`. The Pi issues 20 challenges/s; each drive reply expires 300 ms after issue, not receipt. Duplicate, reordered and stale replies cannot renew control. Shutdown revokes ownership, stop failure inhibits new sessions, and rearming requires neutral before new input. STOP and Space send on both channels. Laser commands are locked out, not physically verified.
- `TestShutdownRevokesLateCommands` now passes. Fake time tested the 299/300 ms boundary. Isolated headless Chromium with production JS, Pion, no camera/mic and simulated motor dropped replies for 450 ms while W stayed held. Drive stopped and did not restart when traffic resumed. This exposed concurrent signaling writes in `peer.go`; serialized SDP/ICE writes and bounded them to five seconds.
- Omen: build, vet, `TPP_BROWSER_TEST=1 go test -race -count=3 ./...` and all four Node tests passed. Pi: native build, vet and ordinary tests passed. The optional Chromium test ran on omen only. Host results are not measured wheel stopping times.
- Pi: active `/home/mattmc/tpp-dev-DbN6DS8x` with matched browser assets. Verified previous disabled deployment `/home/mattmc/tpp-dev-RiFuLg5r` and saved its user service override in `/home/mattmc/tpp-dev-DbN6DS8x/previous.conf`. Verified new effective unit, running binary, MAESTRO_PORT=none, MOTOR_DRIVER=noop, no serial device open, both services active, matching HTTP assets and loopback protocol bytes. No hardware actuation or live call performed. Do not remove the override to roll back; use the saved disabled configuration.

## 2026-12-24 · Pilot visibility and audio feedback
Owner reports media working with more echo. Updated only `pilot/css/style.css`: white pads, labels and status, dark knobs and red STOP directly below the top-right preview. Checked five Chromium layouts and four Node tests. Backed up previous CSS and verified deployed bytes through the tunnel. No service restart or audio changes.

## 2026-12-24 · Pointer visibility
Updated `pilot/index.html`, `pilot/css/style.css` and `pilot/js/ui.js` atop dirty `f6bd842`: transparent pads and labels, visible disabled Pointer, renamed status text. Legacy wire names unchanged. Checked 12 Chromium window sizes, four Node tests and served bytes via tunnel. Backup `before-pointer.gTG9iACN` in active development directory. No service restart or hardware changes. Confirm channel assignments before considering actuation.

## 2026-12-24 · Startup safeguards
TPP-03d · Local changes atop `f6bd842` in `robot/config/{config,maestro_test}.go` and `robot/cmd/robot/{main,startup_test}.go`. Reproduced two unsolicited center requests using a recorder. Removed them. A configured port now requires `maestro_mapping_verified: true`, explicit unique Mini 12 assignments and valid camera limits. Do not set this flag until physically verified. An enabled controller still requests pointer off; software cannot confirm physical state or prevent board power-up motion. Old port configurations without verification fail startup unless overridden to `none`.

Omen build, vet, three race runs including Chromium and four Node tests passed. Live Pi call left alone; not deployed. Next: identify wires, servo models, voltage and whether a switch exists. Keep outputs inhibited.

## 2026-12-24 · Servo calibrator
TPP-03d · Owner: loose SG90 servos, 5 V bench supply, no pointer attached. Added `robot/cmd/calibrate/` and `Off`, `SetSpeed`, `Position` in `robot/internal/hardware/maestro/maestro.go`, uncommitted atop `f6bd842`.
- Separate loopback-only program; the robot service still has Maestro disabled. Channels 0-3 only, one powered at a time, 1000-2000 us by default and 600-2400 us by choice. All off at start, on exit, on focus loss and 500 ms after the last browser message. STOP invalidates commands in flight. Failed writes latch a fault.
- Omen: race tests including Chromium with a fake controller (move, Space stop, dropped connection) and four Node tests passed. Pi: native build and tests passed.
- Read-only Maestro query on the Pi: replies over USB, channels 0-4 output 0. No servo has been moved yet.
- Running on the Pi as transient user unit `tpp-calibrate` from `/home/mattmc/tpp-calibrate-ixqROuT7`, port 8090, saving to `~/servo-calibration.json`. Omen forward: http://127.0.0.1:18090. Does not restart after reboot. Stop with `systemctl --user stop tpp-calibrate`.
- Limits: a hard kill, USB loss or Pi crash can leave the last pulse active, so servo power is the real stop. The first move after power on is not speed limited. The robot program does not read the calibration file yet.

## 2026-12-24 · Owner bench check
All four loose servos work and echo is acceptable per owner. Pi `~/servo-calibration.json` and calibrator state agree: 0 camera pan, 1 camera tilt, 2 pointer pan, 3 pointer tilt. Each is 1000/1500/2000 µs, not reversed. Not a measured range for final hardware. No pointer switch fitted. Do not use legacy switch assignments; channel 2 is a servo. No changes to audio or deployment.

## 2026-12-24 · Live bench aiming
TPP-03d · Owner: "enable everything. this is on the bench. it is just moving servos". Uncommitted atop `f6bd842`.
- Camera and Pointer pads aim channels 0/1 and 2/3 using `~/servo-calibration.json` (`robot/config/axes.go`, `TPP_BENCH_FILE`). No switch output; drive stays no-op (no motor hardware). STOP, drive release, lease expiry and disconnect switch the four channels off.
- Signaling now requires same origin and bench mode listens on loopback only, so use the SSH forward; `http://tpp.local:8080` no longer works.
- Pi runs `/home/mattmc/tpp-dev-obacxJuJ`; calibrator stopped. Rollback: copy `/home/mattmc/tpp-dev-obacxJuJ/rollback-90-development.conf` over the service drop-in, daemon-reload, restart.
- Omen build, vet, race tests (Chromium moves both pads against fake servos) and five Node tests passed; Pi build passed. Startup log: four channels off, no restarts.
- Not verified: movement of real servos from the pilot page. The end-to-end attempt was refused because the owner's tab held the pilot slot.

## 2026-12-24 · Pilot aiming confirmed
TPP-03d · Owner reports live Camera and Pointer control from the pilot page works as expected. Loose bench servos only.

## 2026-12-24 · Tailscale Serve on the Pi
TPP-04 · Owner approved. Installed Tailscale 1.106.6 on the Pi (`tpp`), owner approved the device. `tailscale serve --bg 8080` gives https://tpp.taile0e0db.ts.net, tailnet only; Funnel not enabled. From omen: page 200 with valid certificate, health OK, websocket 409 because another pilot held the slot. iPhone test pending. Undo with `tailscale serve --https=443 off`.

## 2026-12-24 · iPhone robot video
TPP-03 / 05 · Owner saw no robot video on the iPhone; the Pi log showed the session connected. Cause not confirmed; suspected iOS autoplay. `pilot/js/webrtc.js`: mute the video element (audio has its own element), retry playback on tap, and show video statistics with `?debug`. webrtc Go tests and Node tests passed. Copied to the Pi without restart; previous file `/home/mattmc/tpp-dev-obacxJuJ/webrtc.js.before-ios`. iPhone result pending; uncommitted.
- Follow-up: phone statistics (sent to the robot log as `pilot report`) showed video bytes arriving, `codec none`, zero frames. `mediadevices` writes VP8 with payload type 96 regardless of negotiation. Added `robot/internal/media/payload.go` and a test to use the negotiated type; deployed with a restart (previous binary `tppv4-robot.before-report`). Autoplay was probably not the cause. Owner confirmed iPhone video works. Temporary statistics reporting removed and redeployed; the iOS mute and tap retry remain.

## 2026-12-24 · Persistent install and reboot
TPP-07 · Services now run from `~/tppv4`; `make deploy` installs units, kiosk scripts, audio config and a udev rule. Bench settings live in `~/tppv4/robot.env` (from `deploy/bench.env`, never overwritten). Removed the service drop-in and an old autostart entry that opened a second kiosk. Backup `~/tpp-backup-4jdbaDEV`; previous binary `~/tppv4/tppv4-robot.previous`.
- Owner power cycle: robot failed 8 times over about 90 s with the Maestro port busy (ModemManager probing it). It recovered because the unit has no start limit.
- Added `deploy/udev/70-tpp-maestro.rules` (`ID_MM_DEVICE_IGNORE`). Owner approved a reboot: zero robot restarts, no probing, four channels off, HDMI audio default, one kiosk, Tailscale URL 200. Kiosk retried once before Wayland was ready.
- Old `~/tpp-dev-*` folders are unused and can be deleted when the owner agrees.

## 2026-12-24 · No driver connection after reboot
TPP-07 · Owner could not connect. Every session failed with `GetUserMedia: failed to find the best driver`. `mediadevices` lists camera and microphone once at program start; after the ModemManager fix the robot started before they were ready (microphone suspected, not confirmed). A service restart fixed it. Added `robot/internal/media/devices.go`: with `TPP_REQUIRE_MEDIA=1` the robot exits until both exist and systemd retries; unit also starts after PipeWire. Deployed; owner's session dropped once and reconnected. **Not yet verified across a reboot.** With no camera or microphone the control page is now unavailable too.

## 2026-12-24 · Boot check verified
TPP-07 · The device-count check above did not work: all devices were listed but sessions still failed. Replaced `devices.go` with `probe.go`, which opens camera and microphone before serving. Reboot test (owner approved): first start logged `microphone not usable`, one retry 3 s later succeeded, and the first pilot connection received video.

## 2026-12-24 · Hardware H.264 video
TPP-05 · `robot/internal/media/hwvideo.go`: `ffmpeg` reads webcam MJPEG, encodes with the Pi 4 hardware encoder and sends RTP that the robot forwards; audio still uses `mediadevices`. Enabled by `VIDEO_ENCODER=h264-hw` in `~/tppv4/robot.env`; delete the line and restart to return to software VP8.

| Same headless driver over Tailscale, Pi display active | Software VP8 | Hardware H.264 |
|---|---|---|
| Frames per second received, 640x480 | 11.7 | 29.1 |
| Video bitrate, kbit/s | 565 | 983 |
| Robot service CPU, share of one core | 118% | 52% |
| Whole Pi busy | 41% | 27% |

One 30 s CPU sample and 50 s of video each. Race tests passed; ffmpeg exits when the session ends. The webcam alone delivered 24-28 fps. Not measured: latency. Owner confirmed video is good on iPhone. Not yet checked: this build across a reboot.

## 2026-12-24 · Owner reboot test
TPP-07 · Owner rebooted with the hardware-video build: "that time it went smooth". Timed from omen: page unreachable to served again in 52 s. Robot listening about 27 s after kernel start, after one retry because the microphone was not ready. Pilot connected, Pi display played video and audio. A single trial.

## 2026-12-24 · iPhone video failed once after switching from omen
TPP-05 · Owner closed the omen driver and connected by iPhone: video absent, then frozen; an iPhone refresh fixed it. The failed session (11:23:02-11:23:20) connected normally, controls worked and the robot logged no encoder or camera error; omen had disconnected 21 s earlier. Cause unknown: nothing records whether video packets left the robot or reached the phone. Next: add that diagnostic and reproduce.

## 2026-12-24 · iPhone video freezes on rotation
TPP-05 · Owner found the freeze happens when rotating the iPhone. While stuck, the phone had sent no stall report, so frames appeared to keep arriving: likely Safari stopped drawing them (not proven). `pilot/js/webrtc.js` now reattaches the video on `orientationchange`. Owner: "it seem more robust now"; reports show frames advancing across rotations. Video logging kept (`pilot video:` and encoder frame counts). A headless driver ran 16 connections without failure.

## 2026-12-24 · Rotation fix accepted
TPP-05 · Owner: "it is working very well. I consider it done."

## 2026-12-24 · Mute buttons
TPP-03 · Two buttons under STOP. "Mute mic" disables the pilot's microphone track, so silence is sent; "Mute robot" mutes playback in the pilot browser (the robot keeps sending). Choices survive reconnects, not a page reload. `pilot/js/audio.js` with a test; six Node tests pass; no overlap at four screen sizes. Copied to the Pi without restart. Audible effect not verified: the owner was connected.

## 2026-12-24 · Mute buttons missing on iPhone
TPP-03 · Owner saw the buttons on omen but not iPhone. Likely cause: the robot sent no `Cache-Control`, so Safari reused an old stylesheet (not confirmed). Pilot files now send `no-cache`; stylesheet and `webrtc.js` URLs carry `?v=2`. Deployed with a restart; owner check pending.

## 2026-12-24 · Square controls and pointer park
Owner verified the pointer parks correctly. Camera, Pointer and Drive now use transparent square pads with independent axis limits. All 12 corner cases passed, plus the previous pilot tests. Verified served CSS and JS on the Pi; no restart or physical motion test. Drive remains simulated.

## 2026-12-24 · Pi display recovery
TPP-05 atop `e51d73c`. The Pi reported playing while owner saw a frozen image. `pilot/display.html` now confirms actual presentation before ending keyframe requests and reconnects only the display after 3 s without frames (8 s at startup). One retry until 10 s of steady video or no pilot. `tests/display-frames.test.mjs` failed before the change; 11 Node checks passed after. Verified served bytes and restarted kiosk only (backup `~/tppv4/before-display.hyNqpMMW/display.html`). Live bench: 480×640, stall after 652 frames at 12:02:20, first 640×480 frame at 12:02:22 after one keyframe request. Recovery, not prevention; repeated rotations still need owner confirmation.

## 2026-12-24 · Controls and documentation check
TPP-02/03/07 · Reviewed source through `5820388` on `tppv4`. `b8b0367` added CENTER CAMERA (`pilot/index.html`, `pilot/js/controls.js`): pressing the label requests pan/tilt zero and resets the knob without starting a drag. The dispatcher maps zero to each saved axis center. ±90 pan and ±45 tilt span the calibrated ranges, not measured physical angles. Physical camera centering still needs confirmation.

`robot/cmd/robot/main.go` parks the pointer on bench startup; `robot/internal/control/dispatcher.go` parks on stop or expiry of fresh pointer commands. The pilot repeats aim while held. The owner confirmed parking, not an electrical cutoff. No emitter is attached. `e51d73c` added independent square travel. Reran `node --test tests/*.test.mjs` on omen: 11 passed. This documentation pass changed no code, deployed nothing and did not exercise hardware.

## 2026-12-24 · Roadmap priorities
TPP-07c · Documentation only, based on `93e4d0b`. Added [[TPP - Roadmap and Backlog#Recommended execution order|eight priorities]] and specific acceptance checks under the original milestone IDs. Bench verification comes before the private cellular trial. No hardware tests, deployment or new approvals.

For future entries include date, task ID, revision, environment, changes, checks and outcomes, limitations and follow-up. Link decisions rather than copying them.
