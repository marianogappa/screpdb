import { FRAME_MS } from './hdClip.js';
import { pointInPolygon } from './labelPlacement.js';

// A short clip is a highlight reel's cut of an event's clip: the moments that tell the play (how it arrives,
// the unload or the cast, the killing that matters) joined by quick dips to black, without the travel, the
// waiting and the mopping up between and after them.

const at = (seconds) => Math.round((seconds * 1000) / FRAME_MS);

const DROPS = new Set(['drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop']);

// Per kind: open, the seconds kept from the start (the play arriving); key, the seconds kept before and after
// the event's own moment (an unload, a recall, a cast). Kinds not here play in full: their whole length is
// the show (an elevator's hops, a flock, a face-off).
const KINDS = {
  drop: { open: 2.5, key: [2.5, 2.5] },
  recall: { open: 3, key: [1.5, 2] },
  maelstrom: { open: 0, key: [1, 1.5] },
  nuke: { open: 2, key: [2, 3] },
  eraser: { open: 2, key: [1, 1] },
  undetected_cloak: { open: 2, key: [1, 1] },
  hold_lurkers: { open: 2.5, key: [1, 1] },
  irradiates: { open: 1.5, key: [1, 1] },
  attack: { open: 2, key: [1, 1] },
  worker_kills: { open: 2, key: [1, 1] },
  overrun: { open: 2, key: [1, 1] },
  hydra_bust: { open: 2, key: [1, 1] },
  vulture_runby: { open: 2, key: [1, 1] },
  zergling_runby: { open: 3, key: [1, 1] },
  muta_arrival: { open: 2, key: [1, 1] },
  undefended_air_harass: { open: 2, key: [1, 1] },
  nydus_attack: { open: 2, key: [1.5, 1.5] },
  mine_blast: { open: 1.5, key: [1, 1] },
  broodlings: { open: 1.5, key: [1, 1] },
};

// A kill is shown from a little before (the shot, the storm landing) to a little after (the death itself).
const KILL_BEFORE = 1.6;
const KILL_AFTER = 0.6;
const LOSS_BEFORE = 1;
const LOSS_AFTER = 0.5;
// Enough damage has been shown once this share of what the play killed, by value, has died.
const ENOUGH = 0.7;
const SETTLE = 1.5;
// Gaps shorter than this play on: a dip there would be busier than the wait it saves.
const LONGEST_KEPT_GAP = 3;
// Not worth cutting a clip that would lose less than this.
const LEAST_SAVED = 3;
// The black at a join: it covers the cut, then fades into the next moment.
export const DIP_OUT = 0.12;
export const DIP_IN = 0.3;

const TOWN_HALLS = new Set([106, 131, 132, 133, 154]);
const TRANSPORTS = new Set([11, 42, 69]);
// A drop opens on its transports crossing into the base, from a little before; the flight there is cut.
const CROSSING_BEFORE = 1.5;
const CROSSING_AFTER = 1;

// cutsShort says whether an event's kind has a short cut at all.
export const cutsShort = (type) => Boolean(KINDS[DROPS.has(type) ? 'drop' : type]);

// crossing is the first frame one of slot's transports is inside the base the event hits, or -1.
function crossing(event, clip, slot) {
  const polygon = event.base?.polygon;
  if (!DROPS.has(event.type) || !polygon?.length || !clip.tracks?.length) return -1;
  const transports = new Set();
  for (const track of clip.tracks) {
    const v = track.stats;
    for (let o = 0; o + 16 <= v.byteLength; o += 16) {
      if (v.getUint8(o + 4) === slot && TRANSPORTS.has(v.getUint16(o + 2, true))) transports.add(v.getUint16(o, true));
    }
  }
  if (!transports.size) return -1;
  for (let f = 0; f < clip.frames.length; f += 1) {
    for (const d of clip.frames[f]) {
      if (transports.has(d.unit) && pointInPolygon(polygon, d.x, d.y)) return f;
    }
  }
  return -1;
}

