# Engine checkpoints: plan

Save the full engine state at a few points in long games, so a game can be resumed mid-replay instead of simulated from frame 0. This serves two things:

1. **Fast re-runs.** When an EngineVersion bump lazily redoes the game the user opens, the chunks run in parallel.
2. **Random access for rendering.** A future on-screen viewer can seek to any frame in about one chunk of simulation, and the whole game becomes scrubbable after about one chunk of wall time.

Name: "checkpoints", to avoid a clash with the existing `engine_snapshots.bin` (per-second unit views).

## What the spikes proved

Tested on a 100-minute 8-player game and a 20-minute 8-player game, on an x86 machine.

| Fact | Number |
|---|---|
| Restore is exact | Full state is byte-identical at every chunk boundary (only struct padding differs) |
| GameState after play == GameState at load | Leave it out; rebuild it by opening the replay |
| Size per checkpoint, without GameState and without the command buffer | 186–370 KB (zstd -19), 246–500 KB (zstd -3), largest late in the 100-min game |
| Encode cost | ~100 ms per checkpoint |
| Restore cost | ~50 ms (plus ~0.5 s once to rebuild GameState) |
| Speedup with 8 chunks | 4.5x on the 20-min game, 2.9x on the 100-min game (threads slow each other ~2x) |
| Sweet spot | 3 chunks (2 checkpoints) gives 2.2x; 12 chunks only reaches 2.6x |

## Architecture

```
first pass / upgrade pass (sequential, as today)
   └─ takes provisional checkpoints in RAM at regular cost intervals
   └─ at the end: policy picks k−1 of them → checkpoint cache (capped, LRU)

re-run of an opened game whose sim version still matches
   └─ restore k checkpoints → k workers in parallel → merged digest

viewer (future)
   └─ nearest checkpoint → restore → simulate forward
```

### 1. Checkpoint codec (in openbw-go)

- **API:** `Game.Checkpoint() []byte` and `openbw.Resume(replay, opts, checkpoint) (*Game, error)`.
- **Lives in openbw-go**, because it owns every state type. The reflection walker from the spike works, but needs stable ids: number memory blocks in discovery order and sort map keys.
- **Covers:**
  - bwgame `State`, `ActionState` and `ReplayState`.
  - The `openbw.Game` wrapper's own state: seq, command tracker, container kills, half-step flag. The event buffer must be empty when a checkpoint is taken.
- **Leaves out:**
  - `GlobalState` (game data).
  - `GameState` (rebuilt by opening the replay).
  - `ReplayState.ActionsDataBuffer` (re-attached from the .rep).
- **Sim version:** the openbw-go version plus a hash of every state type's layout. Any change to a struct automatically invalidates old checkpoints.
- **Header:** magic, sim version, game-data hash, replay checksum, frame, and the `StateHash` at that frame.
- **Compression:** stdlib `flate`. zstd was only ~6% smaller; revisit only if decode speed matters for the viewer.
- **Self-check, free at runtime:** a chunk that resumes from checkpoint *i* must reach checkpoint *i+1*'s `StateHash`. On a mismatch, fall back to a sequential run, drop that replay's checkpoints and file a crash report.

### 2. Checkpoint cache

- **Storage:** one append-only file, `engine_checkpoints.bin`, in the library root, following the `digestcache` pattern. A single file avoids Windows antivirus scanning many small files.
- **Key:** replay checksum + **sim version** + game-data hash. Not EngineVersion: 5 of the last 7 EngineVersion bumps changed only detectors, so checkpoints survive those.
- **Value:** all of a replay's checkpoints in one record, plus its cost profile (see §3).
- **Hard cap:** a constant, e.g. 150 MB, with no setting and no UI. When over the cap, evict whole replays, least recently opened first.
  - "Opened" is tracked by appending tiny touch records.
  - Compaction already rewrites the file once stale records pass 50%; evicted records count as stale.
- Only **opened** games are worth keeping; library-wide background passes do not write checkpoints. That keeps 500 loaded replays from turning into gigabytes.

### 3. Adaptive placement

