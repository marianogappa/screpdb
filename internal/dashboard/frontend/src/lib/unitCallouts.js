import { FRAME_MS, statOf, workName, workOf, worksIn } from './hdClip.js';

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

// calloutsAt is what is called out on frame, each with where its unit stands then ({ x, y }, map pixels).
export function calloutsAt(clip, frame) {
  const live = calloutsIn(clip).filter((c) => frame >= c.frame && frame < c.until);
  if (!live.length) return [];
  const draws = clip.frames?.[frame] || [];
  const shown = [];
  for (const c of live) {
    const d = draws.find((x) => x.unit === c.unit);
    if (d) shown.push({ ...c, x: d.x, y: d.y, seen: d.seen, age: (frame - c.frame) / (c.until - c.frame) });
  }
  return shown;
}
