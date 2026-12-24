---
title: TPP - Agent Start Here
project: TPP
created: 2026-12-24
tags: [tpp]
---
# TPP - Agent Start Here

This guide is for anyone working on TPP. **At startup and after every pause, handoff, interruption or context loss, reread the current files from disk before continuing.** Check for changes even within the same conversation. If the vault is unavailable, report the blocker rather than reconstructing project state from memory.

## Reading order
1. [[TPP - Handoff and Work Queue]] — current checkpoint and claims.
2. [[TPP - Project Overview]] — goals, scope and implementation baseline.
3. [[TPP - Decisions and Questions]] — confirmed direction versus proposals.
4. [[TPP - Roadmap and Backlog]] and relevant entries in [[TPP - Build Journal]].
5. Check the relevant source, `git status -sb`, diff and latest commit in the parent directory. Treat the README and past reviews as context, not proof of current behavior.

## Working together
- Check the queue before editing. Claim a meaningful task with ID, agent, date, scope and files. Coordinate overlapping edits; a Markdown claim is not a lock. Check partial edits before resuming an interrupted claim.
- Keep plans and decisions here, implementation and tests in the source tree. Reread each note before changing it. Preserve others’ edits. Record owner decisions with dates and rationale; mark alternatives as proposals. Update affected active instructions without rewriting journal history.
- A backlog item is not authorization. Confirm scope before deploying, enabling motion or laser output, or exposing services to the internet. Use simulated hardware by default. Keep credentials, private connection details and raw sensitive logs out of notes.
- Before pausing, update the checkpoint, release or hand off the claim, and append meaningful outcomes to the journal. Include changed paths, revision, tests actually run, limitations, blockers and next action. Distinguish host tests, Pi bench results and internet trials. List changed Obsidian filenames in the owner-facing reply.
