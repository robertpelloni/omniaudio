# omniaudio — Fleet Transition Report

> Relay document for the owning side chat. Written by the Muse fleet session for
> project "omniaudio" on Robert Pelloni's machine (pink).

---

## 2026-12-19 — Builder-loop cycle (v3) — race found & fixed, CI + governance docs

**Status: verified deltas, pushed.** No pending directives. Tree clean at
cycle start (`206dbea` = `origin/main`).

### What changed (verified)

| Delta | Evidence |
|-------|----------|
| **P0 data race fixed** in `midi_handler_test.go` | `go test -race` flagged it: `emittedDevice` written after `wg.Done()` (`midi_handler_test.go:36` vs read at `:54`). Capture moved inside `once.Do` before `Done`. |
| **Singleton state leak fixed** in 3 integration tests | `go test -count=3` pre-existing failure (confirmed on stashed original tree: `TestAudioPlayerEventLoopIntegration`, `TestMasterClockEventLoopIntegration` timeout). Root cause: `SetSource`/`SetBpm`/`SetCurrentDevice` only emit on change (correct), but tests never reset singleton state, so run 2+ waited forever. Reset `source`/`BPM`/`currentDevice` at test start. |
| **CI landed** | `.github/workflows/ci.yml` — build, vet, `go test -race -count=2 ./...` on push/PR. |
| **Governance docs landed** | `VISION.md`, `DEPLOY.md`, `IDEAS.md` written. `DEPLOY.md` states honestly this is a library, not a service. |
| **Gap-extraction first pass** | Recorded in `TODO.md`. Findings above are the verified part; `audio_graph`/`sequencer`/`spatial_audio`/`voice_engine`/`dsp_*`/mesh surfaces not yet walked *(as of this cycle — all surfaces were later walked in §7–§10)*. Per-host EventLoop injection parked in `IDEAS.md`. |

### What was proven

- `go build ./...` + `go vet ./...` — clean (verified).
- `go test -race -count=3 ./...` — **green** after the fixes (verified):
  `ok omniaudio 3.923s`, `ok omniaudio/signal 1.124s`.
- Prompt pins unchanged and still exact: `prompt-cycle.txt` / `prompts.txt`
  SHA-256 `33c2adec…f2340` (verified this cycle).
- Pre-existing nature of the `-count=3` failure confirmed by stashing the
  race fix and re-running on the original tree (verified — same 2 timeouts).

### What is blocked / on whom

- **Consensus gate unused** — still no Muse.ai side chat for omniaudio
  (Edge CDP `:9222` shows `https://muse.ai/` main app only). Not blocking
  this cycle: no architectural calls needed, only test/docs/CI work.
- **First external consumer** (Tier 1) needs a host decision from Robert —
  BQt re-import or another consumer is a call, not an autonomous step.
- Remaining behavioral audit of the other surfaces is open work for the next
  cycle (Tier 1 continues).

### Commits pushed

- `tests: fix data race in midi_handler_test.go (emittedDevice written after wg.Done)`
- `tests: reset singleton state so go test -count=N is stable`
- `ci: GitHub Actions build/vet/race gate`
- `docs: VISION/DEPLOY/IDEAS + gap-extraction findings in TODO/CHANGELOG`

---

## 2026-12-19 — PROMPT ADOPTION v3 (Dec 18 2026, Robert's FINAL ruling 22:41)

**Status: CAUGHT UP / MERGED / NO CONFLICTS**

Owner directive (queued by the owning side chat): caught-up.done reset; next
cycle runs the transition catch-up (1 get caught up, 2 sync merge, 3 builder
loop). prompt-cycle.txt is now the canonical builder prompt **v3** — *One UI by
Default*: one interface, nothing hidden under Advanced; Simple/Advanced splits
only case-by-case as ruled. SHA-256
`33c2adec2c05d3bdb87b05061deee4af519aa06ceed6b3f7d92422ca3f9f2340`.
Consumed/acked in `directives-acked.log` at `2026-12-19 02:56:54`.

### 1. GET CAUGHT UP — VERIFIED this session

