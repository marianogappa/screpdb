import { STAT_BYTES } from './hdClip.js';
import { playKills } from './clipShorten.js';

// The units whose kills in the play itself are worth counting on screen, by event: the unit's overall kill
// count (what the game shows when it is selected) says nothing about this attack.
const KILLERS = {
  reaver_drop: [83],
  ht_drop: [67, 68],
  lurker_drop: [103],
  undetected_cloak: [61, 103],
  hold_lurkers: [103],
  eraser: [9],
  irradiates: [9],
  maelstrom: [67, 68],
};

const WORKERS = new Set([7, 41, 64]);
const DROPS = ['drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop'];
const SPIDER_MINE = 13;
// The events whose play has one total worth a corner of the screen: the workers a raid killed, the units a
// Queen turned into Broodlings, what the Spider Mines blew up. victims and killers narrow it to those unit
// types; null counts any.
const RAID = { victims: WORKERS, killers: null };
const TOLLS = {
  ...Object.fromEntries(DROPS.map((t) => [t, RAID])),
  zergling_runby: RAID,
  vulture_runby: RAID,
  worker_kills: RAID,
  broodlings: { victims: null, killers: null },
  mine_blast: { victims: null, killers: new Set([SPIDER_MINE]) },
};

// overlaySpec is what an event's clip overlays, or null: the kills its player's units of those types make,
// and the play's total (toll) when it has one.
export function overlaySpec(event) {
  const slot = event?.engine?.subject?.slot;
  if (slot == null) return null;
  const types = KILLERS[event.type] || [];
  const toll = TOLLS[event.type] ? { ...TOLLS[event.type], event } : null;
  if (!types.length && !toll) return null;
  return { kind: 'kills', slot: Number(slot), types, toll };
}

export const overlayKey = (spec) => (spec ? `${spec.kind}:${spec.slot}:${spec.types.join('.')}:${spec.toll ? spec.toll.event.type : ''}` : '');

// tollAt is how many of the play's victims have died by frame.
export function tollAt(clip, spec, frame) {
  if (!spec?.toll) return 0;
  const key = overlayKey(spec);
  if (clip.overlayToll?.key !== key) {
    const { victims, killers } = spec.toll;
    clip.overlayToll = {
      key,
      frames: playKills(spec.toll.event, clip, spec.slot).filter((d) => (!victims || victims.has(d.type)) && (!killers || killers.has(d.killerType))).map((d) => d.frame),
    };
  }
  let n = 0;
  for (const f of clip.overlayToll.frames) if (f <= frame) n += 1;
  return n;
}

// killTallies reads, once per clip, each counted unit's kill count at every sample it was seen in.
export function killTallies(clip, spec) {
  const key = overlayKey(spec);
  if (clip.overlayTallies?.key === key) return clip.overlayTallies.units;
  const types = new Set(spec.types);
  const units = new Map();
  for (const track of clip.tracks || []) {
    const v = track.stats;
    if (!v) continue;
    for (let o = 0; o + STAT_BYTES <= v.byteLength; o += STAT_BYTES) {
      if (v.getUint8(o + 4) !== spec.slot || !types.has(v.getUint16(o + 2, true))) continue;
      const unit = v.getUint16(o, true);
      const kills = v.getUint16(o + 14, true);
      let seen = units.get(unit);
      if (!seen) units.set(unit, (seen = { first: kills, samples: [] }));
      seen.samples.push([track.frame, kills]);
    }
  }
  clip.overlayTallies = { key, units };
  return units;
}

// killsAt is how many each counted unit has killed in the clip by frame, those with any.
export function killsAt(units, frame) {
  const out = [];
  for (const [unit, { first, samples }] of units) {
    let kills = first;
    for (const [f, k] of samples) {
      if (f > frame) break;
      kills = k;
    }
    if (kills > first) out.push({ unit, kills: kills - first });
  }
  return out;
}

// Where a badge may sit around its unit, in order of preference: above first, as the game puts its own bars
// below.
const SPOTS = [
  [0, -1], [1, -1], [-1, -1], [1, 0], [-1, 0], [1, 1], [-1, 1], [0, 1],
];
const GAP = 4;
// A badge moves only when its spot gets this much worse than the best: one that hops about is unreadable.
const STAY = 1.6;

const overlap = (a, b) => Math.max(0, Math.min(a.x1, b.x1) - Math.max(a.x0, b.x0)) * Math.max(0, Math.min(a.y1, b.y1) - Math.max(a.y0, b.y0));

function spotBox(anchor, w, h, [dx, dy]) {
  const cx = (anchor.x0 + anchor.x1) / 2;
  const cy = (anchor.y0 + anchor.y1) / 2;
  const x0 = dx < 0 ? anchor.x0 - GAP - w : dx > 0 ? anchor.x1 + GAP : cx - w / 2;
  const y0 = dy < 0 ? anchor.y0 - GAP - h : dy > 0 ? anchor.y1 + GAP : cy - h / 2;
  return { x0, y0, x1: x0 + w, y1: y0 + h };
}

// placeBadge picks where a w by h badge goes beside anchor (screen pixels): the spot covering least of the
// obstacles (other units, other badges, the title) and nothing off screen, keeping the spot it had (prev)
// unless another is much clearer.
export function placeBadge(anchor, w, h, obstacles, bounds, prev = -1) {
  const cost = (i) => {
    const b = spotBox(anchor, w, h, SPOTS[i]);
    let c = i * 0.5;
    for (const o of obstacles) c += overlap(b, o);
    const inside = overlap(b, bounds);
    c += (w * h - inside) * 4;
    return c;
  };
  let best = 0;
  let bestCost = Infinity;
  for (let i = 0; i < SPOTS.length; i += 1) {
    const c = cost(i);
    if (c < bestCost) {
      best = i;
      bestCost = c;
    }
  }
  if (prev >= 0 && cost(prev) <= bestCost * STAY + 8) best = prev;
  const box = spotBox(anchor, w, h, SPOTS[best]);
  return { spot: best, x: box.x0, y: box.y0, box };
}
