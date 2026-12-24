---
title: TPP - Roadmap and Backlog
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Roadmap and Backlog

## Status · 2026-12-24
**Bench:** Private Tailscale calls work with two-way media, hardware H.264 and four active loose servos. Drive is simulated; no pointer light is attached. The 300 ms software timeout is not a measured physical stop time.

> [!important] Next check
> Rotate the iPhone repeatedly while watching the Pi screen. One automatic recovery was observed. Check both mute directions and camera centering separately. Do not enable motors, a light or public access.

Checked lines record completed work at the stated scope. Open lines retain the remaining acceptance criteria under the original task IDs. See [[TPP - Build Journal]] for evidence, [[TPP - Decisions and Questions]] for owner choices and [[TPP - Handoff and Work Queue]] for claims.

## Recommended execution order
Use this order to choose work. Check off results under the existing task IDs below, not here. Planning does not authorize hardware changes or public access.

1. **Bench verification** (05c, 03d, 03c, 02d): rotate the phone, check mutes and camera center, then test pilot handoffs and competing tabs.
2. **Private cellular trial** (04a, 02a): with Wi-Fi off, verify the call, controls and safe recovery over Tailscale.
3. **Reliability and performance** (01a–c, 02a–b, 03b–c, 05a–c, 07d): reproduce freezes, measure long calls, test faults and cold boots, then tune quality.
4. **Pilot feedback** (06c): show control state, media health and available hardware readings.
5. **Drive integration** (06a–b, 02a–b): choose hardware, design power and independent stopping, simulate, then obtain approval for restrained tests.
6. **Final camera and pointer** (03d, 02c): choose servos, calibrate installed limits and verify parking. Keep light power disconnected.
7. **Software cleanup and releases** (07a–d): correct docs, remove obsolete paths, automate checks and verify clean installation and rollback.
8. **Public internet access — deferred** (04a–c): only revisit hosting, identity and TURN if the owner resumes public access work.

