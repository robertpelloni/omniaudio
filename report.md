# omniaudio — Fleet Transition Report (2026-12-18, PROMPT ADOPTION v2)

> Relay document for the owning side chat. Written by the Muse fleet session for
> project "omniaudio" on Robert Pelloni's machine (pink).
> Transition order executed: 1 get caught up → 2 sync merge → 3 builder loop.

## Owner directive consumed (Dec 18 2026 BUILDER PROMPT ADOPTION v2)

- caught-up.done has been reset; this cycle runs the transition catch-up.
- `prompt-cycle.txt` is now the canonical builder prompt v2 (improved edition).
- Expected SHA-256: `eadb1ac0258f0b376a914ef4eb6907750c9671f63719e8f0fcd9b472d3c14e04` (13,170 bytes).
- Actual `prompt-cycle.txt` on disk after adoption: 13,170 bytes, SHA-256 `eadb1ac0258f0b376a914ef4eb6907750c9671f63719e8f0fcd9b472d3c14e04`. **Byte-exact match to the published pin.** (Copied from the verified `coreconsole/prompt-cycle.txt`, which carries the same hash.)
- Repo `prompts.txt` (from origin) is the same MASTER DIRECTIVE content. In the Windows working tree it reads 13,270 bytes because `core.autocrlf=true` materializes CRLF (100 lines × +1 byte). Git stores it as LF (`i/lf`), so the committed blob is canonical; the working-tree size delta is line-ending noise, not content drift. Flagged so a future byte-check does not false-alarm.
- Loop cadence adopted: `/loop 29m` rounded to **30m** (`*/30 * * * *`) — 29m does not divide the hour cleanly; 30m is the nearest clean cadence (same rounding fwber used).
- Standing rules still outrank the builder prompt (T3 items escalate to Robert via main).

## 1. Caught up — VERIFIED this session

**Project identity:** OmniAudio — generic audio/DSP engine in Go. Audio graph, synthesis, sequencing, spatial audio, MIDI, voice, playback, plus `signal/` (Signal + queued EventLoop primitives). Standalone, no UI toolkit, no single consumer.

**Origin:** Split out of BQt (`robertpelloni/bqt`, `internal/audio`) on 2026-12-16 under Robert's split-by-idea direction. Source state at split: BQt main @ `5c6e0cca` (v1.2.64+). Mesh adapters import standalone OmniMesh. `signal/` extracted from BQt `internal/ui`.

**Work state (sources read: `README.md`, `MEMORY.md`, git log/status/branches, full file listing):**

| Item | State | Evidence |
|------|-------|----------|
| HEAD before this cycle | detached at `809314d` (README commit) | git status (verified) |
| Local `main` before this cycle | `809314d` | git rev-parse (verified) |
| `origin/main` before this cycle | `8b23aae` — 3 commits ahead | git fetch (verified) |
| Working tree before this cycle | clean | git status (verified) |
| `report.md` / `prompt-cycle.txt` | did not exist | file listing (verified) |
| Core code (graph, synth, seq, spatial, MIDI, voice, DSP, clock, player) | committed at split, 2026-12-16 | git log (verified) |
| `signal/` package (EventLoop + Signal) | committed at split, 2026-12-16 | git log (verified) |
| Build / vet / test (Go 1.26.1) | **PASS** this cycle: `go build ./...`, `go vet ./...`, `go test ./...` → `ok omniaudio`, `ok omniaudio/signal` | terminal (verified) |
| BUILDER-PROMPT.md + prompts.txt | landed on origin Dec 18 (3 commits) | git log (verified) |
| Other in-flight local work | none — tree was clean | git status (verified) |

**What is in flight:** nothing outstanding at cycle start. This cycle's new work is the transition itself (prompt-cycle.txt + this report).

**What changed since last run:** Dec 18 v2 prompt adoption (this transition); origin gained the canonical builder-prompt docs (`prompts.txt`, `BUILDER-PROMPT.md`) since the local detached HEAD; no code changes since the 2026-12-16 split.

## 2. Sync merge — status at report write

| Leg | Result |
|-----|--------|
| Catch-up | DONE — README, MEMORY.md, git history, full tree listing, origin state all read and verified this session. |
| Pull/merge waiting | DONE — `git checkout main` (was detached at `809314d`) then `git merge --ff-only origin/main` → fast-forward `809314d..8b23aae`. Now `main...origin/main` in sync. No conflicts. |
| Commit ready work | DONE — `prompt-cycle.txt` (canonical builder prompt v2, byte-exact) + `report.md` (this file). Nothing else uncommitted existed; nothing stranded; nothing overwritten. |
| Push | After automated checks pass (build/vet/test already green this cycle). |
| Conflicts | **NONE.** Fast-forward merge; no divergent local commits; no dirty files to resolve. |

## 3. Builder loop — adopted

- `prompt-cycle.txt` written in-repo as the canonical builder prompt v2 (MASTER DIRECTIVE: AUTONOMOUS PORTFOLIO EXECUTION, PARITY-FIRST UI, & DUAL-AGENT QA).
- The directive's `/loop 29m` is rounded to a **30-minute** cron (`*/30 * * * *`), job `c670803c` — 29m does not divide the hour cleanly; 30m is the nearest clean cadence. The job's prompt points at `prompt-cycle.txt` (pinned by SHA-256) so the file stays the single source of truth.
- Per the owner directive ("continue your loop on it from the next cycle"), this cycle is the transition only; builder-loop cycles start at the next cron tick.
- Scope gate per the prompt: this is an established project (code + tests since Dec 16 split), so normal build cycles apply.
- Parity-first Always-Show (Robert Dec 18) noted for future UI work; OmniAudio is currently a headless engine library, so UI parity rules apply only when a surface appears.
- Gap extraction (Tier 3 baseline) for next cycles: docs parity (`ROADMAP.md`/`TODO.md`/`CHANGELOG.md`/`VERSION.md` absent — prompt's documentation governance wants them), then honest incremental engine work on top of the split baseline.

## 4. Escalations to Robert (T3 / owner)

None blocking this cycle. Non-blocking notes:

1. **Line-ending pin:** if a byte-exact check of `prompts.txt` is ever run on Windows, it will read 13,270 (CRLF) vs 13,170 (LF). The committed blob is LF/canonical. `prompt-cycle.txt` is kept LF so the SHA pin holds in the working tree.
2. **Detached-HEAD start state** was on the session's workspace; now resolved to `main` synced with `origin/main`. If other lanes assume detached HEAD `809314d`, they should move to `main` @ `8b23aae`+.

## 5. Cycle hygiene note

- `prompt-cycle.txt` is the loop's governing prompt (per the owner directive). `prompts.txt` + `BUILDER-PROMPT.md` from origin are the published provenance copy. Both present deliberately; no duplication of build artifacts.
- No QA probe scripts, no tooling-state noise, no other-lane dirty files in this repo at transition time.
