import { matchPlacements, stepSubject, referenceBand } from './buildOrderColumns.js';
import { milestoneName, unitShortName } from './milestoneLanes.js';
import { slugKey } from './i18n.js';

export const YOU = '#b9c6da';
export const FOE = '#6f7682';
export const VERDICT = { in: '#22c55e', off: '#ef4444', none: '#8a93a3' };
const SAME_THING_SECONDS = 30;
// Opening ranges are only 4 to 7 seconds wide, so a miss this small is coloured but not worth a number.
export const NAMED_MISS_SECONDS = 5;

export const mmss = (seconds) => {
  const v = Math.max(0, Math.round(Number(seconds) || 0));
  return `${Math.floor(v / 60)}:${String(v % 60).padStart(2, '0')}`;
};

export const shortName = (name) => unitShortName(String(name || '')).replace(/^Terran (Siege Tank)/, '$1').replace('Siege Tank', 'Tank').replace('Command Center', 'CC').replace('Cybernetics Core', 'Core').replace('Supply Depot', 'Depot').replace('Engineering Bay', 'E-Bay').replace('Robotics Facility', 'Robo');

export const unitName = (t, name) => shortName(t.server(`server.name.${slugKey(name)}`, String(name || '')));

const stepName = (t, key, kind, subject) => milestoneName(t, key, kind, subject)
  .replace(/^1st /, '').replace(/^(Terran|Protoss|Zerg) (Vehicle|Infantry|Ground|Melee|Missile|Flyer|Ship|Air) /, '').replace('Spider Mines', 'Mines').replace('Tank Siege Mode', 'Siege Mode');

// realTimes is when a thing really went down and how long it took, by the engine. Ranges were measured on orders,
// so they move by the lag between the two.
const realTimes = (e, ordered, usualBuild) => {
  const second = e.placed_second || ordered;
  return { second, lag: second - ordered, build: e.done_second ? e.done_second - second : Number(usualBuild) || 0 };
};
const moveBand = (band, seconds) => band && { ...band, lo: band.lo + seconds, hi: band.hi + seconds, mid: band.mid + seconds };

const bandOf = (own) => ({ lo: own.low, hi: own.high, mid: own.mid });

const REPEATED_SHARE = 0.5;
const aboutOf = (e) => e.kind + (e.name || '');
const weightOf = (e) => (e.units ? e.units.reduce((n, u) => n + u.count, 0) : Math.max(1, e.end - e.second));
const sharedOf = (e, told) => {
  if (e.units) return told.units && told.second === e.second ? weightOf(e) : 0;
  return Math.max(0, Math.min(e.end, told.end) - Math.max(e.second, told.second));
};

// explainOnce keeps a reason on the first step it delayed. Steps held up by the same thing, or by a building whose
// own delay already has a reason, keep only their seconds.
const explainOnce = (steps) => {
  const told = [];
  const explained = [];
  const silent = new Set();
  [...steps].sort((a, b) => doneOf(a) - doneOf(b)).filter((s) => s.why && s.off >= NAMED_MISS_SECONDS).forEach((s) => {
    const knockOn = (e) => e.kind === 'building' && explained.some((o) => o.subject === e.name && o.off >= s.off * REPEATED_SHARE);
    const repeated = (e) => (knockOn(e) ? weightOf(e) : Math.max(0, ...told.filter((o) => aboutOf(o) === aboutOf(e)).map((o) => sharedOf(e, o))));
    const { events } = s.why;
    const sum = (f) => events.reduce((n, e) => n + f(e), 0);
    if (events.length && sum(repeated) >= sum(weightOf) * REPEATED_SHARE) silent.add(s.id);
    else told.push(...events);
    explained.push(s);
  });
  return steps.map((s) => (silent.has(s.id) ? { ...s, why: null } : s));
};

// A plan's Hatcheries are counted from the second, so the opening's Hatcheries are its first ones.
const hatcheryNth = (m) => Number(String(m.id).match(/^ms-hatchery:(\d+)$/)?.[1]) || 0;

