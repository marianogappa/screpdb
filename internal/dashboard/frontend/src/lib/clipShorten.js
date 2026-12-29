import { CARGO_BYTES, FRAME_MS } from './hdClip.js';
import { pointInPolygon } from './labelPlacement.js';

// A short clip is a highlight reel's cut of an event's clip: the moments that tell the play (how it arrives,
// the unload or the cast, the killing that matters) joined by quick dips to black, without the travel, the
// waiting and the mopping up between and after them.

const at = (seconds) => Math.round((seconds * 1000) / FRAME_MS);

const DROPS = new Set(['drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop']);
const TRANSPORTS = [11, 42, 69];
const ARBITER = 71;
const AIR_BIO = new Set([42, 43, 44, 45, 47, 62]);

// Per kind:
// - open: the seconds kept from the start, when nothing says where the play arrives.
// - arrival: the unit types whose coming tells where it arrives (a transport over the base, an Arbiter into view).
// - key: the seconds kept before and after the event's own moment (an unload, a recall, a cast).
// - budget: the seconds of killing shown, from its first kill on, before the cut moves on to a town hall falling
//   or ends; without one, the killing plays until most of the damage is done.
//   The killing stops early, a couple of seconds after its last kill, when it is over before the budget is.
// - climax: a town hall falling after the budget is shown, from a little before it goes down.
// - toll: the killing that runs on after the budget ends on a short last look, its final kills with the
//   play's total (clipOverlay's toll badge).
// - victims: the unit types whose deaths count, when the play only hits some (a Maelstrom's Mutalisks).
// - killers: the unit types whose kills count, when only some are the play's (a mine blast's Spider Mines).
// Kinds not here play in full: their whole length is the show (an elevator's hops, a flock, a face-off).
const KINDS = {
  drop: { open: 0, arrival: TRANSPORTS, key: [2, 2.5], budget: 5, climax: true, toll: true },
  recall: { open: 3, arrival: [ARBITER], key: [1, 4], budget: 4, climax: true },
  maelstrom: { open: 0, key: [1, 1.5], victims: AIR_BIO },
  nuke: { open: 2, key: [2, 3] },
  eraser: { open: 2, key: [1, 1], budget: 5 },
  undetected_cloak: { open: 2, key: [1, 1] },
  hold_lurkers: { open: 2.5, key: [1, 1], budget: 5 },
  irradiates: { open: 0, key: [1, 1], budget: 6 },
  attack: { open: 2, key: [1, 1], budget: 6, climax: true },
  worker_kills: { open: 2, key: [1, 1], budget: 5, toll: true },
  overrun: { open: 2, key: [1, 1], budget: 5, climax: true },
  hydra_bust: { open: 2, key: [1, 1], budget: 5, climax: true },
  vulture_runby: { open: 2, key: [1, 1], budget: 4.5, toll: true },
  zergling_runby: { open: 3, key: [1, 1], budget: 4.5, climax: true, toll: true },
  muta_arrival: { open: 2, key: [1, 1], budget: 5, toll: true },
  undefended_air_harass: { open: 2, key: [1, 1], budget: 5, toll: true },
  nydus_attack: { open: 2, key: [1.5, 1.5], budget: 5, climax: true },
  mine_blast: { open: 1.5, key: [1, 1], budget: 5, killers: [13] },
  broodlings: { open: 1.5, key: [1, 1] },
};

// A kill is shown from a little before (the shot, the storm landing) to a little after (the death itself).
const KILL_BEFORE = 1.6;
const KILL_AFTER = 0.6;
const LOSS_BEFORE = 1;
const LOSS_AFTER = 0.5;
// Without a budget, enough damage has been shown once this share of what the play killed, by value, has died.
const ENOUGH = 0.7;
const SETTLE = 1.5;
// A town hall falling is the play's last word: shown from a little before it goes down.
const CLIMAX_BEFORE = 2.5;
// Gaps shorter than this play on: a dip there would be busier than the wait it saves.
const LONGEST_KEPT_GAP = 3;
// A toll's last look is a jump of its own, unless it is nearer than this.
const LEAST_JUMP = 1;
// Not worth cutting a clip that would lose less than this.
const LEAST_SAVED = 1.5;
// The black at a join: it covers the cut, then fades into the next moment.
export const DIP_OUT = 0.12;
export const DIP_IN = 0.3;

const TOWN_HALLS = new Set([106, 131, 132, 133, 154]);
// Only kills around the event's focus are its own: a fight elsewhere in the clip is not.
const FOCUS_MARGIN = 192;
// After its last kill the killing settles for this long.
const AFTER_LAST_KILL = 2;
// A toll's last look: from a little before the play's last kill to a little after, when it comes this much after
// the budget.
const TOLL_GAP = 2;
const TOLL_BEFORE = 1;
// The crossing is shown only when it comes this soon before the event's moment; earlier, the trip is cut.
const ARRIVAL_NEAR = 3;
// A play arrives from a little before its units cross into the base it hits or, with no base, come this near
// its point (about half a screen); the trip there is cut.
const ARRIVAL_REACH = 480;
const ARRIVAL_BEFORE = 0.5;
const ARRIVAL_AFTER = 1;
// A recall's units arrive this long after its command.
const RECALL_DELAY = 1.4;
const LOOK_RECALL = 4;

