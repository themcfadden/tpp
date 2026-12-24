---
title: TPP - Roadmap and Backlog
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Roadmap and Backlog

## Status · 2026-12-24
**LAN bench:** Two-way audio, video, refresh and restart passed on the previous build. The matched watchdog and pilot are now deployed with Maestro disabled and no-op drive. Internet access and powered motion remain untested.

> [!important] Next check
> Repeat the LAN call and reconnect with the new pilot. Keep outputs inhibited. The 300 ms software deadline passed simulation, not a physical stopping test.

Checked lines record completed work at the stated scope. Open lines retain the remaining acceptance criteria under the original task IDs. See [[TPP - Build Journal]] for evidence, [[TPP - Decisions and Questions]] for owner choices and [[TPP - Handoff and Work Queue]] for claims.

**Suggested order:** Finish simulated TPP-02 safety and outstanding TPP-01 measurements in parallel. Fix TPP-02/03 before live operation. Use the baseline to choose TPP-05 changes. Complete TPP-04 before external access and TPP-06 before driving. Add tests throughout; finish with TPP-07. Claim work in [[TPP - Handoff and Work Queue]] and link each completed item to evidence in [[TPP - Build Journal]].

## TPP-01 · Establish a reproducible baseline
- [x] **01a · Inventory.** Identified Pi 4 B rev 1.4, Debian 13 ARM64, webcam 048e:0880, USB microphone, HDMI speakers and Mini Maestro 12. Four servos occupy channels 0–3. [[TPP - Build Journal#2026-12-24 · TPP-01 Pi deployment|Evidence]]
- [ ] **01a · Remaining.** Record cooling, supply ratings and drive hardware. Confirm stable device selection and resolve conflicting servo assignments against actual wiring.
- [x] **01b · Build.** Established toolchain and build baseline. Go 1.26.3, Pi libvpx 1.15.0 and ALSA 1.2.14. Host build, vet and race suite passed before watchdog changes; native Pi build, vet and ordinary tests passed. Pi race runtime aborted before tests (39-bit VMA, requires 48). Use omen for race checks. The subsequent shutdown regression was resolved in 02b. [[TPP - Build Journal#2026-12-24 · TPP-01 Pi deployment|Evidence]]
- [x] **01c · Measure.** Completed a two-way LAN call with software outputs inhibited. Capture configured MJPEG 640×480 at 30 fps. Ten-second sample: 51.5% total CPU busy; robot 125% and kiosk 51.7% of one core, 85.4/169.6 MiB PSS respectively. 49.6 °C, no throttling. Owner found lag acceptable. [[TPP - Build Journal#2026-12-24 · TPP-01c first LAN call|Evidence]]
- [ ] **01c · Remaining.** Compare matched idle, capture-only and full-call runs with actuator power isolated. Record negotiated codecs, delivered fps, bitrate, loss, glass-to-glass delay, echo and sustained thermal behavior. Configured fps is not delivered fps.

## TPP-02 · Prevent unintended motion and laser output
`pilot/js/{controls,protocol,webrtc}.js`, `robot/internal/control/{dispatcher,watchdog}.go`, `robot/internal/webrtc/peer.go`, `robot/cmd/robot/main.go`

- [x] **02a · Expire motion.** Local Go prototype and Pion loopback test: 20 Hz robot challenges, 300 ms expiry from issue time, neutral required first. Fake drive stopped with the channel still connected after replies ceased. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [x] **02a · Browser replies deployed.** Tested stale, reordered and duplicate input and exact expiry with simulated time. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [ ] **02a · Remaining.** Validate provisional limits against jitter and later measured stopping distance.
- [x] **02b · Centralize shutdown.** Host tests passed for emergency stop, signaling close and browser focus loss. Added input cleanup for hidden tabs, pointer loss and gamepad removal. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [x] **02b · Stop and rearm.** Fixed shutdown revocation. Added STOP, Space, reliable fallback and neutral gating. Chromium test proved a held key did not resume motion after expiry. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [ ] **02b · Remaining.** Exercise device loss, actual process termination, stalled hardware writes, pointer and gamepad recovery on the bench.
- [x] **02c · Fail laser off.** Maestro disabled on the Pi. Deployed reliable channel accepts stop, not laser-on or aim. Pilot now shows a locked Pointer pad. Loopback test rejected legacy enable. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [ ] **02c · Remaining.** Keep locked off. Before any future enablement, add expiring hold, independent off path, safe parking order, stale command rejection, fault reporting and truthful UI. Software state is not hardware feedback.
- [x] **02d · One pilot.** Exclusive pilot slot acquired before media and relay setup. Competing WebSocket rejected with HTTP 409 in host test. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [x] **02d · Session isolation.** Old callbacks cannot regain drive or close a replacement session in host regression tests. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [ ] **02d · Remaining.** Exercise overlapping real tabs during reconnect.

**Exit:** Fake-clock and fake-device tests demonstrate safe output even when the last stop is lost or signaling remains connected. Record actual worst-case stop time separately during authorized TPP-06 tests. Software cannot guarantee shutdown after a Pi crash.

## TPP-03 · Make sessions and hardware access reliable
`robot/internal/webrtc/peer.go`, `robot/internal/media/media.go`, `pilot/display.html`, `pilot/js/webrtc.js`

- [x] **03a · Serialize writes.** Reproduced the pilot SDP/ICE race in Chromium integration, added a write mutex, deadline and teardown on failure. Three race-enabled runs passed. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [x] **03b · Isolate state.** Added dispatcher mutex for shared command state and hardware writes. [[TPP - Build Journal#2026-12-24 · First safety changes (TPP-01/02/03)|Evidence]]
- [ ] **03b · Remaining.** Prioritize stops, isolate per-session logging, relays and teardown, and stress overlapping callbacks under race detection.
- [x] **03c · Recover calls.** Deployed bounded socket retries and startup cleanup after first refresh failed. Three refreshes restored Pi video in 4, 6 and 5 seconds. Owner also confirmed browser restart recovery. [[TPP - Build Journal#2026-12-24 · TPP-03c browser restart passed|Evidence]]
- [ ] **03c · Remaining.** Exercise failed ICE with signaling intact, network loss, late audio, device removal and kiosk restart. Check resource growth and stale controls.
- [x] **03d · Startup safeguards (host only).** Removed automatic centering, defaulted Maestro to disabled and tested explicit channel and calibration checks. [[TPP - Build Journal#2026-12-24 · Startup safeguards|Evidence]]
- [x] **03d · Calibrator.** Built, tested and running on the Pi; no servo moved yet. [[TPP - Build Journal#2026-12-24 · Servo calibrator|Evidence]]
- [x] **03d · Bench check.** Owner confirmed all four servos work. Saved roles verified: camera 0/1, pointer 2/3 (pan/tilt). Limits remain defaults, not verified mechanical endpoints.
- [x] **03d · Pilot aiming deployed.** Saved calibration drives Camera and Pointer pads. [[TPP - Build Journal#2026-12-24 · Live bench aiming|Evidence]]
- [x] **03d · Confirm real movement and direction from the pilot.** Owner: working as expected on the loose bench servos.
- [ ] **03d · Validate servo mapping.** Load saved assignments and limits in the robot program and deploy the startup safeguards. Check whether ±45° tilt should use the full calibrated range or intentionally use half. Test center, endpoints, direction and independent limits in a fake Maestro before authorized bench checks.

**Exit:** Repeated connects, refreshes, disconnects and device failures leave one pilot, no stale media or commands, and bounded resource use.

## TPP-04 · Support secure internet calls
`robot/cmd/robot/main.go`, `robot/internal/webrtc/peer.go`, `pilot/js/webrtc.js`, `pilot/js/ui.js`

- [x] **04a · Choose reachability.** Owner chose ordinary browser access without VPN and owns devicesmith.com. Tested local SSH forwarding only. [[TPP - Decisions and Questions|Owner requirements]] · [[TPP - Build Journal#2026-12-24 · Pilot preflight|Local test]]
- [ ] **04a · Remaining.** Choose hosting, login policy, costs and recovery plan. `tpp.devicesmith.com` and Cloudflare are proposals. Do not expose raw port 8080.
- [ ] **04b · Authenticate and authorize.** Serve the remote UI over HTTPS with WSS; verify pilot camera/mic permission and show degraded mode visibly. Check pilot identity and WebSocket origin before allocating resources. Restrict display, health, reconnect, debug and log access to their intended audiences. Test unauthorized, expired and revoked sessions.
- [ ] **04c · Provide TURN fallback.** Configure both remote peers with STUN and short-lived TURN credentials. Keep server secrets out of browser assets, Git and logs. Test direct and forced-relay calls across separate networks, including restricted UDP. Record the selected candidate pair, reconnect results and relay usage. A signaling tunnel alone does not relay WebRTC media.

**Exit:** Authorized pilots can exchange audio, video and simulated controls on both routes. Unauthorized clients cannot view, drive or displace the pilot. Verify safe behavior during network loss before enabling real hardware.

## TPP-05 · Reduce Pi load and latency
`robot/internal/media/media.go`, `robot/config/config.go`, `robot/internal/webrtc/peer.go`, `pilot/display.html`

- [x] **05a · Compare video paths.** Webcam offers MJPEG and YUYV, not H.264. 720p advertises 30 fps MJPEG versus 10 fps YUYV. Pi `/dev/video11` advertises H.264. [[TPP - Build Journal#2026-12-24 · TPP-01 Pi deployment|Evidence]]
- [ ] **05a · Remaining.** Compare software VP8 with supported GStreamer/V4L2 encoding. Probe plugins, keyframes, negotiation, timestamps, latency and fallback. No direct H.264 passthrough on this camera.
- [ ] **05b · Adapt quality.** Make capture mode, resolution, fps and bitrate configurable. Connect congestion feedback to encoder limits where supported. Test constrained upload, loss and recovery. Compare 480p and 720p only where supported; prioritize current frames and responsive controls over resolution.
- [x] **05c · Check two-way audio and display.** Fixed missing return sound by switching Chromium from analog to the HDMI display. Installed and verified PipeWire configuration and saved default. Owner confirmed two-way audio. [[TPP - Build Journal#2026-12-24 · Two-way bench audio confirmed|Evidence]]
- [x] **05c · Echo.** Owner reports acceptable echo on the current bench.
- [ ] **05c · Remaining.** Check reboot persistence, sync and sustained kiosk overhead. Consider native playback only if measurements justify it.

**Exit:** Publish comparable TPP-01 measurements and tradeoffs. Agree on quality and thermal targets with the owner; record the selected path and rollback plan before migration.

## TPP-06 · Integrate the physical robot
`robot/internal/hardware/`, `robot/internal/control/{dispatcher,watchdog}.go`, `pilot/js/ui.js`

- [ ] **06a · Confirm drive interface.** Verify controller model, wiring, polarity, protocol and safe speed/acceleration limits. Treat ASCII `L… R…` as a placeholder until confirmed. Test differential mixing, clamping, serial errors and safe startup in simulation. Keep no-op as the development default.
- [ ] **06b · Verify independent shutdown.** Confirm controller watchdog, physical stop and safe output defaults on reset, process death, serial loss and power interruption. With owner approval, test on a restrained bench with wheels clear and laser disabled. Record stop times and distances before supervised floor trials.
- [ ] **06c · Report operating state.** Show armed/stopped state, faults, control freshness and actual media health. Add battery, Wi-Fi and temperature where measurable. Mark unavailable or stale data explicitly.

**Exit:** Demonstrate direction, limits, stop and no automatic restart under faults. Keep laser power disabled unless separately authorized and independently protected.

## TPP-07 · Make releases repeatable
- [x] **07a · Automate checks.** Added host regression tests for dispatcher, Pion loopback, exclusive admission, signaling, browser input and startup recovery. Four Node tests passed; Chromium integration available via `TPP_BROWSER_TEST=1`. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [ ] **07a · Remaining.** Add motor and fault coverage, and automate build, vet, tests and race checks in CI. Keep hardware checks separate.
- [ ] **07b · Remove misleading paths.** Confirm callers before removing unused signaling helpers, `PlayPilotAudio` and placeholder imports. Verify or retire `build-arm` for native codec dependencies. Ensure deployment does not launch a second robot process.
- [ ] **07c · Repair documentation.** Update `README.md`, `.github/copilot-instructions.md`, Makefile guidance and media comments for the USB webcam, actual codecs, camera and laser controls, gamepad mapping, HTTPS and safe development. Supply a sanitized example config; confirm a clean install follows the documented steps.
- [x] **07d · Run acceptance trials.** Backed up original deployment, staged disabled-output build separately and verified running service, assets, refresh and restart recovery. [[TPP - Build Journal#2026-12-24 · TPP-03c refresh retest passed|Evidence]]
- [ ] **07d · Remaining.** Test cold boot, prolonged calls, network failure, service restart, rollback and direct/relayed routes. Record revision, environment and results.

**Exit:** Another operator can deploy from a clean checkout, reproduce checks and recover a failed session without unintended movement.
- [x] **07 · Persistent install (part).** `make deploy` updates the running services; verified across a reboot. [[TPP - Build Journal#2026-12-24 · Persistent install and reboot|Evidence]]
- [x] **05 · Hardware video encoding (part).** 29 fps at about half the previous CPU. iPhone and latency checks remain. [[TPP - Build Journal#2026-12-24 · Hardware H.264 video|Evidence]]
- [x] **05 · Robot video viewed on iPhone during rotation.** Owner accepted. [[TPP - Build Journal#2026-12-24 · Rotation fix accepted|Evidence]]
- [ ] **05 · iPhone camera on Pi display.** Confirm repeated rotations without a persistent freeze. [[TPP - Build Journal#2026-12-24 · Pi display recovery]]
