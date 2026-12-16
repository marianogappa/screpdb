import { stepSubject, referenceBand } from './buildOrderColumns.js';
import { milestoneName, unitShortName } from './milestoneLanes.js';

export const YOU = '#b9c6da';
export const FOE = '#6f7682';
export const VERDICT = { in: '#22c55e', off: '#ef4444', none: '#8a93a3' };
const SUPPLY = new Set(['Supply Depot', 'Pylon', 'Overlord']);
const DEFENCE = new Set(['Bunker', 'Missile Turret', 'Photon Cannon', 'Creep Colony', 'Sunken Colony', 'Spore Colony', 'Shield Battery']);
const SAME_THING_SECONDS = 30;
// Opening ranges are only 4 to 7 seconds wide, so a miss this small is coloured but not worth a number.
export const NAMED_MISS_SECONDS = 5;

export const mmss = (seconds) => {
  const v = Math.max(0, Math.round(Number(seconds) || 0));
  return `${Math.floor(v / 60)}:${String(v % 60).padStart(2, '0')}`;
};

export const shortName = (name) => unitShortName(String(name || '')).replace(/^Terran (Siege Tank)/, '$1').replace('Siege Tank', 'Tank').replace('Command Center', 'CC').replace('Cybernetics Core', 'Core').replace('Supply Depot', 'Depot').replace('Engineering Bay', 'E-Bay').replace('Robotics Facility', 'Robo');

const stepName = (t, key, kind, subject) => milestoneName(t, key, kind, subject)
  .replace(/^1st /, '').replace(/^(Terran|Protoss|Zerg) (Vehicle|Infantry|Ground|Melee|Missile|Flyer|Ship|Air) /, '').replace('Spider Mines', 'Mines').replace('Tank Siege Mode', 'Siege Mode');

export const buildSteps = (t, group, milestones, reference) => {
  const opening = (group?.events || []).filter((e) => e.found).map((e) => {
    const band = referenceBand(e, reference);
    const subject = stepSubject(e);
    return { id: `bo-${e.key}`, opening: true, kind: 'building', subject, name: shortName(subject), second: Number(e.actual_second) || 0, build: Number(e.build_time_seconds) || 0, band };
  });
  const later = (milestones?.rows || []).filter((r) => r.reached).map((r) => {
    const range = reference === 'player' ? r.usual : r.pro;
    return {
      id: `ms-${r.key}`, opening: false, kind: r.kind, subject: r.subject, name: shortName(stepName(t, r.key, r.kind, r.subject)),
      second: r.second, build: Number(r.build_seconds) || 0, band: range ? { lo: range.low, hi: range.high, mid: range.mid } : null,
    };
  }).filter((m) => !opening.some((o) => o.subject === m.subject && Math.abs(o.second - m.second) < SAME_THING_SECONDS));
  return [...opening, ...later]
    .sort((a, b) => a.second - b.second)
    .map((s) => {
      const drift = s.band ? s.second - s.band.mid : null;
      const off = !s.band ? 0 : Math.max(0, s.second - s.band.hi) - Math.max(0, s.band.lo - s.second);
      return { ...s, drift, off, verdict: !s.band ? 'none' : off ? 'off' : 'in' };
    });
};

export const isExtra = (name, steps) => !steps.some((s) => s.subject === name && s.kind === 'building')
  && (DEFENCE.has(name) || !BUILDINGS.test(name));

export const clump = (items, gap = 18) => {
  const out = [];
  [...items].sort((a, b) => a.second - b.second).forEach((it) => {
    const last = out.find((o) => o.key === it.key && it.second - o.end <= gap);
    if (last) {
      last.count += it.count || 1;
      last.end = it.second;
      last.done = Math.max(last.done, it.done || it.second);
      last.cost += it.cost || 0;
    } else out.push({ ...it, end: it.second, done: it.done || it.second, count: it.count || 1, cost: it.cost || 0 });
  });
  return out;
};

