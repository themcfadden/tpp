---
title: TPP - Roadmap and Backlog
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Roadmap and Backlog

The owner wants browser-based telepresence over the internet. This plan translates the **static review of `838fd1a`** into testable work. No Pi performance measurements or runtime failures were established. Options and numerical targets are proposals, not approvals. See [[TPP - Decisions and Questions]].

**Suggested order:** Begin TPP-01 and simulated TPP-02 tests in parallel. Fix TPP-02/03 before live operation. Use the baseline to choose TPP-05 changes. Complete TPP-04 before external access and TPP-06 before driving. Add tests throughout; finish with TPP-07. Claim work in [[TPP - Handoff and Work Queue]] and link each completed item to evidence in [[TPP - Build Journal]].

## TPP-01 · Establish a reproducible baseline
- [ ] **01a · Inventory.** Record Pi 4 model, OS/architecture, cooling, power, webcam model, microphone, speaker, display, Maestro channel map and drive controller. Capture `v4l2-ctl --list-devices` and `--list-formats-ext` for the actual webcam. Identify stable device names; verify which devices the application opens.
- [ ] **01b · Build.** Record Go and native dependency versions. From `robot/` run `go build ./...`, `go vet ./...` and `go test -race ./...` on a supported host. Separate missing prerequisites from code failures. Repeat a native build on the Pi.
- [ ] **01c · Measure.** With actuators physically disabled, make a two-way LAN call. Record requested versus negotiated format, delivered fps, bitrate, glass-to-glass delay, audio echo, CPU by process, memory, temperature and throttling over time. Compare idle, capture-only and full kiosk operation. The code requests 640×480 at 30 fps and defaults to 1 Mbps; these are not results.

## TPP-02 · Prevent unintended motion and laser output
`pilot/js/{controls,protocol,webrtc}.js`, `robot/internal/control/dispatcher.go`, `robot/internal/webrtc/peer.go`, `robot/cmd/robot/main.go`

- [ ] **02a · Expire motion.** Change-only drive messages can lose the final stop on the unordered channel. Send fresh drive state periodically while enabled; reject stale, reordered and prior-session commands. Stop on a robot-side deadline independent of ICE. Evaluate 20 Hz and 300 ms as starting hypotheses only; set limits from measured stopping distance and network jitter.
- [ ] **02b · Centralize shutdown.** Stop and disarm on explicit stop, expired input, channel or signaling close, failed/disconnected/closed peer, media failure, session replacement and process shutdown. Clear held inputs on blur, hidden tab, pointer loss and gamepad removal. Require neutral input and deliberate rearm; a held stick must not override an emergency stop.
- [ ] **02c · Fail laser off.** Keep disabled by default. Expire hold-to-enable locally, turn off before any safe parking action and on all shutdown paths. Separate frequent aim updates from reliable off commands. Prevent delayed messages from re-enabling output. Report write failures rather than presenting requested state as verified hardware state.
- [ ] **02d · One pilot.** Acquire exclusive control before resetting relays or opening devices. Reject competing sessions; revoke old callbacks on transfer. Test two tabs, refresh and late packets from the previous pilot.

**Exit:** Fake-clock and fake-device tests demonstrate safe output even when the last stop is lost or signaling remains connected. Record actual worst-case stop time separately during authorized TPP-06 tests. Software cannot guarantee shutdown after a Pi crash.

## TPP-03 · Make sessions and hardware access reliable
`robot/internal/webrtc/peer.go`, `robot/internal/media/media.go`, `pilot/display.html`, `pilot/js/webrtc.js`

- [ ] **03a · Serialize writes.** The pilot answer and ICE callbacks share a WebSocket without the display path’s write lock. Use a single writer or lock, bounded writes and consistent teardown. Stress simultaneous ICE and SDP traffic.
- [ ] **03b · Isolate state.** Protect dispatcher status, servo and laser state; serialize serial commands and give stop priority. Keep logs, relays and cleanup scoped to the owning session. Exercise overlapping callbacks under the race detector; a passing run covers only executed paths.
- [ ] **03c · Recover calls.** Handle initial socket failure, failed ICE with an open socket, late or missing audio, camera/mic removal and kiosk restart. Release tracks, timers and input loops. Verify a fresh call restores sound and live frames without retaining control or leaking resources.
- [ ] **03d · Validate servo mapping.** Check whether ±45° tilt should use the full calibrated range or intentionally use half. Compare startup’s fixed 1500 µs with calibrated zero. Test center, endpoints, direction and independent limits in a fake Maestro before authorized bench checks.

**Exit:** Repeated connects, refreshes, disconnects and device failures leave one pilot, no stale media or commands, and bounded resource use.