During a pass, record how long the simulation took per window of frames (a cost profile, ~100 bytes). From that:

- **T** is the measured simulation time of this replay on this machine.
- **target** is the load time we aim for (e.g. 5 s; open question).
- **If T ≤ target:** no checkpoints. That covers every 1v1 and most team games.
- **Otherwise:** k = the smallest chunk count whose predicted wall time is ≤ target. Use the measured speedup curve (see "Chunk count"), capped at the machine's physical cores.
- Cut points sit at **equal simulation cost**, not equal game time: the early game is cheap.
- Store k−1 checkpoints. The frame-0 state comes free from loading the replay.

The first pass doesn't know T until it ends. It takes provisional checkpoints every N seconds of wall time, compressed in RAM (~0.5 MB each), then keeps only the ones the policy picks.

### 4. Parallel digest pass (the hard part)

The digest is not pure simulation. `passState` keeps state across the whole game and reads the live engine on every tick (`tick`, `trackUnloads`, `hotkeys`, `drift`). Saving `passState` inside the checkpoint would tie checkpoints to EngineVersion, which kills the main benefit, so that option is rejected.

**Approach: mergeable detectors**
- Each chunk runs a fresh `passState`, seeded from the engine state at its start. Seeding means synthetic "existing unit" facts: alive units, carried units, research in progress.
- Each chunk produces a partial digest for its frame range.
- A merge step stitches the lists by frame and resolves items that span a boundary.
- Fields to audit one by one: `openUnits`, `lastByUnit`, `openResearch`, `selects`, `carriedBy`, `lastSeen`, `boardedAt`, `hotkeyGroups`, `commanded`, `archonEnergy`, `castsHit`, `vision`, `holds`, `ticks`. Also the economy and army tick cadence: cut points must fall on multiples of `ArmyEveryFrames`.
- Nothing in the digest may depend on absolute event `Seq` numbers.

**Gate:** a golden test where the chunked digest must equal the sequential digest byte for byte, run on a few long fixtures in CI. Every future detector must pass it. That's what keeps this from silently drifting.

**Hot path:** `Focus` on an opened game that has an outdated digest and matching checkpoints → parallel. Everything else → sequential, as today.

### 5. Viewer / rendering (future)

- **Seek:** restore the nearest checkpoint (~50 ms) and simulate forward. The worst case is one chunk.
- **Fast full load:** restore all checkpoints in parallel. Each worker fills dense in-RAM checkpoints (e.g. every 30 s of game time) for its own chunk. The whole game is then scrubbable after about one chunk of wall time.
- Dense checkpoints stay **in RAM for the viewing session only**: about 0.5 MB compressed each, around 100 MB for a 100-minute game at that density, released when the viewer closes.
- The viewer needs sprites and images, and those are already part of the checkpoint.

## Phases

| # | Deliverable | Risk | Value on its own |
|---|---|---|---|
| 1 | Codec + Resume in openbw-go, with a determinism sweep (resume at random frames over a corpus sample; StateHash must match at the end) | Medium | None alone |
| 2 | Checkpoint cache: written on opened long games, adaptive placement, cap + LRU | Low | Enables 3–5 |
| 3 | `engine.Snapshots` (per-second unit views) starts from the nearest checkpoint instead of frame 0 | Low | Immediate win: today a missing second re-simulates from the start |
| 4 | Mergeable detectors + parallel digest pass behind a Labs flag, with the golden equality gate | High | Fast lazy upgrades |
| 5 | Viewer seek + parallel fill | Medium | Rendering features |

Phases 3 and 5 don't touch detectors. If rendering is the next priority, 1 → 2 → 3 → 5 delivers it without the risky phase 4.

## Repo rules this must follow

- I/O: every new file goes through `iofacade`, plus a dated `OK` line in the README I/O audit block.
- New goroutines must be guarded (`GuardNonFatal`).
- No new UI strings and no new setting: the cap is a constant.
- Coverage stays ≥ 82%.
- Never force a full re-analysis: checkpoints are written only by passes that run anyway, plus the opened game.

## Open questions