Sources read: `report.md` (v2 record below), `README.md`, project memory,
session notes/checkpoint, fleet record (`bobbi-system\fleet\omniaudio\`),
git log/status/branches, full tree listing.

**Project:** OmniAudio — generic audio/DSP engine in Go. Graph, synthesis,
sequencing, spatial audio, MIDI, voice, playback, DSP math/filters, master
clock, player, `signal/` (Signal + EventLoop). Split from BQt `internal/audio`
on 2026-12-16 @ `5c6e0cca`. Standalone, no UI toolkit, no single consumer.

| Item | State | Evidence |
|------|-------|----------|
| HEAD at cycle start | `793012b` on `main`, clean tree | git status (verified) |
| `origin/main` at cycle start | `b9fb973` — 1 commit ahead | git fetch (verified) |
| Working tree at cycle start | clean — nothing uncommitted, no stashes | git status (verified) |
| Governing prompt on disk | v2 `eadb1ac0…` 13,170 bytes (stale vs directive) | Get-FileHash (verified) |
| Fleet `prompt-cycle.txt` | **already v3** `33c2adec…` 13,446 bytes | Get-FileHash (verified) |
| `caught-up.done` | **absent** (reset for this transition) | dir listing (verified) |
| `directives-pending.txt` | empty | read (verified) |
| Core code + tests (split 2026-12-16) | committed, no code drift since | git log (verified) |
| v2 transition (prompt install, cron `c670803c`, LF pin) | done last cycle | `report.md` below (verified) |

**Done (carried forward):** split import of engine + `signal/`; README;
v1 → v2 prompt lineage; `.gitattributes` LF pin on prompt files; builder-loop
cron `c670803c` (`*/30 * * * *`).

**In flight:** nothing. Tree was clean; no feature branches; no stashes.

**Changed since last run:**
- **Governing prompt replaced with v3** (One UI by Default — Robert's Dec 18
  FINAL ruling 22:41). Supersedes v2 (`eadb1ac0…3c14e04`, 13,170 bytes) and
  the Dec 18 first edition (10,181 bytes, `7ead75ea…`).
- Incoming origin commit fast-forwarded: `b9fb973` appends the canonical
  builder prompt v3 section to `BUILDER-PROMPT.md` (+105 lines).
- Fleet `prompt-cycle.txt` was already at the v3 digest (pre-staged by the
  owning side).

### 2. SYNC MERGE

- Tree clean before sync; nothing stranded, nothing overwritten. No stashes.
- `git fetch origin`: `origin/main` ahead by **1 commit** (`b9fb973`).
- `git merge --ff-only origin/main` → **fast-forward** `793012b..b9fb973`.
  Additive only (`BUILDER-PROMPT.md` +105 lines, v3 section).
  **No conflicts.**
- Post-merge `prompt-cycle.txt` + `prompts.txt` were still at the v2 digest
  (`eadb1ac0…`, 13,170 bytes). Copied the raw bytes of fleet `prompt-cycle.txt`
  (v3) into both → SHA-256 **`33c2adec…f2340`**, 13,446 bytes, **verified**
  (byte-exact match to the published pin). LF-only digest (`.gitattributes`
  pin from the v2 cycle still in force).
- `BUILDER-PROMPT.md` provenance header updated to name **v3** as the current
  canonical (was stale at v2). Slot text remains the superseded v2; v3 text
  is the appended section from origin, consistent with `prompts.txt`.
- Post-merge HEAD = `main` = `origin/main` = `b9fb973` before the local
  transition commit.

**Conflicts: none.**

### 3. BUILDER LOOP (on prompt-cycle.txt v3)

Builder-prompt v3 is now governing (One UI by Default). Loop continues on
`prompt-cycle.txt` / in-repo `prompts.txt` from this cycle.

- **One UI by Default (v3 delta):** one interface, nothing hidden under
  Advanced. Simple/Advanced splits only case-by-case as ruled per surface by
  Robert. OmniAudio is currently a **headless engine library** — no UI surface
  exists, so the One-UI / parity / dashboard / CDP route-crawl / white-label
  sections remain **N/A** until a surface appears. Rule noted for when one does.
- Scope gate: established project (code + tests since Dec 16 split) → normal
  build cycles apply.
- Loop cadence unchanged: cron `c670803c` (`*/30 * * * *`), rounded from the
  directive's `/loop 29m`.
- Gap extraction (Tier 3 baseline) — **landed this cycle**: `VERSION.md`
  (0.1.0-alpha), `CHANGELOG.md`, `TODO.md`, `ROADMAP.md`. First behavioral
  audit found zero `TODO|FIXME|XXX|HACK|panic|not-implemented` markers in the
  Go sources; remaining honest gaps recorded in `TODO.md` (CI, first external
  consumer, `VISION.md`/`DEPLOY.md`/`IDEAS.md`, API freeze, race soak).

### 3b. Builder-loop first pass on v3 (same cycle, after the transition record)

Verified this pass (claims discipline):

- **Edge CDP `:9222` — verified up.** Tab list shows `https://muse.ai/` (main
  app, **not** an omniaudio thread) plus unrelated tabs. **Consensus gate
  unused** — no omniaudio Muse.ai thread. Do not post into the main chat.
