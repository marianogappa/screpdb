import { FRAME_MS, statOf, worksIn } from './hdClip.js';

const sec = (s) => Math.round((s * 1000) / FRAME_MS);

// How long the viewer shows a notice.
export const NOTICE_SHOWN = sec(4);
// A field or a gas building whose amount changed this close to a moment was being mined then: a lone worker on a
// far geyser brings its load about every 10 seconds.
const MINED_WITHIN = sec(15);
const MINERAL_FIELDS = new Set([176, 177, 178]);
// Refinery, Extractor, Assimilator.
const GAS_BUILDINGS = new Set([110, 149, 157]);
// Command Center, Nexus, Hatchery: each only once it is built. A Lair or a Hive was a Hatchery already.
const NEW_HALLS = new Set([106, 154, 131]);
const MORPHED_HALLS = new Set([132, 133]);
// A town hall mines the minerals this close to it, and two this close to each other mine the same ones.
const HALL_REACH = 320;
const SAME_BASE = 384;

const far = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

// launchesIn are a clip's "Nuclear launch detected" moments, which every player is told of.
export const launchesIn = (clip) => (clip.sounds || []).filter((s) => s.launch).map((s) => ({ kind: 'nuke', key: `nuke:${clip.from + s.frame}`, at: clip.from + s.frame }));

// createDepletions says when a player's geyser or a whole base's minerals run out: in(clip), for clips of the whole
// map, lists { kind: 'gas' | 'minerals', key, at (game frame), owner (slot), left }, left being how many other gas
// buildings or bases that player is mining then. A clip that follows the last one goes on from its samples.
export function createDepletions() {
  let clipFor = null;
  let found = [];
  let samples = [];

  const sampleOf = (clip, track) => {
    const amounts = new Map();
    for (const w of worksIn(track)) if (w.kind === 'resources') amounts.set(w.unit, w.done);
    return { clip, track, amounts, at: clip.from + track.frame };
  };
  const minedAt = (unit, at) => {
    let amount = null;
    for (const s of samples) {
      if (Math.abs(s.at - at) > MINED_WITHIN || !s.amounts.has(unit)) continue;
      if (amount != null && s.amounts.get(unit) !== amount) return true;
      amount = s.amounts.get(unit);
    }
    return false;
  };
  const gasLeft = (now, owner) => [...now.amounts].filter(([unit, amount]) => {
    const st = amount > 0 && statOf(now.track, unit);
    return st && st.owner === owner && GAS_BUILDINGS.has(st.type) && minedAt(unit, now.at);
  }).length;

  // basesAt groups the town halls of a sample into bases, each with the mineral fields nearest to it.
  const basesAt = (sample) => {
    const going = new Set(worksIn(sample.track).filter((w) => w.kind === 'build').map((w) => w.unit));
    const bases = [];
    const fields = [];
    const placed = new Set();
    for (const d of sample.clip.frames.at(sample.track.frame) || []) {
      if (!d.unit || placed.has(d.unit)) continue;
      placed.add(d.unit);
      const st = statOf(sample.track, d.unit);
      if (!st) continue;
      const spot = { unit: d.unit, x: d.x, y: d.y };
      if (MINERAL_FIELDS.has(st.type) && sample.amounts.get(d.unit) > 0) fields.push(spot);
      if (st.owner >= 8 || !(MORPHED_HALLS.has(st.type) || (NEW_HALLS.has(st.type) && !going.has(d.unit)))) continue;
      const same = bases.filter((b) => b.owner === st.owner && b.halls.some((h) => far(h, spot) <= SAME_BASE));
      const base = { owner: st.owner, halls: [spot, ...same.flatMap((b) => b.halls)], fields: [] };
      bases.splice(0, bases.length, ...bases.filter((b) => !same.includes(b)), base);
    }
    for (const f of fields) {
      let nearest = null;
      let gap = HALL_REACH;
      for (const b of bases) {
        const d = Math.min(...b.halls.map((h) => far(h, f)));
        if (d <= gap) {
          nearest = b;
          gap = d;
        }
      }
      nearest?.fields.push(f);
    }
    return bases;
  };
  const minedOut = (was, now, gone) => {
    const bases = basesAt(was);
    return bases.filter((b) => b.fields.length && b.fields.every((f) => gone.has(f.unit))).map((b) => ({
      kind: 'minerals',
      key: `minerals:${b.fields[0].unit}:${now.at}`,
      at: now.at,
      owner: b.owner,
      left: bases.filter((o) => o !== b && o.owner === b.owner && o.fields.some((f) => !gone.has(f.unit) && minedAt(f.unit, now.at))).length,
    }));
  };

  return {
    in(clip) {
      if (clip === clipFor) return found;
      const last = samples[samples.length - 1];
      const follows = clipFor && clip.from > clipFor.from && clip.from <= clipFor.from + clipFor.frames.length;
      samples = follows ? samples.filter((s) => s.at < clip.from && last.at - s.at <= MINED_WITHIN) : [];
      const first = Math.max(1, samples.length);
      samples.push(...(clip.tracks || []).map((track) => sampleOf(clip, track)));
      clipFor = clip;
      found = [];
      for (let i = first; i < samples.length; i += 1) {
        const was = samples[i - 1];
        const now = samples[i];
        const gone = new Set();
        for (const [unit, amount] of was.amounts) {
          if (!(amount > 0) || now.amounts.get(unit) > 0) continue;
          const type = statOf(was.track, unit)?.type;
          if (MINERAL_FIELDS.has(type)) gone.add(unit);
          if (!GAS_BUILDINGS.has(type) || !now.amounts.has(unit)) continue;
          const st = statOf(now.track, unit);
          if (st?.type === type && st.owner < 8) found.push({ kind: 'gas', key: `gas:${unit}:${now.at}`, at: now.at, owner: st.owner, left: gasLeft(now, st.owner) });
        }
        if (gone.size) found.push(...minedOut(was, now, gone));
      }
      return found;
    },
  };
}

// noticeText is what a notice says, in the reader's language; name is its player's.
export function noticeText(t, n, name) {
  if (n.kind === 'nuke') return t('viewer.nukeDetected');
  return t(`viewer.${n.kind === 'gas' ? 'gasOut' : 'mineralsOut'}${n.left ? '' : 'Last'}`, { name, count: n.left });
}