const kindOf = (type) => KINDS[DROPS.has(type) ? 'drop' : type];

// cutsShort says whether an event's kind has a short cut at all.
export const cutsShort = (type) => Boolean(kindOf(type));

// unitsOf is slot's units of types in the clip; with loaded, only those seen carrying units (a drop's
// transports, not every Overlord on the map).
function unitsOf(clip, slot, types, loaded) {
  const carriers = new Set();
  if (loaded) {
    for (const track of clip.tracks || []) {
      const v = track.cargo;
      for (let o = 0; v && o + CARGO_BYTES <= v.byteLength; o += CARGO_BYTES) carriers.add(v.getUint16(o, true));
    }
  }
  const out = new Set();
  for (const track of clip.tracks || []) {
    const v = track.stats;
    for (let o = 0; o + 16 <= v.byteLength; o += 16) {
      const unit = v.getUint16(o, true);
      if (v.getUint8(o + 4) === slot && types.includes(v.getUint16(o + 2, true)) && (!loaded || carriers.has(unit))) out.add(unit);
    }
  }
  return out;
}

// arrival is the first frame one of slot's arriving units is inside the base the event hits (near its point
// when it hits none), or -1.
function arrival(event, clip, slot, types) {
  if (!types) return -1;
  const units = unitsOf(clip, slot, types, types === TRANSPORTS);
  if (!units.size) return -1;
  const polygon = event.base?.polygon?.length ? event.base.polygon : null;
  const point = event.engine?.point || event.target_point;
  const reach2 = ARRIVAL_REACH * ARRIVAL_REACH;
  for (let f = 0; f < clip.frames.length; f += 1) {
    for (const d of clip.frames[f]) {
      if (!units.has(d.unit)) continue;
      if (polygon ? pointInPolygon(polygon, d.x, d.y) : point && (d.x - point.x) ** 2 + (d.y - point.y) ** 2 <= reach2) return f;
    }
  }
  return -1;
}

// playKills are the deaths slot caused around the event's focus, in order.
export function playKills(event, clip, slot) {
  const f = event.engine?.focus;
  const near = (d) => !f || (d.x >= f.x - FOCUS_MARGIN && d.x <= f.x + f.w + FOCUS_MARGIN && d.y >= f.y - FOCUS_MARGIN && d.y <= f.y + f.h + FOCUS_MARGIN);
  return (clip.deaths || []).filter((d) => d.killer === slot && d.owner !== slot && d.frame < clip.frames.length && near(d));
}

// keyMoments are the frames of the event's own moment and, for a chained recall, the next recall its player
// casts after it (the recalled Arbiter recalling again).
function keyMoments(event, clip, slot, moment) {
  if (event.type !== 'recall' || !event.chained) return [moment];
  const next = (clip.looks || []).find((l) => l.kind === LOOK_RECALL && l.owner === slot && l.frame > moment);
  return next ? [moment, next.frame + at(RECALL_DELAY)] : [moment];
}

// The fight that broke a ZvZ plays from its armies meeting to its last death, whoever died: only its lulls are cut.
const BREAK_BEFORE = 2.5;
const BREAK_AFTER = 1.5;

function breakPlan(clip) {
  const fighters = new Set(clip.slots?.values() || []);
  const deaths = (clip.deaths || []).filter((d) => d.frame < clip.frames.length && d.killer !== d.owner && fighters.has(d.killer) && fighters.has(d.owner));
  if (!deaths.length) return null;
  const windows = [[0, deaths[0].frame], ...deaths.map((d) => [d.frame - at(BREAK_BEFORE), d.frame + at(BREAK_AFTER)])];
  return planOf(windows.map(([a, b]) => ({ a, b })), clip.frames.length, null);
}

// planOf joins the windows of a clip worth playing, or is null when cutting to them would save too little.
function planOf(windows, end, held, count = end) {
  const segments = [];
  for (const { a, b, jump } of windows.map((w) => ({ ...w, a: Math.max(0, w.a), b: Math.min(end, w.b) })).filter((w) => w.b > w.a).sort((x, y) => x.a - y.a)) {
    const last = segments[segments.length - 1];
    if (last && a - last[1] <= (jump ? at(LEAST_JUMP) : at(LONGEST_KEPT_GAP))) last[1] = Math.max(last[1], b);
    else segments.push([a, b]);
  }
  const frames = segments.reduce((n, [a, b]) => n + b - a, 0);
  if (!frames || count - frames < at(LEAST_SAVED)) return null;
  return { segments, seconds: (frames * FRAME_MS) / 1000, held };
}