## TPP-04 · Support secure internet calls
`robot/cmd/robot/main.go`, `robot/internal/webrtc/peer.go`, `pilot/js/webrtc.js`, `pilot/js/ui.js`

- [ ] **04a · Choose reachability.** Decide between private network access for managed computers and a public HTTPS pilot site with authenticated outbound robot signaling for ordinary browsers. Compare self-managed Pion with a managed service only if justified. Document trust, operating costs and recovery. Do not expose raw port 8080.
- [ ] **04b · Authenticate and authorize.** Serve the remote UI over HTTPS with WSS; verify pilot camera/mic permission and show degraded mode visibly. Check pilot identity and WebSocket origin before allocating resources. Restrict display, health, reconnect, debug and log access to their intended audiences. Test unauthorized, expired and revoked sessions.
- [ ] **04c · Provide TURN fallback.** Configure both remote peers with STUN and short-lived TURN credentials. Keep server secrets out of browser assets, Git and logs. Test direct and forced-relay calls across separate networks, including restricted UDP. Record the selected candidate pair, reconnect results and relay usage. A signaling tunnel alone does not relay WebRTC media.

**Exit:** Authorized pilots can exchange audio, video and simulated controls on both routes. Unauthorized clients cannot view, drive or displace the pilot. Verify safe behavior during network loss before enabling real hardware.

## TPP-05 · Reduce Pi load and latency
`robot/internal/media/media.go`, `robot/config/config.go`, `robot/internal/webrtc/peer.go`, `pilot/display.html`

- [ ] **05a · Compare video paths.** Keep Go/Pion and the browser as the reference. Compare current MJPEG/default capture → software VP8 against browser-compatible webcam H.264 passthrough if available, then a GStreamer/V4L2 hardware encoder if supported. Probe installed devices and plugins; do not assume MMAL, hardware JPEG decode or a fixed device number. Verify codec negotiation, keyframe requests, timestamps and fallback.
- [ ] **05b · Adapt quality.** Make capture mode, resolution, fps and bitrate configurable. Connect congestion feedback to encoder limits where supported. Test constrained upload, loss and recovery. Compare 480p and 720p only where supported; prioritize current frames and responsive controls over resolution.
- [ ] **05c · Check two-way audio and display.** Measure microphone selection, speaker playback, echo, sync and kiosk overhead. Chromium currently plays pilot audio. Keep the relay unless measurements justify native GStreamer playback; compare startup, reconnect and sustained resource use before replacing it.

**Exit:** Publish comparable TPP-01 measurements and tradeoffs. Agree on quality and thermal targets with the owner; record the selected path and rollback plan before migration.

## TPP-06 · Integrate the physical robot
`robot/internal/hardware/`, `robot/internal/control/dispatcher.go`, `pilot/js/ui.js`

- [ ] **06a · Confirm drive interface.** Verify controller model, wiring, polarity, protocol and safe speed/acceleration limits. Treat ASCII `L… R…` as a placeholder until confirmed. Test differential mixing, clamping, serial errors and safe startup in simulation. Keep no-op as the development default.
- [ ] **06b · Verify independent shutdown.** Confirm controller watchdog, physical stop and safe output defaults on reset, process death, serial loss and power interruption. With owner approval, test on a restrained bench with wheels clear and laser disabled. Record stop times and distances before supervised floor trials.
- [ ] **06c · Report operating state.** Show armed/stopped state, faults, control freshness and actual media health. Add battery, Wi-Fi and temperature where measurable. Mark unavailable or stale data explicitly.

**Exit:** Demonstrate direction, limits, stop and no automatic restart under faults. Keep laser power disabled unless separately authorized and independently protected.

## TPP-07 · Make releases repeatable
- [ ] **07a · Automate checks.** Add motor, dispatcher, session and browser input regression tests alongside Maestro tests. Run build, vet, tests and race checks in CI with native dependencies. Keep hardware-only checks separate.
- [ ] **07b · Remove misleading paths.** Confirm callers before removing unused signaling helpers, `PlayPilotAudio` and placeholder imports. Verify or retire `build-arm` for native codec dependencies. Ensure deployment does not launch a second robot process.
- [ ] **07c · Repair documentation.** Update `README.md`, `.github/copilot-instructions.md`, Makefile guidance and media comments for the USB webcam, actual codecs, camera and laser controls, gamepad mapping, HTTPS and safe development. Supply a sanitized example config; confirm a clean install follows the documented steps.
- [ ] **07d · Run acceptance trials.** Verify cold boot into kiosk, extended calls, browser refresh, lost connectivity, service restart and recovery. Record revision, environment, direct/relay route, observed results, failures and rollback steps. Distinguish simulated, bench and supervised internet trials.

**Exit:** Another operator can deploy from a clean checkout, reproduce checks and recover a failed session without unintended movement.