- **Build/vet/test — verified green.** `go build ./...`, `go vet ./...`,
  `go test ./... -count=1` → `ok github.com/robertpelloni/omniaudio` (0.48s),
  `ok github.com/robertpelloni/omniaudio/signal` (0.09s). Go 1.27.5.
- **Prompt pins — verified.** `prompt-cycle.txt` + `prompts.txt` both
  13,446 bytes, SHA-256 `33c2adec…f2340` after all writes.
- **`caught-up.done`** written to `bobbi-system\fleet\omniaudio\` (6 bytes,
  `done`+CRLF) matching the sibling-lane format.
- **`directives-pending.txt`** empty; v3 directive already acked in
  `directives-acked.log` at `2026-12-19 02:56:54`.

Commits this cycle (pushed to `origin/main`):
- `c6686c7` transition: PROMPT ADOPTION v3 (prompt files + BUILDER-PROMPT
  header + this report).
- `e05bbc1` docs: 0.1.0-alpha governance docs (VERSION/CHANGELOG/TODO/ROADMAP).

### 4. Escalations to Robert (T3 / owner)

None blocking. Non-blocking notes carried from v2 (still true):
1. **Line-ending pin:** Windows working-tree CRLF copies of prompt text will
   not match the LF digest. Committed blobs and `.gitattributes`-pinned
   `prompt-cycle.txt` / `prompts.txt` are canonical LF.
2. No Muse.ai project thread identified for omniaudio consensus debates yet
   (same gap as omniinput); consensus gate stays unused until one is named.

---

*Transition record complete: caught up / merged / no conflicts.*
*Builder loop running on prompt-cycle.txt v3 (SHA-256 33c2adec…f2340).*

---

## 2026-12-18 — PROMPT ADOPTION v2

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

## 6. Builder-loop cycle (v3) - gap-extraction pass 1 (2026-12-19)

**Verified deltas (checked live this pass):**

1. **`AudioGraph.Connect` was dead at process time (P1, FIXED).**
   `ProcessBlock` iterated the node map in nondeterministic order and never
   read `links`. `Connect` recorded edges that nothing consumed. Fixed:
   `ProcessBlock` now runs nodes in a deterministic topological order
   derived from `Connect` edges (Kahn's algorithm, name-tied, cycle
   fallback so no node is silently dropped). Verified green under
   `go build` / `go vet` / `go test -race ./... -count=3` (ok omniaudio
   2.830s, ok omniaudio/signal 1.167s).

2. **I/O-boundary false claims (P2, FIXED).** Log lines and comments in
   `audio_player.go`, `midi_handler.go`, `voice_engine.go`, `mesh_bridge.go`,
   `midi_mesh.go` claimed native hardware I/O ("Streaming audio natively",
   "Connected hardware MIDI device", "native hardware PCM capture",
   "Reassemble remote PCM shards natively", "routes a peer's note into the
   local Go synthesizer") that the code does not perform. Each rewritten to
   state what the code actually does: state machine, virtual device, buffer
   only, no-op with a TODO pointer. Read back after write.

3. **Gap recorded (not fixed - long-horizon):** per-link buffer routing.
   `Connect` now defines processing *order*, but every node still sees the
   same shared buffer in sequence. True per-edge buffers / fan-in mixing is
   an architectural gap, recorded in `TODO.md` Tier 1 and noted above.

**Surfaces walked this pass:** `audio_graph`, `voice_engine`,
`midi_handler`, `audio_player`, `mesh_bridge`, `midi_mesh`.
**Still unwalked:** `sequencer`, `spatial_audio`, `dsp_*`, `cluster.go`.

**Tier allocation this cycle:** Tier 1 gap audit (behavioral walk + two
defect fixes), Tier 2 docs sync (CHANGELOG/TODO/report updated), Tier 3
no new spike (baseline already landed earlier).

## 7. Builder-loop cycle (v3) - gap-extraction pass 2 (2026-12-19)

Continuation of the Tier 1 behavioral gap audit on the surfaces left
unwalked after pass 1. Tree was clean at `6606792` (in sync with origin)
before this pass.

**Defects found and fixed (verified):**

1. **`BiquadFilter` was not a biquad (P1, FIXED).** `ProcessBlock` fed
   *inputs* back instead of outputs and had no `b0` term - an FIR
   masquerading as a biquad. `SetType` / `SetCutoff` / `SetResonance` never
   recomputed coefficients (silent DSP no-ops: changing cutoff or type left
   the filter mathematically unchanged). `SetLowPass` used a non-RBJ `b1`
   (`(1-cos)/2` instead of `1-cos`). `NewBiquadFilter` shipped `a0=0`, so the
   first `Process` before any setter divided by zero. Now an RBJ-cookbook
   biquad in Direct Form I (normalized coefficients, x/y delay state),
   seeded in the constructor, recomputed from every setter. Regression
   tests added in `dsp_filters_test.go`: type/cutoff/resonance
   recomputation, DC blocking, 10 kHz attenuation through a 200 Hz lowpass,
   and state continuity across split `ProcessBlock` calls. The old suite
   only asserted `buffer[0] != 1.0` after one Process, which held even with
   the broken FIR math.

2. **False claims (P2, FIXED).** `spatial_audio.go` logged "Playing
   Click/Notification" while only computing pan and emitting a signal;
   `cluster.go` logged "DSP Task offloaded to Mesh Cluster" while
   `MeshNode.Broadcast` silently drops the payload at zero peers. Logs now
   state signal-only intent and report the actual peer count.

**Gaps recorded (not fixed - architectural):**

- Sequencer never ticks: `TickBeat()` has no caller, `MasterClock.TickChan`
  is write-only. Auto-wiring is blocked on `Signal.Connect` having no
  `Disconnect` (permanent coupling to the process-wide clock).
- Duplicate filter implementations: `dsp_math.FilterNode` (TPT) vs
  `dsp_filters.BiquadFilter` (RBJ). Only the latter is mapped by the JUCE
  bridge; `FilterNode` has no caller outside its own test.

**Surfaces walked this pass:** `sequencer`, `spatial_audio`, `dsp_math`,
`dsp_filters`, `master_clock`, `cluster.go`.
**Still unwalked:** `synthesizer` voice allocation.

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 1.930s / ok omniaudio/signal
1.079s.

**Tier allocation this cycle:** Tier 1 gap audit (one P1 DSP defect fix +
claims fixes + regression tests), Tier 2 docs sync (CHANGELOG/TODO/report),
Tier 3 no new spike.

## 8. Builder-loop cycle (v3) - gap-extraction pass 3 (2026-12-19)

Final Tier 1 behavioral walk: `synthesizer` voice allocation (the last
unwalked surface). Tree was clean at `f7f9c03` (in sync with origin)
before this pass.

**Defects found and fixed (verified):**

1. **`Synthesizer` voice map was keyed on note alone (P1, FIXED).** The
   `channel` argument to `NoteOn`/`NoteOff` was accepted and ignored:
   `activeNotes` was `map[int]*Voice` keyed by note. The same note on two
   channels collapsed into one voice, and either channel's `NoteOff`
   killed it. Voices are now keyed on `(channel, note)` via a `voiceKey`
   struct key. Regression test `TestSynthesizer_NotesAreIsolatedPerChannel`
   pins cross-channel isolation.

2. **`Synthesizer.Process` was nondeterministic (P1, FIXED).** Voices were
   summed in Go map-range order, which Go randomizes per iteration, and
   float32 addition is order-dependent - the same chord rendered
   differently run to run. `Process` now snapshots the voices in
   deterministic `(channel, note)` order before the sample loop.
   Regression test `TestSynthesizer_ProcessIsDeterministic` renders the same
   chord twice and requires bit-identical output.

3. **Stale naming (P3, FIXED).** Comments in `synthesizer.go` and
   `omni_gain.go` referred to the "unified BQt Event Loop for UI thread
   synchronization"; the loop is OmniAudio's own `signal` package and there
   is no UI thread. Reworded to state what the Post actually does.

**Gaps recorded (not fixed - feature/architecture):**

- No voice stealing: `NoteOn` drops notes at the polyphony limit (the log
  says so honestly). Oldest/lowest-velocity stealing is real missing work.
- MIDI velocity-0 NoteOn is not treated as NoteOff (standard MIDI
  convention). Current code starts a zero-velocity voice.

**Surfaces walked this pass:** `synthesizer` (the last one).
**Coverage note:** all 13 engine surfaces are now behaviorally walked
(`audio_graph`, `voice_engine`, `midi_handler`, `audio_player`,
`mesh_bridge`, `midi_mesh`, `sequencer`, `spatial_audio`, `dsp_math`,
`dsp_filters`, `cluster.go`, `master_clock`, `synthesizer`).

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.587s / ok omniaudio/signal
1.147s.

**Tier allocation this cycle:** Tier 1 gap audit (final surface, two P1
defect fixes + regression tests), Tier 2 docs sync (CHANGELOG/TODO/report),
Tier 3 no new spike.

## 9. Builder-loop cycle (v3) - gap-extraction pass 4: voice stealing (2026-12-19)

Feature work off the recorded gap list (the audit itself closed in pass 3).
Tree was clean at `3ce51e7` (in sync with origin) before this pass.

**Implemented (verified):**

1. **`Synthesizer` voice stealing (P1, FIXED).** `NoteOn` silently dropped
   notes at the polyphony limit ("no voice stealing implemented yet"). It
   now steals the oldest voice - lowest birth seq, assigned under the mutex
   so the victim is deterministic - and logs which voice was evicted. The
   voice count stays exactly at the limit; the newest note is never
   discarded. Regression tests: `TestSynthesizer_VoiceStealingEvictsOldest`,
   `TestSynthesizer_RetriggerDoesNotSteal` (retriggering an existing
   channel+note must not steal a voice).

2. **MIDI velocity-0 NoteOn is a NoteOff (P2, FIXED).** Standard MIDI
   convention; previously the code started a zero-velocity voice that
   occupied a polyphony slot while sounding silent. Test:
   `TestSynthesizer_VelocityZeroIsNoteOff`.

3. **Polyphony 0 accepts no voices (P2, FIXED).** With stealing landed, the
   steal-from-empty-map path would have inserted a voice at polyphony 0.
   Guarded. Test: `TestSynthesizer_ZeroPolyphonyAcceptsNothing`.

**Note on an existing test:** `TestSynthesizerNoteOnOff` previously asserted
the drop-at-limit behavior ("G should be ignored due to polyphony"). That
assertion was the gap, not a contract - rewritten to assert stealing, since
silently discarding a note-on is exactly what the gap extraction exists to
remove.

**Gaps still open (architectural, in `TODO.md` / `ROADMAP.md` M4):**
per-link buffer routing / fan-in mixing; transport-driven sequencing
(needs a disconnectable `Signal` or a transport owner); filter topology
dedup (`FilterNode` TPT vs `BiquadFilter` RBJ).

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.132s / ok omniaudio/signal
1.117s.

**Tier allocation this cycle:** Tier 1 feature work (voice stealing + MIDI
conformance, four regression tests), Tier 2 docs sync (CHANGELOG/TODO/
ROADMAP/report), Tier 3 no new spike.

## 10. Builder-loop cycle (v3) - gap-extraction pass 5: filter dedup (2026-12-19)

Cleanup off the recorded gap list. Tree was clean at `111a43e` (in sync
with origin) before this pass.

**Resolved (verified):**

1. **Duplicate filter implementations (P2, FIXED by deletion).**
   `dsp_math.FilterNode` (TPT state-variable, `Name()` returned
   "OmniFilter-Go") had no caller anywhere outside `dsp_math_test.go`
   (grep-verified over `*.go`). `dsp_filters.BiquadFilter` (RBJ biquad,
   "OmniFilter") is the one the JUCE bridge maps and the one with real
   regression tests after pass 2. The TPT node's name read like a variant
   of the same filter, and it carried no mutex, so it was racy if anyone
   ever added it to a graph. Deleted `dsp_math.go` and `dsp_math_test.go`.

   Note on the decision: the two are genuinely different topologies, so
   this is not "merging duplicates" in the sense of collapsing equivalent
   code - it is removing an unused abstraction whose presence was actively
   confusing (two nodes named like one filter). The TPT SVF has real DSP
   value (topology-preserving transform, cheap coefficient update, safe
   under aggressive cutoff modulation), so it is parked in `IDEAS.md` with
   the conditions to bring it back properly: name it `OmniTPTFilter`, give
   it real attenuation tests rather than a "buffer changed" assertion, and
   add a mutex.

**Gaps still open (architectural, in `TODO.md` / `ROADMAP.md` M4):**
per-link buffer routing / fan-in mixing; transport-driven sequencing
(needs a disconnectable `Signal` or a transport owner).

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.680s / ok omniaudio/signal
1.299s.

**Tier allocation this cycle:** Tier 1 gap closure (dead abstraction
removed, IDEAS.md carries the salvageable half), Tier 2 docs sync
(CHANGELOG/TODO/ROADMAP/IDEAS/report), Tier 3 no new spike.

## 11. Builder-loop cycle (v3) - gap-extraction pass 6: spatial dead code (2026-12-19)

**What changed (verified):** `spatial_audio.go` and `spatial_audio_test.go`
dead `y` parameter and `screenHeight` field removed.

- `CalculatePan(x, y float64)` accepted `y` but never read it � stereo pan
  is purely horizontal (x maps 0..screenWidth to -1..+1). Signature is now
  `CalculatePan(x float64) float32`.
- `screenHeight` was stored by `SetScreenDimensions(width, height)` but
  never read anywhere in the engine. Removed; the setter is now
  `SetScreenWidth(width float64)`.
- `PlaySpatialClick` / `PlaySpatialNotification` dropped `y` from their
  signatures � it was only forwarded to `CalculatePan`, which ignored it,
  and it was never emitted on the signal payloads.
- Tests updated to the new signatures. No behavior change: pan values are
  identical at every x.

**Claims discipline:** this is a dead-code removal, not a DSP change. Pan
output is bit-identical. The `y` coordinate is no longer accepted, so a
caller that has a 2D screen event must not pass it � the API now says
plainly what the engine uses.

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.783s / ok omniaudio/signal
1.264s.

**Gaps still open (architectural, in `TODO.md` / `ROADMAP.md` M4):**
per-link buffer routing / fan-in mixing; transport-driven sequencing
(needs a disconnectable `Signal` or a transport owner). Both need the
Muse.ai consensus gate before implementation. The Muse.ai tab on Edge CDP
is "(6) Chat - Bobbi" with no omniaudio thread marker � consensus gate
cannot be verified against the correct thread and is therefore not run.

**Tier allocation this cycle:** Tier 1 gap closure (dead parameter +
dead field removed), Tier 2 docs sync (CHANGELOG/TODO/report), Tier 3 no
new spike.

## 12. Builder-loop cycle (v3) - gap-extraction pass 7: EventLoop restart race (2026-12-20)

**What changed (verified):** `signal/event_loop.go` restart semantics walked
behaviorally and one real race fixed.

- **Walk result:** the EventLoop is sound in its main paths (singleton via
  `sync.Once`, queue drain under mutex with tasks run outside the lock,
  `Stop()` idempotent, `Run()` prevents double-start, wakeup is non-blocking).
  The earlier "restart bug" hypothesis (disproven in cycle 1) is confirmed
  gone. But the walk found a narrower hazard the hypothesis missed.
- **Race fixed:** `Stop()` was non-blocking. A `Stop()` + `Run()` restart
  (the exact pattern `sequencer_test.go` uses) could leave the old loop
  goroutine mid-batch while the new `Run()` started draining the same queue
  � two goroutines executing tasks concurrently, breaking the
  serialized-execution contract. `Stop()` now waits for `Run()` to fully
  exit via a `done` channel before returning.
- **Test fragility fixed:** `TestSignalEmission` relied on a previous test
  leaving the global loop running. It now starts its own.
- **New test:** `TestEventLoopStopWaitsForRunExit` pins that `Stop()` blocks
  until in-flight work completes and that a restart actually runs.

**Claims discipline:** the race window was narrow (benign in the common
case: each task still ran exactly once) but the serialization contract is
real and `sequencer_test.go` exercises the restart path. The fix is a
behavior change to `Stop()` (now blocking); callers must not call `Stop()`
from a posted task (documented on the method).

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.122s / ok omniaudio/signal
1.223s.

**Gaps still open (architectural, in `TODO.md` / `ROADMAP.md` M4):**
per-link buffer routing / fan-in mixing; transport-driven sequencing
(needs a disconnectable `Signal` or a transport owner). Both need the
Muse.ai consensus gate. Edge CDP Muse.ai tab is "(6) Chat - Bobbi" with no
omniaudio thread marker � gate not run (thread context unverifiable per
directive section 2).

**Tier allocation this cycle:** Tier 1 gap closure (behavioral walk + race
fix + test fragility fix), Tier 2 docs sync (CHANGELOG/TODO/report),
Tier 3 no new spike.

## 13. Builder-loop cycle (v3) - gap-extraction pass 8: API surface cleanup (2026-12-20)

**What changed (verified):** exported names in the root package and
`signal/` reviewed for accidental surface area. Two fixes landed.

- **`Voice` unexported to `voice`** (`synthesizer.go`). Exported type with
  zero external call sites -- only `Synthesizer` used it internally
  (`activeNotes` map value, `NoteOn`/`Process`). No exported method returns
  it. Now `voice` (unexported) with a comment stating why.
- **`DSPTask` deleted** (`cluster.go`). Exported struct with zero call
  sites anywhere in the codebase. `DistributeDSPTask` takes `(nodeID string,
  buffer []float32)`, not a `DSPTask`. Dead exported code.
- **`signal/` surface is clean** (verified via `go doc -all`): `EventLoop`,
  `Signal`, `NewSignal`, `GetEventLoop` -- all intentional.
- **`JUCEAudioGraphAdapter` / `JUCEProxyNode` naming** is a deliberate
  alias-story pivot already parked in `IDEAS.md`; not accidental surface
  area. Not renamed this pass.
- **`FilterType` / `LowPass` / `HighPass` / `BandPass`** are legitimately
  exported (consumers need them for `BiquadFilter.SetType`).

**Claims discipline:** the review used `go doc -all` as the authoritative
exported-surface listing, then grep-verified each suspicious name for
call sites. `Voice` and `DSPTask` had zero external callers (verified).
No behavior change -- purely visibility/dead-code cleanup.

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.190s / ok omniaudio/signal
1.229s.

**Gaps still open (architectural, in `TODO.md` / `ROADMAP.md` M4):**
per-link buffer routing / fan-in mixing; transport-driven sequencing
(needs a disconnectable `Signal` or a transport owner). Both need the
Muse.ai consensus gate. Edge CDP had no Muse.ai tab at cycle start --
gate not run (thread context unverifiable per directive section 2).

**Tier allocation this cycle:** Tier 3 baseline (API freeze review --
cleanup work so far-off initiative stays warm), Tier 2 docs sync
(CHANGELOG/TODO/report), Tier 1 no new gap (remaining gaps are
architecture-gated).

## 14. Builder-loop cycle (v3) - gap-extraction pass 9: Signal.Disconnect (2026-12-20)

**What changed (verified):** `signal.Signal` gains a detach path. This is the
"disconnectable signal" prerequisite that the sequencer-wiring gap has
needed since pass 2.

- **`Connect` returns a listener ID** (uint64). Existing call sites that
  ignore the return value are unaffected (Go discards unused returns).
- **`Disconnect(id) bool`** removes that listener for future emits. Returns
  false for unknown/already-removed IDs (no-op). Listeners already posted
  to the EventLoop still run � disconnect is future-facing.
- **Internal design:** listeners are now `[]listenerEntry{id, fn}` instead
  of `[]func`, preserving deterministic emit order (no map iteration).
- **New test:** `TestSignalDisconnect` pins that a disconnected listener
  does not fire, a double-Disconnect is a no-op, and removing all listeners
  silences the signal.

**Claims discipline:** this is an additive API (new method + a return value
on an existing one), not the sequencer-wiring decision itself. The TODO/ROADMAP
claims that "Signal.Connect has no Disconnect" are updated in the same
commit. The remaining design choice (transport owner vs. auto-wire-with-
teardown) is still open and still architecture-gated.

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.838s / ok omniaudio/signal
3.725s.

**Gaps still open (architectural):** per-link buffer routing; transport-
driven sequencing (now has the detach primitive it needs � remaining
choice is transport owner vs. auto-wire). Both need the Muse.ai consensus
gate. No omniaudio thread on Edge CDP at cycle start.

**Tier allocation this cycle:** Tier 3 baseline (architectural hook that
unblocks a Tier 1 gap), Tier 2 docs sync (CHANGELOG/TODO/ROADMAP/report).

## 15. Builder-loop cycle (v3) - gap-extraction pass 10: gofmt + line endings (2026-12-20)

**What changed (verified):** `gofmt -l` flagged 31 of 34 Go files. Root
cause was `core.autocrlf=true` checking out CRLF line endings, which gofmt
rejects. Two fixes landed.

- **`.gitattributes` gains `*.go text eol=lf`** � Go tooling (gofmt, gopls)
  expects LF. Without this, every Windows checkout produced CRLF and
  `gofmt -l` was noise rather than signal.
- **`gofmt -w` applied across the tree.** 12 files had real formatting
  fixes (import ordering, struct field alignment, single-line `if`
  expansion); 19 were pure line-ending normalization. `gofmt -l` is now
  clean (verified zero output).

**Claims discipline:** the diff looks large at first glance but `git diff
--stat` confirms 32 insertions / 29 deletions across 12 files � the real
formatting delta is small. The line-ending change is invisible in content
diffs because the git index already stored LF (autocrlf converted at add
time); only the working tree was CRLF.

**Gate (verified):** `go build ./...` + `go vet ./...` clean;
`go test -race ./... -count=2` -> ok omniaudio 2.378s / ok omniaudio/signal
3.676s. `gofmt -l .` returns empty (verified).

**Gaps still open (architectural):** per-link buffer routing; transport-
driven sequencing (has Signal.Disconnect; remaining choice is transport
owner vs. auto-wire). Both need the Muse.ai consensus gate. No omniaudio
thread on Edge CDP at cycle start.

**Tier allocation this cycle:** Tier 3 baseline (compatibility check +
tooling hygiene so gofmt is a real signal), Tier 2 docs sync
(CHANGELOG/report).

## 16. Builder-loop cycle (v3) - gap-extraction pass 11: test-coverage gaps (2026-12-20)

**Delta (verified).** Coverage profile (`go test -coverprofile`) found five
public methods at 0% plus one uncovered branch. Tests added for each:
`Sequencer.TickBeat` (the only public sequencing method - a real gap),
`MasterClock.Reset`, `MeshAudioNode.Name` / `Process`, `SyncVoiceToGraph`,
`JUCEProxyNode.Process`, and `CalculatePan` with a zero/negative
`screenWidth`. Root-package coverage 90.0% -> 92.1%; `signal/` unchanged
at 96.8%. Gate green (`go test -race ./... -count=2`). Committed
`c731477`.

**Status.** Remaining architectural gaps (per-link buffer routing,
transport-driven sequencing) still gated on Muse.ai consensus or Robert's
waiver. No Muse.ai tab present.

## 17. Builder-loop cycle (v3) - gap-extraction pass 12: AudioGraph branch coverage (2026-12-20)

**Delta (verified).** Mid-range coverage sweep (50-90% band) found untested
error/edge branches that 0% hunting missed: `AudioGraph.Connect` at 63.6%
had two untested error returns (missing src/dest node name), and
`processOrder` at 75.0% had untested cycle-fallback, orphan, and stale-link
skip branches. `newTestGraph()` helper constructs a fresh `AudioGraph`
instance (maps + signal pointers, same shape as `GetAudioGraph`) avoiding the
singleton-reset hazard. Tests: `TestAudioGraphConnectErrors`,
`TestAudioGraphProcessOrderCycle`,
`TestAudioGraphProcessOrderOrphansAndStaleLinks`. `Connect` 63.6% -> 100%,
`processOrder` 75.0% -> 97.7%; root-package coverage 92.1% -> 95.1%
(`signal/` unchanged at 96.8%). Gate green (`go test -race ./... -count=2`).
Committed `1a0f4bc`.

**Status.** Remaining architectural gaps (per-link buffer routing,
transport-driven sequencing) still gated on Muse.ai consensus or Robert's
waiver. No Muse.ai tab present.