export const storyOf = (raw, steps) => {
  if (!raw) return { extras: [], sightings: [], fights: [], slack: [], known: false };
  const extras = clump(raw.extras.filter(([, name]) => isExtra(name, steps)).map(([second, name, cost, done]) => ({ key: name, name, second, cost, done })));
  const sightings = raw.sightings.map(([second, name]) => ({ key: name, name, second }));
  const fights = [];
  raw.deaths.filter(([, name]) => name !== 'Spider Mine').forEach(([second, name, mine]) => {
    let f = fights[fights.length - 1];
    if (!f || second - f.end > 14) {
      f = { second, end: second, lost: [] };
      fights.push(f);
    }
    f.end = second;
    if (mine) f.lost.push({ key: name, name, second });
  });
  return { extras, sightings, fights, slack: slackNotes(raw), known: true, raw };
};

const slackNotes = (raw) => {
  const notes = raw.blocks.map(([from, to]) => ({ kind: 'supply', second: from, end: to, size: to - from }));
  const runs = (index, kind, sign, floor) => {
    let cur = null;
    raw.slack.forEach((s) => {
      const v = s[index] * sign;
      if (v < floor) { cur = null; return; }
      if (!cur) {
        cur = { kind, second: s[0], end: s[0], size: v };
        notes.push(cur);
      }
      cur.end = s[0];
      cur.size = Math.max(cur.size, v);
    });
  };
  runs(1, 'minerals', 1, 150);
  runs(2, 'gas', 1, 150);
  runs(3, 'workers', -1, 3);
  return notes.filter((n) => n.end - n.second >= 6).sort((a, b) => a.second - b.second);
};

const TOWN_HALLS = new Set(['Nexus', 'Command Center', 'Hatchery']);
const BUILDINGS = /Gate|Nexus|Forge|Factory|Barracks|Starport|Armory|Academy|Bay|Facility|Shop|Tower|Hatchery|Lair|Hive|Pool|Den|Spire|Chamber|Extractor|Refinery|Assimilator|Citadel|Stargate|Archives|Observatory|Tribunal|Core|Center/;
const REACTION_SECONDS = 60;
const SLIPPED_SECONDS = 8;
const HEAVY_LOSSES = 3;

const GROUND_THREATS = new Set(['Marine', 'Firebat', 'Vulture', 'Goliath', 'Siege Tank (Tank Mode)', 'Terran Siege Tank (Siege Mode)', 'Zealot', 'Dragoon', 'Dark Templar', 'Reaver', 'Archon', 'Zergling', 'Hydralisk', 'Lurker', 'Ultralisk']);
const AIR_THREATS = new Set(['Wraith', 'Battlecruiser', 'Scout', 'Corsair', 'Carrier', 'Mutalisk', 'Scourge', 'Guardian', 'Devourer', 'Valkyrie']);
const HITS_AIR_ONLY = new Set(['Corsair', 'Scourge', 'Valkyrie', 'Devourer', 'Missile Turret', 'Spore Colony']);
const HITS_BOTH = new Set(['Marine', 'Goliath', 'Ghost', 'Wraith', 'Battlecruiser', 'Bunker', 'Dragoon', 'Archon', 'Scout', 'Carrier', 'Photon Cannon', 'High Templar', 'Hydralisk', 'Mutalisk']);
const HITS_GROUND_ONLY = new Set(['Firebat', 'Vulture', 'Siege Tank (Tank Mode)', 'Zealot', 'Dark Templar', 'Reaver', 'Zergling', 'Lurker', 'Ultralisk', 'Guardian', 'Creep Colony', 'Sunken Colony', 'Shield Battery']);

// A sighting can only explain what was bought after it, soon enough to be an answer, and able to fight what was seen.
const answers = (bought, seen) => {
  const wait = bought.second - seen.second;
  if (wait <= 0 || wait > REACTION_SECONDS) return false;
  if (AIR_THREATS.has(seen.name)) return HITS_AIR_ONLY.has(bought.name) || HITS_BOTH.has(bought.name);
  return GROUND_THREATS.has(seen.name) && (HITS_GROUND_ONLY.has(bought.name) || HITS_BOTH.has(bought.name));
};

const costOf = (list) => list.reduce((n, i) => n + i.cost, 0);

const sightingBehind = (bought, sightings) => {
  const best = sightings.map((s) => ({ s, cost: costOf(bought.filter((b) => answers(b, s))) })).sort((a, b) => b.cost - a.cost || a.s.second - b.s.second)[0];
  return best && best.cost * 2 > costOf(bought) ? best.s : null;
};
const REASON_TYPES = 2;

