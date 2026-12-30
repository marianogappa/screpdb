import { FRAME_MS, MODE, drawMode, statOf, trackAt, workName, workOf, worksIn } from './hdClip.js';

const sec = (s) => Math.round((s * 1000) / FRAME_MS);

// A unit is called out each time its kills reach another multiple of this.
export const KILL_STEP = 10;
export const KILLS_SHOWN = sec(2);
export const DONE_SHOWN = sec(3);
// Work that vanished with less than this done was cancelled, not finished.
const NEARLY_DONE = 0.85;

const found = new WeakMap();

// calloutsIn lists what a clip calls out over its units: { frame, until, unit, owner, kind, count } when a
// unit's kills reach another KILL_STEP, and { frame, until, unit, owner, kind: 'upgrade' | 'research', name,
// level } when a building finishes an upgrade or a research. Frames count from the clip's first.
export function calloutsIn(clip) {
  if (found.has(clip)) return found.get(clip);
  const out = [];
  const tracks = clip?.tracks || [];
  for (let i = 1; i < tracks.length; i += 1) {
    const before = tracks[i - 1];
    const now = tracks[i];
    const v = now.stats;
    for (let o = 0; v && o + 16 <= v.byteLength; o += 16) {
      const unit = v.getUint16(o, true);
      const kills = v.getUint16(o + 14, true);
      if (kills < KILL_STEP) continue;
      const was = statOf(before, unit)?.kills ?? kills;
      const step = Math.floor(kills / KILL_STEP) * KILL_STEP;
      if (was < step) out.push({ frame: now.frame, until: now.frame + KILLS_SHOWN, unit, owner: v.getUint8(o + 4), kind: 'kills', count: step });
    }
    for (const w of worksIn(before)) {
      if ((w.kind !== 'upgrade' && w.kind !== 'research') || w.done < NEARLY_DONE) continue;
      const after = workOf(now, w.unit);
      if (after?.kind === w.kind) continue;
      const stat = statOf(now, w.unit);
      if (!stat) continue;
      const work = workOf(before, w.unit);
      out.push({ frame: now.frame, until: now.frame + DONE_SHOWN, unit: w.unit, owner: stat.owner, kind: w.kind, name: workName(clip.workNames, w.kind, work.what), level: work.level });
    }
  }
  found.set(clip, out);
  return out;
}

// unitPlace is where a unit's own art is on frame, along of the way to the next one as the renderer glides it: { x, y,
// seen } in map pixels, or null. A flyer's shadow is drawn first, on the ground well below it.
export function unitPlace(clip, frame, unit, along = 0) {
  const own = (d) => d.unit === unit && drawMode(d.modifier) !== MODE.SHADOW;
  const d = clip.frames?.at(frame)?.find(own);
  if (!d) return null;
  const to = along > 0 ? clip.frames.at(frame + 1)?.find((o) => own(o) && o.image === d.image) : null;
  return { x: to ? d.x + (to.x - d.x) * along : d.x, y: to ? d.y + (to.y - d.y) * along : d.y, seen: d.seen };
}

// calloutsAt is what is called out on frame, each with where its unit stands then ({ x, y }, map pixels).
export function calloutsAt(clip, frame, along = 0) {
  const live = calloutsIn(clip).filter((c) => frame >= c.frame && frame < c.until);
  if (!live.length) return [];
  const shown = [];
  for (const c of live) {
    const at = unitPlace(clip, frame, c.unit, along);
    if (at) shown.push({ ...c, ...at, age: (frame - c.frame) / (c.until - c.frame) });
  }
  return shown;
}

// An upgrade that lands while its units fight is announced this long, if the camera gets to the fight within
// LANDED_LATE of it.
export const LANDED_SHOWN = sec(3.5);
export const LANDED_LATE = sec(2);
// Shots in view over the seconds around it that make a fight: those of the smallest one the Observer goes to.
const FIGHT_SHOTS = 60;
const FIGHT_BEFORE = sec(2);
const FIGHT_AFTER = sec(1);
// Workers, Larvae, Eggs and Overlords gain armour too, but an upgrade is not about them.
const NOT_FIGHTING = new Set([7, 41, 64, 42, 35, 36]);
const FIRST_BUILDING = 106;

const inside = (p, view) => p.x >= view.x && p.x <= view.x + view.w && p.y >= view.y && p.y <= view.y + view.h;

// landedIn lists the upgrades and techs that finished shortly before frame and matter to units fighting in view
// ({ x, y, w, h }, map pixels) then: { key, owner, kind, name, level }.
export function landedIn(clip, frame, view) {
  const fresh = (clip?.upgrades || []).filter((u) => u.frame > 0 && frame >= u.frame && frame < u.frame + LANDED_LATE);
  if (!fresh.length) return [];
  let shots = 0;
  for (const h of clip.heat || []) {
    if (h.frame >= frame - FIGHT_BEFORE && h.frame <= frame + FIGHT_AFTER && inside(h, view)) shots += h.shots;
  }
  if (shots < FIGHT_SHOTS) return [];
  const track = trackAt(clip.tracks, frame);
  const here = new Set();
  for (const d of clip.frames.at(frame) || []) {
    if (!d.unit || !inside(d, view)) continue;
    const st = statOf(track, d.unit);
    if (st && st.type < FIRST_BUILDING && !NOT_FIGHTING.has(st.type)) here.add(`${st.owner}:${st.type}`);
  }
  const matters = (u) => [...here].some((k) => {
    const [owner, type] = k.split(':').map(Number);
    const wants = clip.typeUpgrades.get(type);
    return owner === u.owner && wants && ((u.kind === 'upgrade' && wants.levelled.includes(u.id)) || wants.perks.some((p) => p.kind === u.kind && p.id === u.id));
  });
  return fresh.filter(matters).map((u) => ({ key: `${u.owner}:${u.kind}:${u.id}:${u.level}`, owner: u.owner, kind: u.kind, name: workName(clip.workNames, u.kind, u.id), level: u.level }));
}
