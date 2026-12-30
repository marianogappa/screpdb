import { FRAME_MS, STAT_BYTES, statOf, trackAt } from './hdClip.js';

const sec = (s) => Math.round((s * 1000) / FRAME_MS);

// A group's count shows this long, once it has stood for COUNT_HOLD: quick clicks and deaths in a row are one change.
export const COUNT_SHOWN = sec(1);
export const COUNT_HOLD = sec(0.5);

// A group is engaging while someone it could be fighting gets hurt this near to it: a Carrier's Interceptors reach as far.
const REACH = 320;
// A count that changes shows while the last blow is this recent, and a fight after a longer lull than NEW_FIGHT is
// another one: Mutalisks fly out and back in between hits.
export const ENGAGED = sec(3);
export const NEW_FIGHT = sec(10);

const FEWEST = 3;
// Unit types counted in the air, and the fewest worth a count when it is not FEWEST.
const AIR = new Map([
  [8, FEWEST], // Wraith
  [43, FEWEST], // Mutalisk
  [58, FEWEST], // Valkyrie
  [60, FEWEST], // Corsair
  [70, FEWEST], // Scout
  [72, 2], // Carrier
]);

const inside = (p, view) => p.x >= view.x && p.x <= view.x + view.w && p.y >= view.y && p.y <= view.y + view.h;

// airUnitsOf is the air type most of units are, with those of it, or null when too few to count.
function airUnitsOf(units, slot, track) {
  const byType = new Map();
  for (const unit of units) {
    const stat = statOf(track, unit);
    if (stat && stat.owner === slot && AIR.has(stat.type)) byType.set(stat.type, [...(byType.get(stat.type) || []), unit]);
  }
  let best = null;
  for (const [type, of] of byType) {
    if (of.length >= AIR.get(type) && of.length > (best?.units.length || 0)) best = { type, units: of };
  }
  return best;
}

// livesIn is what every unit of a sample has left and has killed, by unit.
function livesIn(track) {
  const v = track?.stats;
  const lives = new Map();
  for (let o = 0; v && o + STAT_BYTES <= v.byteLength; o += STAT_BYTES) {
    lives.set(v.getUint16(o, true), {
      type: v.getUint16(o + 2, true),
      owner: v.getUint8(o + 4),
      left: v.getUint16(o + 6, true) + v.getUint16(o + 8, true),
      kills: v.getUint16(o + 14, true),
    });
  }
  return lives;
}

// isEngaging is whether units, slot's, hurt someone or got hurt between two samples (was, lives), as drawn now.
function isEngaging(units, slot, was, lives, drawn) {
  const spots = units.map((u) => drawn.get(u)).filter(Boolean);
  const near = (d) => d && spots.some((p) => Math.hypot(p.x - d.x, p.y - d.y) <= REACH);
  const same = (u) => (was.get(u)?.type === lives.get(u)?.type && was.get(u)?.owner === lives.get(u)?.owner ? was.get(u) : null);
  if (units.some((u) => same(u) && lives.get(u).kills > same(u).kills)) return true;
  const hit = units.some((u) => same(u) && lives.get(u).left < same(u).left);
  for (const [unit, l] of lives) {
    if (l.owner === slot || l.owner >= 8 || !(hit || (same(unit) && l.left < same(unit).left))) continue;
    if (near(drawn.get(unit))) return true;
  }
  return false;
}

// createAirGroups follows the groups of air units the players select, by hand or by hotkey, and says when to show
// how many there are: once as a group engages in view, and again only once its count changes while it still does. A
// group stays known while its player selects something else. Its at must be asked every frame the game plays.
export function createAirGroups() {
  let groups = [];
  let last = -1;
  let ids = 0;
  let pruned = null;
  let sampled = null;
  let lives = null;

  const select = (slot, picked, now) => {
    const mine = groups.filter((g) => g.slot === slot && g.type === picked.type);
    const shared = (g) => picked.units.filter((u) => g.units.includes(u)).length;
    const was = mine.reduce((best, g) => (shared(g) > (best ? shared(best) : 0) ? g : best), null);
    const kept = was ? shared(was) : 0;
    // A few picked out of a group, to pull back a hurt one or split off, leave the group as it was.
    if (was && kept === picked.units.length && kept < was.units.length / 2) return;
    const same = was && kept >= Math.min(was.units.length, picked.units.length) / 2 ? was : null;
    for (const g of mine) if (g !== same) g.units = g.units.filter((u) => !picked.units.includes(u));
    if (same) same.units = picked.units;
    else groups.push({ id: (ids += 1), slot, type: picked.type, units: picked.units, count: 0, since: now, shown: 0, until: -1, lift: 0, fought: -Infinity });
  };

  return {
    // at is what to show on frame of clip through view: { key, slot, name, count, x, y, age }, map pixels. wholeMap is
    // whether the clip tells of units everywhere, not only near its fight.
    at(clip, frame, view, fogMask = 0, wholeMap = true) {
      const now = clip.from + frame;
      if (now < last || now - last > COUNT_SHOWN) {
        groups = [];
        last = -1;
        sampled = null;
        lives = null;
      }
      const track = trackAt(clip.tracks, frame);
      for (const s of clip.selections || []) {
        if (s.frame > frame) break;
        if (clip.from + s.frame <= last) continue;
        if (!wholeMap && s.units.some((u) => !statOf(track, u))) continue;
        const picked = airUnitsOf(s.units, s.owner, track);
        if (picked) select(s.owner, picked, now);
      }
      last = now;
      if (!groups.length || !view) {
        sampled = null;
        lives = null;
        return [];
      }
      if (track && wholeMap && track !== pruned) {
        pruned = track;
        for (const g of groups) {
          g.units = g.units.filter((u) => {
            const stat = statOf(track, u);
            return stat && stat.type === g.type && stat.owner === g.slot;
          });
        }
      }
      groups = groups.filter((g) => g.units.length >= AIR.get(g.type));
      const drawn = new Map();
      for (const d of clip.frames.at(frame) || []) {
        if (d.unit) drawn.set(d.unit, d);
      }
      if (track && track !== sampled) {
        sampled = track;
        const was = lives;
        lives = livesIn(track);
        for (const g of was ? groups : []) {
          if (!isEngaging(g.units, g.slot, was, lives, drawn)) continue;
          if (now - g.fought > NEW_FIGHT) g.shown = 0;
          g.fought = now;
        }
      }
      const out = [];
      for (const g of groups) {
        if (g.count !== g.units.length) {
          g.count = g.units.length;
          g.since = now;
        }
        const seen = g.units.map((u) => drawn.get(u)).filter((d) => d && inside(d, view) && (!fogMask || d.seen & fogMask));
        if (seen.length < g.count / 2) {
          g.until = -1;
          continue;
        }
        const x = seen.reduce((sum, d) => sum + d.x, 0) / seen.length;
        const y = seen.reduce((sum, d) => sum + d.y, 0) / seen.length;
        if (g.count !== g.shown && now - g.fought <= ENGAGED && now - g.since >= COUNT_HOLD) {
          g.shown = g.count;
          g.until = now + COUNT_SHOWN;
          g.lift = y - Math.min(...seen.map((d) => d.y));
        }
        if (now >= g.until) continue;
        out.push({ key: `group:${g.id}`, slot: g.slot, name: clip.unitTypes.get(g.type)?.name || '', count: g.shown, x, y: y - g.lift, age: 1 - (g.until - now) / COUNT_SHOWN });
      }
      return out;
    },
  };
}
