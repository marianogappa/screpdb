# How expert golden-line timings are measured

Every `Marker.Expert` `TargetSecond` / `Tolerance` in `definitions.go` should
trace back to a run of this procedure. Where a value does not, its comment says
so ("unmeasured legacy").

The procedure is committed as `scripts/expert-mine` — see its package comment
for usage. It stages the labelled pro subset into a folder, reads that folder
into the in-memory replay library with the production loader (the same parse,
filters and pattern detection the dashboard runs), and emits per-milestone
percentiles, the in-band% of the current definitions, and proposed values, plus
the phase-2 (non-BO constant) measurements. Re-running it with
`-stage=false` after editing `definitions.go` recomputes in-band% against the
new bands — the acceptance check below.

## Corpus

Aurora-ID-labelled progamer player-games from the local `screpharvest` harvest.
A row counts as a progamer game iff:

```
row.auroraId != 0
  ∧ row.auroraId ∈ pros_merged.json[name]
  ∧ row.auroraId ∉ pro_exclusions.json[name]
```

`auroraId == 0` is CWAL's unidentified-player sentinel. Filtering on the
harvest's own `proName` field instead is **wrong**: 5,189 rows carry
`auroraId == 0` and inherit a pro label, which alone accounts for 56% of the
raw pro-labelled set.

Restrict to `duration >= 240s` and 1v1 melee. Pass every harvest
(`-harvest a,b,c`: `harvest`, `harvest-2026-10`, `harvest-2026-11-long`); the
2026-12 run labelled **15,076 player-games** across them, three times the first
harvest alone (corpus hash and per-run tallies land in the tool's `meta.json`).

## Joining a label to a `(replay, player)` row

`replays.file_name` ↔ `<matchId>.rep`, then, in order:

1. `players.name == row.toon`
2. else eliminate by `row.oppToon` matching the other slot (1v1 only)
3. else the unique player of the pro's race (fails on mirrors)

Drop what none of the three resolve — currently ~6%. Never guess.

## Measurement source

Every `bo_`-prefixed marker of a resolved pro player, read off the loaded
corpus: `library.Replay.Markers`, keyed by feature name through
`library.Features` and filtered to the player's own slot.

`payload.expert_actuals[i].second` is milestone `i` of `Marker.Expert`, in
declaration order. This is the same resolution path the Build Orders tab
compares against, so the measured distribution is by construction the
distribution the band scores.

**The measurement is detection-bound.** Actuals depend on
`earlyfilter` / `builddedup` / `cmdenrich`; re-run after any detection change.

## Statistics

- Percentiles are nearest-rank over the sorted sample: `sorted[round(q·(n−1))]`.
- `TargetSecond` = median.
- `Tolerance` = `Asym(median - p10, p90 - median)`, floored at 2s per side so
  neither side degenerates to zero width.
- Bands widen with game time, and that is expected. But where p10 to p90
  spans more than 40% of the target second, progamers spread that step so
  widely that the band says nothing. Use the middle half instead:
  `Asym(median - p25, p75 - median)`, commented `p25/50/75`. About half of
  progamer games then land in band.
- Otherwise, by construction ~80% of progamer games land in band. A milestone sitting near
  100% has a band too wide to say anything; near 0% is mis-centred.
- **Do not bake a value with `n < 20`.** Fall back to the shared family table,
  or wrap the events in `unmeasured(...)`: the Build Orders tab then draws no
  progamer range for them and does not judge the player against them.
- Never derive one milestone from another. `secAfter(pool, BuildTimeSpawningPool)`
  was 2s short of the observed pool→zergling gap, because building time does not
  include larva availability.

## Shared tables

A table shared across buckets (e.g. the mech opening backbone) must be measured
**pooled over exactly the buckets that use it**, not on its largest bucket. If a
sub-bucket's own median disagrees with the pooled median, that is a signal the
table is modelling two different things and should split — this is how the
fact-first / expand-first mech split was found.

Pooling shares the *target* legitimately; it does not always share the
*spread*. A rare sub-bucket can sit outside a band derived from a common one.
That is acceptable — the band is meant to say "this is unusual" — but check it
is not hiding a missing split.

## Ladder-measured bands

Bands marked `ladder MMR≥2000` come from ranked games where both players are
rated 2000 or more, not from the progamer corpus:
`go run ./scripts/expert-mine -harvest a,b,c -ladder-mmr 2000 -workdir …`.
Prefer a progamer measurement once it reaches the sample floor. For a rare
opener, the progamer and ladder samples may be pooled (deduplicated by game and
player) when neither alone reaches the floor; its comment says so.

## Matchup templates

When progamers play an opener at a different pace per matchup, a band pooled
over both spans both. Split it with `ExpertByMatchup` once each matchup reaches
the sample floor: same milestones, same order. `actuals.tsv` carries the
matchup for the split.

## Changing these values

Targets and tolerances are presentation, not detection: `expert_actuals`
positions are unchanged, so `markers_golden.json` does not move — as long as no
milestone is added to or removed from a marker's `Expert` list. Adding or
removing one shifts payload positions, so regenerate `markers_golden.json`.
Neither needs a `core.DetectorVersion` bump: nothing is re-ingested, and the
version only tracks what `scripts/pro-pack` computes (see AGENTS.md).

Run `go generate ./...` to refresh SPECIFICATION.md.
