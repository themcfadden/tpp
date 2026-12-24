---
title: TPP - Decisions and Questions
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Decisions and Questions

## Owner-confirmed · 2026-12-24
- Use this dedicated Obsidian vault to plan, track and record TPP across agents. Keep a short entry point in the source repository. Version the vault alongside the code in the existing TPP Git repository, not as a separate repository.
- Target and camera: see [[TPP - Project Overview]].

## Initial plan (superseded where noted below) · 2026-12-24
Owner authorized starting implementation using the review recommendations. Begin with inventory and simulated safety work. Owner approved backup, development deployments and service restarts with motion and laser disabled. No live actuation, public exposure or paid hosting authorized.
- Owner confirms Mini Maestro 12 with four servos now powered by a bench supply, and USB webcam with built-in microphone. Prioritize working software on the bench; defer final hardware design. Owner confirms the four servos occupy channels 0–3, not which function is on each. Owner confirms loose SG90 servos on a 5 V supply for the bench, no pointer attached; final servos will differ. Identify channels with the calibrator, one servo at a time. Use the Pi display’s built-in speakers via HDMI, not the analog jack.
- Owner owns `devicesmith.com`. `tpp.devicesmith.com` is a candidate only; no DNS changes authorized.
- Require standard browser access without pilot-side software or VPN. Low utilization; minimize recurring costs. Cloudflare Tunnel + Access for login and signaling with direct WebRTC and managed TURN fallback is a proposal, not a provider commitment.
- Retain Go/Pion and the browser UI. Benchmark the current pipeline before choosing H.264 passthrough, hardware encoding or a different display path.
- Use expiring drive commands, exclusive pilot ownership and a fail-safe shutdown path. Validate timing on the actual robot before adopting thresholds.

## Open questions
- What motor controller and independent stop mechanism are fitted? Confirm servo wiring and supply before powered tests.
- Who may pilot the robot?
- What video latency, audio quality and stopping behavior count as acceptable?

Record decisions here with date, owner, rationale and affected [[TPP - Roadmap and Backlog]] IDs. Retain superseded decisions as history.

## 2026-12-24 · Remote access
Owner chose Tailscale. Serve (private) for now; public access paused. Adding it later needs a login and TURN first.

## 2026-12-24 · Live bench servos
Owner authorized live movement of all bench servos from the pilot page. Applies to loose bench servos only, not an assembled robot, drive motors or internet exposure.

## 2026-12-24 · Current operating decisions
- **02/03:** The live bench approval above supersedes the original motion restriction only for the four loose servos. The owner requested down-center parking and light off unless actively aiming. The bench has no emitter; the pointer servos may move on startup. Use the saved bench roles, not historical YAML assignments.
- **03:** Owner requested square travel on all three pads, a camera center control and independent pilot/robot mutes. See [[TPP - Build Journal#2026-12-24 · Controls and documentation check]].
- **04:** Private Tailscale access supersedes the immediate VPN-free requirement. No public endpoint, DNS migration or paid service approved.
- **05:** Keep Go/Pion. The deployed Pi uses hardware H.264 based on the [[TPP - Build Journal#2026-12-24 · Hardware H.264 video|bench comparison]]. Software VP8 remains a manual fallback.
