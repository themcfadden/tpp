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

## Proposed, not decided
- Retain Go/Pion and the browser UI. Benchmark the current pipeline before choosing H.264 passthrough, hardware encoding or a different display path.
- Use expiring drive commands, exclusive pilot ownership and a fail-safe shutdown path. Validate timing on the actual robot before adopting thresholds.

## Open questions
- What webcam modes are available on the Pi, and what motor controller and independent stop mechanism are fitted?
- Must pilots connect from an ordinary browser without installing VPN software? Who may pilot the robot?
- What video latency, audio quality and stopping behavior count as acceptable?

Record decisions here with date, owner, rationale and affected [[TPP - Roadmap and Backlog]] IDs. Retain superseded decisions as history.