// shortPlan is the parts of a clip (clip frames, [from, to)) a short version plays, in order, and how long it
// lasts; null when the event's kind plays in full, nothing it killed tells where the play is, or cutting
// would save too little.
export function shortPlan(event, clip) {
  const kind = kindOf(event?.type);
  const count = clip?.frames?.length || 0;
  if (!kind || !count) return null;
  if (event.why_breaks) return breakPlan(clip);
  const slot = clip.slots?.get(Number(event.actor?.player_id)) ?? event.engine?.subject?.slot;
  if (slot == null) return null;
  const moment = at(Number(event.second) || 0) - clip.from;
  const kills = playKills(event, clip, slot).filter((d) => (!kind.victims || (kind.victims.has(d.type) && d.frame >= moment)) && (!kind.killers || kind.killers.includes(d.killerType)));
  if (!kills.length) return null;

  const entry = arrival(event, clip, slot, kind.arrival);
  const keys = keyMoments(event, clip, slot, moment);
  const windows = keys.map((k) => [k - at(kind.key[0]), k + at(kind.key[1])]);
  if (entry > 0 && (!DROPS.has(event.type) || entry >= moment - at(ARRIVAL_NEAR))) windows.push([entry - at(ARRIVAL_BEFORE), entry + at(ARRIVAL_AFTER)]);
  else if (entry < 0 && kind.open) windows.push([0, at(kind.open)]);
  let end;
  let held = null;
  if (kind.budget) {
    const last = keys[keys.length - 1];
    const first = (kills.find((d) => d.frame >= last - at(KILL_AFTER)) || kills[0]).frame;
    const within = kills.filter((d) => d.frame >= first && d.frame <= first + at(kind.budget));
    const until = Math.min(first + at(kind.budget), within[within.length - 1].frame + at(AFTER_LAST_KILL));
    windows.push([first - at(KILL_BEFORE), until + 1]);
    end = until + 1;
    const halls = kind.climax ? kills.filter((d) => TOWN_HALLS.has(d.type)) : [];
    const climax = halls.length ? halls[halls.length - 1].frame : -1;
    const lastKill = kills[kills.length - 1].frame;
    if (climax > until) {
      windows.push([climax - at(CLIMAX_BEFORE), climax + at(SETTLE) + 1]);
      end = climax + at(SETTLE) + 1;
    } else if (kind.toll && lastKill > until + at(TOLL_GAP)) {
      const from = lastKill - at(TOLL_BEFORE);
      windows.push(Object.assign([from, lastKill + at(SETTLE) + 1], { jump: true }));
      const near = kills.filter((d) => d.frame >= from - at(TOLL_BEFORE));
      held = { from, x: near.reduce((s, d) => s + d.x, 0) / near.length, y: near.reduce((s, d) => s + d.y, 0) / near.length };
      end = lastKill + at(SETTLE) + 1;
    }
    end = Math.min(count, end);
  } else {
    const total = kills.reduce((sum, d) => sum + d.value, 0);
    let sum = 0;
    let enough = kills[kills.length - 1].frame;
    for (const d of kills) {
      sum += d.value;
      if (sum >= ENOUGH * total) { enough = d.frame; break; }
    }
    for (const d of kills) if (TOWN_HALLS.has(d.type)) enough = Math.max(enough, d.frame);
    end = Math.min(count, enough + at(SETTLE) + 1);
    for (const d of kills) windows.push([d.frame - at(KILL_BEFORE), d.frame + at(KILL_AFTER)]);
    for (const d of (clip.deaths || []).filter((x) => x.owner === slot)) windows.push([d.frame - at(LOSS_BEFORE), d.frame + at(LOSS_AFTER)]);
    windows.push([enough - at(KILL_BEFORE), end]);
  }

  return planOf(windows.map((w) => ({ a: w[0], b: w[1], jump: w.jump })), end, held, count);
}

// heldView is camera kept on the play's last kills while a short cut's last look plays: the event's camera
// may have moved on to other fighting by then. It stays inside bounds (the part of the map the clip recorded),
// off centre or closer in if it must: past them there is nothing to draw.
export function heldView(plan, frame, camera, bounds) {
  const held = plan?.held;
  if (!held || !camera || frame < held.from) return camera;
  const b = bounds || { x: 0, y: 0, w: Infinity, h: Infinity };
  const scale = Math.min(1, b.w / camera.w, b.h / camera.h);
  const w = camera.w * scale;
  const h = camera.h * scale;
  const fit = (c, size, lo, span) => Math.min(Math.max(c - size / 2, lo), lo + span - size);
  return { ...camera, w, h, x: fit(held.x, w, b.x, b.w), y: fit(held.y, h, b.y, b.h) };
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