// buildSteps is every item on the timeline. The server sends a range of its own for this very game, and the reason an
// item came late, once the engine has played the game through; until then the fixed range stands.
export const buildSteps = (t, group, milestones, reference) => {
  const pro = reference === 'pro';
  const opening = (group?.events || []).filter((e) => e.found).map((e) => {
    const own = e.timing || {};
    const real = realTimes(e, Number(e.actual_second) || 0, e.build_time_seconds);
    const subject = stepSubject(e);
    const kind = e.research ? 'research' : 'building';
    return {
      id: `bo-${e.key}`, opening: true, kind, subject, name: e.research ? shortName(stepName(t, e.key, kind, subject)) : unitName(t, subject), second: own.start ?? real.second, build: real.build,
      band: pro && own.no_range ? null : pro && own.mid ? bandOf(own) : moveBand(referenceBand(e, reference), real.lag),
      moved: (pro && own.moved) || [], why: pro ? own.why : own.usual_why,
    };
  });
  const afterwards = (milestones?.rows || []).filter((r) => r.reached).map((r) => {
    const own = group?.later?.[r.key] || {};
    const real = realTimes(r, r.second, r.build_seconds);
    const range = pro ? r.pro : r.usual;
    return {
      id: `ms-${r.key}`, opening: false, kind: r.kind, subject: r.subject, name: shortName(stepName(t, r.key, r.kind, r.subject)), second: own.start ?? real.second, build: real.build,
      band: pro && own.no_range ? null : pro && own.mid ? bandOf(own) : range ? moveBand(bandOf(range), real.lag + ((pro && own.shift) || 0)) : null,
      why: pro ? own.why : own.usual_why,
    };
  }).filter((m) => (hatcheryNth(m) ? hatcheryNth(m) > 1 + opening.filter((o) => o.subject === 'Hatchery').length
    : !opening.some((o) => o.subject === m.subject && Math.abs(o.second - m.second) < SAME_THING_SECONDS)));
  return explainOnce([...opening, ...afterwards]
    .sort((a, b) => a.second - b.second)
    .map((s) => {
      const off = !s.band ? 0 : Math.max(0, s.second - s.band.hi) - Math.max(0, s.band.lo - s.second);
      return { ...s, off, why: off > 0 ? s.why || null : null, verdict: !s.band ? 'none' : off ? 'off' : 'in' };
    }));
};

export const clump = (items, gap = 18) => {
  const out = [];
  [...items].sort((a, b) => a.second - b.second).forEach((it) => {
    const last = out.find((o) => o.key === it.key && it.second - o.end <= gap);
    if (last) {
      last.count += it.count || 1;
      last.end = it.second;
      last.done = Math.max(last.done, it.done || it.second);
    } else out.push({ ...it, end: it.second, done: it.done || it.second, count: it.count || 1 });
  });
  return out;
};

const TOWN_HALLS = new Set(['Nexus', 'Command Center', 'Hatchery']);
// variation lists only what moved the range of the last opening step, so nothing here is also a reason for being late.
export const variation = (steps) => {
  const opening = steps.filter((s) => s.opening);
  const last = opening[opening.length - 1];
  return last?.moved?.length ? { extras: last.moved, before: last } : null;
};

export const doneOf = (s) => s.second + s.build;

// foeTimings keeps only the opponent timings that answer one of this player's: the counterpart each timing
// is paired with, and their bases matched one to one with this player's.
export const foeTimings = (t, steps, foeSteps, milestones) => {
  const bases = (list) => list.filter((s) => TOWN_HALLS.has(s.subject));
  const paired = (milestones?.rows || []).filter((r) => r.opponent?.reached).map((r) => {
    const o = r.opponent;
    const mine = steps.find((s) => s.id === `ms-${r.key}`) || steps.find((s) => s.subject === r.subject);
    const real = realTimes(o, o.second, o.build_seconds);
    return mine && { id: `foe-${r.key}`, answers: mine.id, kind: o.kind, subject: o.subject, name: unitName(t, o.subject), second: real.second, build: real.build };
  });
  const theirBases = bases(foeSteps);
  return [
    ...paired,
    ...bases(steps).map((mine, i) => theirBases[i] && { ...theirBases[i], id: `foe-base-${i}`, answers: mine.id, band: null }),
  ].filter(Boolean).filter((s, i, all) => all.findIndex((o) => o.answers === s.answers) === i).sort((p, q) => doneOf(p) - doneOf(q));
};