// shortPlan is the parts of a clip (clip frames, [from, to)) a short version plays, in order, and how long it
// lasts; null when the event's kind plays in full, nothing it killed tells where the play is, or cutting
// would save too little.
export function shortPlan(event, clip) {
  const kind = KINDS[DROPS.has(event?.type) ? 'drop' : event?.type];
  const count = clip?.frames?.length || 0;
  if (!kind || !count) return null;
  const slot = clip.slots?.get(Number(event.actor?.player_id)) ?? event.engine?.subject?.slot;
  if (slot == null) return null;
  const kills = (clip.deaths || []).filter((d) => d.killer === slot && d.owner !== slot && d.frame < count);
  if (!kills.length) return null;
  const losses = (clip.deaths || []).filter((d) => d.owner === slot && d.frame < count);

  const total = kills.reduce((sum, d) => sum + d.value, 0);
  let sum = 0;
  let enough = kills[kills.length - 1].frame;
  for (const d of kills) {
    sum += d.value;
    if (sum >= ENOUGH * total) { enough = d.frame; break; }
  }
  for (const d of kills) if (TOWN_HALLS.has(d.type)) enough = Math.max(enough, d.frame);
  const end = Math.min(count, enough + at(SETTLE) + 1);

  const moment = at(Number(event.second) || 0) - clip.from;
  const entry = crossing(event, clip, slot);
  const opening = entry > 0 ? [entry - at(CROSSING_BEFORE), entry + at(CROSSING_AFTER)] : [0, at(kind.open)];
  const windows = [opening, [moment - at(kind.key[0]), moment + at(kind.key[1])]];
  for (const d of kills) windows.push([d.frame - at(KILL_BEFORE), d.frame + at(KILL_AFTER)]);
  for (const d of losses) windows.push([d.frame - at(LOSS_BEFORE), d.frame + at(LOSS_AFTER)]);
  windows.push([enough - at(KILL_BEFORE), end]);

  const segments = [];
  for (const [a, b] of windows.map(([a, b]) => [Math.max(0, a), Math.min(end, b)]).filter(([a, b]) => b > a).sort((x, y) => x[0] - y[0])) {
    const last = segments[segments.length - 1];
    if (last && a - last[1] <= at(LONGEST_KEPT_GAP)) last[1] = Math.max(last[1], b);
    else segments.push([a, b]);
  }
  const frames = segments.reduce((n, [a, b]) => n + b - a, 0);
  if (!frames || count - frames < at(LEAST_SAVED)) return null;
  return { segments, seconds: (frames * FRAME_MS) / 1000 };
}

// shortPlace is where second t of a short clip falls in its clip: the frame, how far along to the next, and
// how much black covers it at a join.
export function shortPlace(plan, t) {
  let start = 0;
  const { segments } = plan;
  for (let i = 0; i < segments.length; i += 1) {
    const [a, b] = segments[i];
    const length = ((b - a) * FRAME_MS) / 1000;
    if (t < start + length || i === segments.length - 1) {
      const local = Math.max(0, Math.min(t - start, length));
      const exact = a + (local * 1000) / FRAME_MS;
      const frame = Math.min(b - 1, Math.floor(exact));
      const along = frame < b - 1 ? exact - frame : 0;
      const fadeIn = i > 0 && local < DIP_IN ? 1 - local / DIP_IN : 0;
      const fadeOut = i < segments.length - 1 && length - local < DIP_OUT ? 1 - (length - local) / DIP_OUT : 0;
      return { frame, along, black: Math.max(fadeIn, fadeOut) };
    }
    start += length;
  }
  return { frame: 0, along: 0, black: 0 };
}

// shortSecond is when a clip frame plays in the short clip, or null when it is cut.
export function shortSecond(plan, frame) {
  let start = 0;
  for (const [a, b] of plan.segments) {
    if (frame >= a && frame < b) return start + ((frame - a) * FRAME_MS) / 1000;
    start += ((b - a) * FRAME_MS) / 1000;
  }
  return null;
}

// shortJump is where a clip playing frame by frame goes next when it shortens as it plays: the frame itself
// while kept, the next part's first frame when frame was cut, or -1 past the last part.
export function shortJump(plan, frame) {
  for (const [a, b] of plan.segments) {
    if (frame < a) return a;
    if (frame < b) return frame;
  }
  return -1;
}

const SHORT_REVIEW_EACH = 3;

// shortReviewQueue picks plays to judge short cuts on: a few of each kind that has one, taking turns between
// kinds so the queue stays varied, judged afresh.
export function shortReviewQueue(plays) {
  const byKind = new Map();
  for (const p of plays) {
    const type = p.event?.type;
    if (!cutsShort(type)) continue;
    if (!byKind.has(type)) byKind.set(type, []);
    if (byKind.get(type).length < SHORT_REVIEW_EACH) byKind.get(type).push({ ...p, key: `short:${p.key}`, verdict: undefined, note: undefined });
  }
  const out = [];
  for (let i = 0; i < SHORT_REVIEW_EACH; i += 1) {
    for (const list of byKind.values()) if (list[i]) out.push(list[i]);
  }
  return out;
}
