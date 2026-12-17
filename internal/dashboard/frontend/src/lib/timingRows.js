import { gamePhaseFor, gamePhaseStarts } from './gamePhase.js';

const boundsOf = (game) => [Number(game?.early_game_ends_at_second) || 0, Number(game?.mid_game_ends_at_second) || 0];

// phaseWindows are the phases a game went through, each with the seconds it spans.
export const phaseWindows = (game) => {
  const starts = { early: 0, ...gamePhaseStarts(...boundsOf(game)) };
  const phases = ['early', 'mid', 'late'].filter((phase) => starts[phase] != null);
  return phases.map((phase, i) => ({
    phase,
    from: starts[phase],
    to: i + 1 < phases.length ? starts[phases[i + 1]] : Number(game?.duration_seconds) || Infinity,
  }));
};

export const inPhase = (game, phase) => (point) => !phase || gamePhaseFor(point.second, ...boundsOf(game)) === phase;

// hatchTogether joins Zerg units of one type started in the same second: larvae morphed at once, and the two
// Zerglings or Scourge of an egg. Every other unit stays its own.
export const hatchTogether = (points, isZerg) => {
  const eggs = new Map();
  return points.reduce((out, p) => {
    const id = isZerg(p.playerId) ? `${p.playerId}|${p.key}|${p.second}` : null;
    const egg = id && eggs.get(id);
    if (egg) {
      egg.count += p.count || 1;
      egg.done = Math.max(egg.done, p.done);
      return out;
    }
    const own = { ...p, count: p.count || 1 };
    if (id) eggs.set(id, own);
    out.push(own);
    return out;
  }, []);
};

// packLanes puts each [from, to] span in the first lane where it does not touch the one before it.
export const packLanes = (spans, gap = 2) => {
  const ends = [];
  return spans.map(([from, to]) => {
    let lane = ends.findIndex((end) => end <= from);
    if (lane < 0) lane = ends.length;
    ends[lane] = to + gap;
    return lane;
  });
};

const SCALES = [1, 0.9, 0.8, 0.7, 0.6];

// fitLanes packs marks into shared lanes as large as the room allows: it shrinks them step by step, and what
// still has no lane at the smallest size is left over, with the last lane kept free to say so.
export const fitLanes = (points, { spanOf, laneHeight, room }) => {
  const pack = (scale) => {
    const marks = points.map((p) => ({ p, span: spanOf(p, scale) })).sort((a, b) => a.span[0] - b.span[0]);
    const lanes = packLanes(marks.map((m) => m.span));
    return { scale, placed: marks.map((m, i) => ({ p: m.p, lane: lanes[i] })), lanes: Math.max(0, ...lanes.map((l) => l + 1)), leftover: [] };
  };
  let fit = null;
  for (const scale of SCALES) {
    fit = pack(scale);
    if (fit.lanes * laneHeight(scale) <= room) return fit;
  }
  const kept = Math.max(1, Math.floor(room / laneHeight(fit.scale)) - 1);
  return {
    ...fit,
    lanes: kept + 1,
    placed: fit.placed.filter((m) => m.lane < kept),
    leftover: fit.placed.filter((m) => m.lane >= kept).map((m) => m.p),
  };
};

// foldMarks gathers the left over marks that finish close together, each group drawn as one "+N".
export const foldMarks = (points, xAt, width) => {
  const groups = [];
  for (const p of [...points].sort((a, b) => a.done - b.done)) {
    const last = groups[groups.length - 1];
    if (last && xAt(p.done) - xAt(last.points[0].done) < width) last.points.push(p);
    else groups.push({ points: [p] });
  }
  return groups.map(({ points: own }) => ({
    points: own,
    x: xAt(own[0].done),
    count: own.reduce((sum, p) => sum + (p.count || 1), 0),
    second: Math.min(...own.map((p) => p.second)),
    done: own[own.length - 1].done,
  }));
};

const TICK_STEPS = [30, 60, 120, 300, 600];

export const ticksBetween = (from, to, width, minGap = 46) => {
  const step = TICK_STEPS.find((s) => (s / (to - from)) * width >= minGap) || TICK_STEPS[TICK_STEPS.length - 1];
  const ticks = [];
  for (let s = Math.ceil(from / step) * step; s <= to; s += step) ticks.push(s);
  return ticks;
};