- Target load time for an opened game (5 s?).
- Cache cap (150 MB?).
- Should the viewer get checkpoints for games the user hasn't opened? Recommendation: no.

## Chunk count

Cost-balanced sweep on the 100-minute game (1m42s straight), on an 8-core / 16-thread i9-9980HK laptop:

| Chunks | Checkpoints | Wall | Speedup | Each chunk slower than alone |
|---|---|---|---|---|
| 1 | 0 | 100 s | 1.0x | 1.0x |
| 2 | 1 | 62 s | 1.65x | 1.2x |
| **3** | **2** | **47 s** | **2.2x** | 1.35x |
| 4 | 3 | 47 s | 2.1x | 1.8x |
| 6 | 5 | 66 s | 1.5x (likely thermal throttling) | 3.8x |
| 8 | 7 | 45 s | 2.3x | 3.4x |
| 12 | 11 | 39 s | 2.6x | 4.4x |
| 16 | 15 | 43 s | 2.4x | 6.4x |

- **Sweet spot: 3 chunks.** It gets ~85% of the best speedup with 2 checkpoints instead of 11.
- Past 3, each extra thread mostly slows the others: the all-core clock falls (turbo and heat on a laptop) and they compete for cache.
- This is one noisy run on one laptop; desktops with better cooling should scale further. So the policy **calibrates itself**: after each parallel run, record the predicted vs actual wall time per chunk count on this machine, and prefer the cheapest k within ~15% of the best seen.
- **Default until calibrated:** k = min(3, physical cores), only when T > target.
- **Storage:** ~2 checkpoints × ~0.4 MB ≈ **under 1 MB per long game**. A 150 MB cap holds 150+ opened long games; 50 MB is probably enough.

## Phase 3 results (2026-12-21)

Snapshot requests start each second's run from the latest stored checkpoint before it, and run the stretches between checkpoints at once. A run from the start with no stored checkpoints leaves them, as an opened pass does. A checkpoint that does not resume is dropped and its seconds replayed from the start.

| Case | From start | From checkpoints |
|---|---|---|
| bgh.rep, 48 seconds spread over the game | 25.7 s | 9.8 s (2.6x) |
| 100-min 8p, seek just before the 2nd checkpoint (69:10) | 69.5 s | 32.3 s |
| 100-min 8p, seek just after it (71:10) | 82.2 s | 0.7 s |
| 100-min 8p, seek near the end (99:00) | 101.6 s | 33.7 s |

Two checkpoints fit parallel full runs; one seek waits up to a chunk. Seeks within the target need checkpoints every target's worth of engine time: phase 5's dense in-RAM checkpoints.

## Phase 5 results (2026-12-21)

The first exact map request of a game starts filling dense checkpoints in memory: every 1.5 s of engine time, at most 10% extra cost, all stretches between stored checkpoints at once. Seeks use them as they appear. The last 2 viewed games keep theirs; older ones stop filling and free them. Nothing is written to disk.

100-min 8p game, 2 stored checkpoints:

| | |
|---|---|
| Dense fill | 71 checkpoints, 34 MB RAM, 71 s in the background |
| Seek before fill (worst) | ~34 s |
| Seek after fill | 1.1 to 2.2 s at 7 points across the game |

## Storing more checkpoints (2026-12-30)

Three stretches at once is still the most that pays for a full run. Jumping is another matter: it waits for the replay from the checkpoint before it, so it gains from every checkpoint stored. A pass over the target now stores all the checkpoints it took (at most 32), instead of 2.

| | 31-min 8p | 44-min 8p |
|---|---|---|
| Late jump, 2 stored | 3.7 s | 9.6 s |
| Late jump, all stored | 1.5 s | 2.1 s |
| Stored size | 2.6 MB | 4.7 MB |

- The dense fill starts with the stretch the viewer is at, and runs at most 3 at once.
- A finished fill of a long game is stored and leaves memory, so each game is filled once.
- At most 2 clips are made at once, plus 1 made ahead. A clip nobody waits for any more is stopped.
- A minute after the last request, checkpoints, clips, digests and art leave memory.