export const packRows = (items, spanOf) => {
  const ends = [];
  return items.map((it) => {
    const [from, to] = spanOf(it);
    let row = ends.findIndex((e) => e <= from);
    if (row < 0) row = ends.length;
    ends[row] = to;
    return { ...it, row };
  });
};

// elasticScale keeps time running left to right but never lets two marks of one lane touch.
export const elasticScale = (lanes, end, width, ticks) => {
  const gapScaleFits = (k) => {
    const build = (s) => {
      const lastOf = lanes.map(() => null);
      const pts = [[0, 0]];
      const events = lanes.flatMap((l, i) => l.seconds.filter((x) => x <= end).map((x) => ({ x, i }))).concat(ticks.map((x) => ({ x, i: -1 })), [{ x: end, i: -1 }]).sort((p, q) => p.x - q.x);
      events.forEach(({ x, i }) => {
        const [px, py] = pts[pts.length - 1];
        let y = py + (x - px) * s;
        if (i >= 0) {
          if (lastOf[i] != null) y = Math.max(y, lastOf[i] + lanes[i].gap * k);
          else y = Math.max(y, (lanes[i].gap * k) / 2);
          lastOf[i] = y;
        }
        if (x === px) pts[pts.length - 1] = [x, Math.max(py, y)];
        else pts.push([x, y]);
      });
      return pts;
    };
    if (build(0)[build(0).length - 1][1] > width) return null;
    let lo = 0;
    let hi = width / Math.max(1, end);
    for (let n = 0; n < 40; n += 1) {
      const mid = (lo + hi) / 2;
      const p = build(mid);
      if (p[p.length - 1][1] > width) hi = mid;
      else lo = mid;
    }
    return build(lo);
  };
  let pts = null;
  for (let k = 1; k > 0.2 && !pts; k -= 0.1) pts = gapScaleFits(k);
  pts = pts || [[0, 0], [end, width]];
  return (second) => {
    const x = Math.max(0, Math.min(end, second));
    for (let i = 1; i < pts.length; i += 1) {
      if (x <= pts[i][0]) {
        const [x0, y0] = pts[i - 1];
        const [x1, y1] = pts[i];
        return y0 + ((x - x0) / Math.max(0.001, x1 - x0)) * (y1 - y0);
      }
    }
    return pts[pts.length - 1][1];
  };
};

// placedSteps finds where each opening building stood. The map shows the timeline's own times, so the two never disagree.
export const placedSteps = (steps, buildings) => {
  const opening = steps.filter((s) => s.opening);
  const at = matchPlacements(opening.map((s) => ({ found: true, subject: s.subject, actual_second: s.second })), buildings);
  return opening.map((s, i) => ({ ...s, building: buildings[at[i]] })).filter((s) => s.building);
};

// fixedFrame widens a crop to one aspect ratio, sliding it back inside the map, so the map panel never changes shape.
export const fixedFrame = (crop, aspect, mapWidth, mapHeight) => {
  if (!crop) return null;
  let w = Math.max(crop.w, crop.h * aspect, 1400);
  let h = w / aspect;
  if (w > mapWidth) { w = mapWidth; h = w / aspect; }
  if (h > mapHeight) { h = mapHeight; w = h * aspect; }
  const clamp = (v, hi) => Math.max(0, Math.min(hi, v));
  return { x: clamp(crop.x + crop.w / 2 - w / 2, mapWidth - w), y: clamp(crop.y + crop.h / 2 - h / 2, mapHeight - h), w, h };
};