// A supply block stops units only: buildings and research still go down, sooner if anything, with the minerals it frees.
const needsSupply = (step) => step.kind !== 'research' && !BUILDINGS.test(step.subject) && !DEFENCE.has(step.subject) && !SUPPLY.has(step.subject);

const BURST_SECONDS = 30;

// explain commits to one cause for a step that landed late. Only time lost since from counts:
// a step that is merely still behind has nothing new to explain.
const explain = (story, from, gained, step) => {
  if (!story.known || step.off <= 0 || gained < SLIPPED_SECONDS) return null;
  const inside = (list, since = from) => list.filter((i) => i.second >= since && i.second < step.second);
  const bought = inside(story.extras);
  const extras = clump(bought, Infinity).sort((a, b) => b.cost - a.cost).slice(0, REASON_TYPES);
  const deaths = inside(story.fights.flatMap((f) => f.lost));
  const losses = clump(deaths, Infinity).sort((a, b) => b.count - a.count).slice(0, REASON_TYPES);
  const shown = bought.filter((b) => extras.some((x) => x.name === b.name));
  const seen = sightingBehind(shown, inside(story.sightings, from - REACTION_SECONDS));
  const slack = inside(story.slack).filter((n) => n.kind !== 'supply' || needsSupply(step)).sort((a, b) => (b.end - b.second) - (a.end - a.second)).slice(0, 1);
  const bursts = (list, types, kind) => clump(list.filter((i) => types.some((x) => x.name === i.name)), BURST_SECONDS).map((e) => ({ ...e, kind, units: [e] }));
  const purchases = bursts(bought, extras, 'extra');
  const fights = clump(deaths.map((d) => ({ ...d, key: 'lost' })), BURST_SECONDS).map((f) => ({
    kind: 'lost', second: f.second, done: f.second, units: clump(deaths.filter((d) => d.second >= f.second && d.second <= f.end), Infinity).sort((p, q) => q.count - p.count).slice(0, REASON_TYPES),
  }));
  const lost = losses[0] && { kind: 'lost', unit: losses[0].name, events: fights };
  if (deaths.length >= HEAVY_LOSSES) return lost;
  if (seen) return { kind: 'saw', unit: seen.name, events: [{ kind: 'saw', second: seen.second, done: seen.second, units: [{ name: seen.name, count: 1 }] }, ...bursts(bought.filter((b) => answers(b, seen)), extras, 'extra')] };
  if (extras.length) return { kind: 'extra', unit: extras[0].name, events: purchases };
  if (slack.length) return { kind: slack[0].kind, events: slack.map((n) => ({ ...n, done: n.end })) };
  return lost || null;
};

// A step's delay builds up from the last step placed before it was due, which is not always its neighbour.
export const explainSteps = (steps, story) => steps.map((s, i) => {
  if (s.drift == null) return s;
  const anchor = steps.slice(0, i).reverse().find((p) => p.drift != null && p.second < s.band.mid) || { second: 0, drift: 0 };
  return { ...s, why: explain(story, anchor.second, s.drift - anchor.drift, s) };
});

export const variation = (steps, story) => {
  const opening = steps.filter((s) => s.opening);
  const last = opening[opening.length - 1];
  if (!last || !story.known) return null;
  return { extras: clump(story.extras.filter((e) => e.second < last.second), Infinity), before: last };
};

const doneOf = (s) => s.second + s.build;

// foeTimings keeps only the opponent timings that answer one of this player's: the counterpart each timing
// is paired with, and their bases matched one to one with this player's.
export const foeTimings = (steps, foeSteps, milestones) => {
  const bases = (list) => list.filter((s) => TOWN_HALLS.has(s.subject));
  const paired = (milestones?.rows || []).filter((r) => r.opponent?.reached).map((r) => {
    const o = r.opponent;
    const mine = steps.find((s) => s.id === `ms-${r.key}`) || steps.find((s) => s.subject === r.subject);
    return mine && { id: `foe-${r.key}`, answers: mine.id, kind: o.kind, subject: o.subject, name: shortName(unitShortName(o.subject)), second: o.second, build: Number(o.build_seconds) || 0 };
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