## TPP-01 · Establish a reproducible baseline
- [x] **01a · Inventory.** Identified Pi 4 B rev 1.4, Debian 13 ARM64, webcam 048e:0880, USB microphone, HDMI speakers and Mini Maestro 12. Four servos occupy channels 0–3. [[TPP - Build Journal#2026-12-24 · TPP-01 Pi deployment|Evidence]]
- [ ] **01a · Remaining.** Record cooling, supply current capacity and drive hardware. Confirm stable device selection and recheck assignments after final assembly.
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
- [x] **02c · Bench pointer.** Legacy laser enable is rejected. The live pad aims servos only; startup, stop and loss of fresh aim commands park down-center. Owner verified parking. [[TPP - Build Journal#2026-12-24 · Controls and documentation check|Evidence]] [[TPP - Build Journal#2026-12-24 · Square controls and pointer park|Evidence]]
- [ ] **02c · Physical light.** Keep disconnected. Before separate approval for use, verify an independent off path, off-before-park sequencing, stale-command protection, fault handling and hardware feedback.
- [x] **02d · One pilot.** Exclusive pilot slot acquired before media and relay setup. Competing WebSocket rejected with HTTP 409 in host test. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [x] **02d · Session isolation.** Old callbacks cannot regain drive or close a replacement session in host regression tests. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [ ] **02d · Competing pilots.** Open a second tab during a call and during reconnect. Verify only one pilot controls the robot, the second cannot evict it, and a released slot can be reclaimed.

**Exit:** Fake-clock and fake-device tests demonstrate safe output even when the last stop is lost or signaling remains connected. Record actual worst-case stop time separately during authorized TPP-06 tests. Software cannot guarantee shutdown after a Pi crash.

## TPP-03 · Make sessions and hardware access reliable
`robot/internal/webrtc/peer.go`, `robot/internal/media/media.go`, `pilot/display.html`, `pilot/js/webrtc.js`

- [x] **03a · Serialize writes.** Reproduced the pilot SDP/ICE race in Chromium integration, added a write mutex, deadline and teardown on failure. Three race-enabled runs passed. [[TPP - Build Journal#2026-12-24 · Watchdog and pilot deployment|Evidence]]
- [x] **03b · Isolate state.** Added dispatcher mutex for shared command state and hardware writes. [[TPP - Build Journal#2026-12-24 · First safety changes (TPP-01/02/03)|Evidence]]
- [ ] **03b · Remaining.** Prioritize stops, isolate per-session logging, relays and teardown, and stress overlapping callbacks under race detection.
- [x] **03c · Recover calls.** Deployed bounded socket retries and startup cleanup after first refresh failed. Three refreshes restored Pi video in 4, 6 and 5 seconds. Owner also confirmed browser restart recovery. [[TPP - Build Journal#2026-12-24 · TPP-03c browser restart passed|Evidence]]
- [ ] **03c · Pilot handoff.** Alternate omen → iPhone → omen several times, closing the old tab first. Verify both video directions, audio and control ownership after each switch.
- [ ] **03c · Remaining.** Exercise failed ICE with signaling intact, network loss, late audio, device removal and repeated kiosk restarts. Check resource growth and stale controls.
- [x] **03d · Startup.** No automatic camera centering. Maestro defaults to disabled without configuration. The active bench configuration explicitly parks the pointer at startup. [[TPP - Build Journal#2026-12-24 · Controls and documentation check|Evidence]]
- [x] **03d · Calibrator.** Used the standalone calibrator to save bench roles. The robot now owns the Maestro. [[TPP - Build Journal#2026-12-24 · Owner bench check|Evidence]]
- [x] **03d · Bench check.** Owner confirmed all four servos work. Saved roles verified: camera 0/1, pointer 2/3 (pan/tilt). Limits remain defaults, not verified mechanical endpoints.
- [x] **03d · Pilot aiming deployed.** Saved calibration drives Camera and Pointer pads. [[TPP - Build Journal#2026-12-24 · Live bench aiming|Evidence]]
- [x] **03d · Confirm real movement and direction from the pilot.** Owner: working as expected on the loose bench servos.
- [x] **03d · Pilot controls.** Saved roles and full normalized travel implemented, including CENTER CAMERA and all three square pads. [[TPP - Build Journal#2026-12-24 · Controls and documentation check|Evidence]] [[TPP - Build Journal#2026-12-24 · Square controls and pointer park|Evidence]]
- [ ] **03d · Bench centering.** From different poses, tap CENTER CAMERA on iPhone. Verify the knob and both camera servos return to calibrated center without moving the pointer.
- [ ] **03d · Final assembly.** Select final servos and confirm down-center parking after mounting, including startup and loss of input with the light disconnected.
- [ ] **03d · Verify travel.** Check physical centering and independent limits; recalibrate direction and safe endpoints with final mechanics before use.

**Exit:** Repeated connects, refreshes, disconnects and device failures leave one pilot, no stale media or commands, and bounded resource use.

## TPP-04 · Support secure internet calls
Private cellular testing is next after bench verification. Public hosting, application login and TURN remain deferred.
`robot/cmd/robot/main.go`, `robot/internal/webrtc/peer.go`, `pilot/js/webrtc.js`, `pilot/js/ui.js`

- [x] **04a · Private access.** Tailscale Serve provides HTTPS/WSS for enrolled devices. Owner tested iPhone; SSH forwarding is no longer required. [[TPP - Build Journal#2026-12-24 · Tailscale Serve on the Pi|Evidence]]
- [ ] **04a · Cellular call.** Disable iPhone Wi-Fi, keep Tailscale connected and use Safari. Verify two-way audio/video, Camera and Pointer controls. Record latency, bitrate, frame rate, loss and visible quality against the LAN baseline.
- [ ] **04a · Cellular interruption.** With loose servos only, interrupt connectivity during pointer input. Verify control expiry and down-center parking. Restore connectivity, check automatic reconnect and confirm old commands do not resume.
- [ ] **04a · Public access (paused).** Choose hosting, login policy, costs and recovery plan. `tpp.devicesmith.com` and Cloudflare are proposals. Do not expose raw port 8080.
- [ ] **04b · Authenticate and authorize.** For public access, retain HTTPS/WSS and verify pilot camera/mic permission and show degraded mode visibly. Check pilot identity and WebSocket origin before allocating resources. Restrict display, health, reconnect, debug and log access to their intended audiences. Test unauthorized, expired and revoked sessions.
- [ ] **04c · Provide TURN fallback.** Configure both remote peers with STUN and short-lived TURN credentials. Keep server secrets out of browser assets, Git and logs. Test direct and forced-relay calls across separate networks, including restricted UDP. Record the selected candidate pair, reconnect results and relay usage. A signaling tunnel alone does not relay WebRTC media.

**Exit:** Authorized pilots can exchange audio, video and simulated controls on both routes. Unauthorized clients cannot view, drive or displace the pilot. Verify safe behavior during network loss before enabling real hardware.

## TPP-05 · Reduce Pi load and latency
`robot/internal/media/media.go`, `robot/config/config.go`, `robot/internal/webrtc/peer.go`, `pilot/display.html`

- [x] **05a · Compare video paths.** Webcam offers MJPEG and YUYV, not H.264. 720p advertises 30 fps MJPEG versus 10 fps YUYV. Pi `/dev/video11` advertises H.264. [[TPP - Build Journal#2026-12-24 · TPP-01 Pi deployment|Evidence]]
- [x] **05a · Hardware H.264 deployed.** FFmpeg/V4L2 delivered 29.1 fps vs 11.7 for VP8; whole-Pi busy fell from 41% to 27% in short bench samples. [[TPP - Build Journal#2026-12-24 · Hardware H.264 video|Evidence]]
- [ ] **05a · Remaining.** Validate sustained latency, keyframe recovery, timestamps and manual VP8 rollback. Webcam lacks direct H.264 output.
- [ ] **05b · Adapt quality.** Make capture mode, resolution, fps and bitrate configurable. Connect congestion feedback to encoder limits where supported. Test constrained upload, loss and recovery. Compare 480p and 720p only where supported; prioritize current frames and responsive controls over resolution.
- [x] **05c · Check two-way audio and display.** Fixed missing return sound by switching Chromium from analog to the HDMI display. Installed and verified PipeWire configuration and saved default. Owner confirmed two-way audio. [[TPP - Build Journal#2026-12-24 · Two-way bench audio confirmed|Evidence]]
- [x] **05c · Echo.** Owner reports acceptable echo on the current bench.
- [x] **05c · Mute buttons.** Independent mic and playback controls implemented. Added browser revalidation for stale iPhone assets. [[TPP - Build Journal#2026-12-24 · Mute buttons|Evidence]] [[TPP - Build Journal#2026-12-24 · Mute buttons missing on iPhone|Evidence]]
- [ ] **05c · Audio checks.** In iPhone portrait and landscape, mute and restore each direction separately. Confirm the other direction stays audible and settings survive automatic reconnect. Check HDMI persistence, sync and sustained kiosk overhead.
- [x] **05c · Robot video on iPhone.** Owner accepted rotation handling. [[TPP - Build Journal#2026-12-24 · Rotation fix accepted|Evidence]]
- [x] **05c · iPhone video on Pi.** Observed one automatic display reconnection after a freeze without dropping the pilot. [[TPP - Build Journal#2026-12-24 · Pi display recovery|Evidence]]
- [ ] **05c · Rotation retest.** Verify repeated portrait/landscape changes on the Pi screen. Recovery does not prove prevention.
- [ ] **05c · Find the freeze cause.** Correlate rotation and resolution changes with iPhone outbound frames, Pi inbound packets, decoded frames and kiosk presentation. Identify where progress stops before changing recovery. Compare stalls and recovery time before and after any fix.

**Exit:** Publish comparable TPP-01 measurements and tradeoffs. Agree on quality and thermal targets with the owner; record the selected path and rollback plan before migration.

## TPP-06 · Integrate the physical robot
`robot/internal/hardware/`, `robot/internal/control/{dispatcher,watchdog}.go`, `pilot/js/ui.js`

- [ ] **06a · Confirm drive interface.** Verify controller model, wiring, polarity, protocol and safe speed/acceleration limits. Treat ASCII `L… R…` as a placeholder until confirmed. Test differential mixing, clamping, serial errors and safe startup in simulation. Keep no-op as the development default.
- [ ] **06a · Power distribution.** Select motors and controller. Document battery, regulators, peak and stall currents, fusing, wiring and isolation of motor loads from Pi and servo power. Review before wiring.
- [ ] **06a · Adjustable drive limits.** Configure maximum speed and acceleration within verified hardware limits. Test differential steering, saturation and stop priority in simulation before any powered test.
- [ ] **06b · Verify independent shutdown.** Confirm controller watchdog, physical stop and safe output defaults on reset, process death, serial loss and power interruption. With owner approval, test on a restrained bench with wheels clear and laser disabled. Record stop times and distances before supervised floor trials.
- [ ] **06c · Control status.** Show armed/stopped state, faults and age of the last accepted control. Flag stale or unavailable readings rather than showing them as healthy.
- [ ] **06c · Media status.** Show round-trip latency, received video frame rate and Pi display frame progress. Distinguish a connected session from a frozen picture.
- [ ] **06c · Hardware status.** Show battery voltage, estimated remaining capacity, Wi-Fi signal strength and Pi temperature where measurable. Validate capacity against the selected battery and gauge; mark unsupported estimates unavailable.

**Exit:** Demonstrate direction, limits, stop and no automatic restart under faults. Keep laser power disabled unless separately authorized and independently protected.

## TPP-07 · Make releases repeatable
- [x] **07a · Automate checks.** Added host regression tests for dispatcher, Pion loopback, exclusive admission, signaling, browser input and startup recovery. 11 Node tests passed through `5820388`. [[TPP - Build Journal#2026-12-24 · Controls and documentation check|Evidence]] Chromium integration available via `TPP_BROWSER_TEST=1`. [[TPP - Build Journal#2026-12-24 · Safety checkpoint and roadmap reconciliation|Evidence]]
- [ ] **07a · Remaining.** Add motor and fault coverage, and use GitHub Actions to automate build, vet, Node tests and Go race checks on pull requests. Keep hardware checks separate.
- [ ] **07b · Remove misleading paths.** Confirm callers before removing unused signaling helpers, `PlayPilotAudio` and placeholder imports. Verify or retire `build-arm` for native codec dependencies. Ensure deployment does not launch a second robot process.
- [ ] **07c · Repair documentation.** Update `README.md`, `.github/copilot-instructions.md`, Makefile guidance and media comments for the USB webcam, actual codecs, camera and laser controls, gamepad mapping, HTTPS and safe development. Supply a sanitized example config; confirm a clean install follows the documented steps.
- [x] **07d · Run acceptance trials.** Backed up original deployment, staged disabled-output build separately and verified running service, assets, refresh and restart recovery. [[TPP - Build Journal#2026-12-24 · TPP-03c refresh retest passed|Evidence]]
- [x] **07d · Persistent install.** `make deploy` targets the active services. Reboot and page availability checked. [[TPP - Build Journal#2026-12-24 · Persistent install and reboot|Evidence]] [[TPP - Build Journal#2026-12-24 · Owner reboot test|Evidence]]
- [ ] **07d · Endurance.** Log call duration, CPU, memory growth, temperature, throttling, latency and freezes. Repeat cold boots and time readiness through the first successful two-way call, not just HTTP availability.
- [ ] **07d · Remaining.** Test repeated cold boots, prolonged calls, network failure, service restart, rollback and direct/relayed routes. Record revision, environment and results.

**Exit:** Another operator can deploy from a clean checkout, reproduce checks and recover a failed session without unintended movement.
