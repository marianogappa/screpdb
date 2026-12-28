// What a PvZ broadcast watches before the big fights: Zerglings on a scout, at the wall, or looking for a way past
// it; Zealots among the Drones; a Corsair hunting Overlords and the Scourge after it; Mutalisks picking at Probes;
// and armies gathering and setting off. Units are { unit, type, owner, x, y }, in map pixels.

const T = { ZERGLING: 37, HYDRALISK: 38, DRONE: 41, OVERLORD: 42, MUTALISK: 43, SCOURGE: 47, CORSAIR: 60, PROBE: 64, ZEALOT: 65 };
const HATCHERIES = new Set([131, 132, 133]);
const HALLS = new Set([...HATCHERIES, 154]);
const FIRST_BUILDING = 106;
const BUILDING = (u) => u.type >= FIRST_BUILDING;
const is = (...types) => (u) => types.includes(u.type);

const FPS = 1000 / 42;
const sec = (s) => Math.round(s * FPS);
const SQUAD = 350;
// This far from its own town halls a worker is scouting, and an army is out on the map.
const AWAY = 900;

// What a player just got, watched on the units themselves: Zealots as their speed finishes, or a first Corsair or
// Scourge, which goes before everything else here as it only comes out once.
const NEWS = { upgrade: { rank: 4, watched: sec(6) }, unit: { rank: 6, watched: sec(8) } };

// Each scene: units of type, at least min of them together, within reach of an enemy that near() matches; with no
// near(), out on the map. The higher rank is watched first.
const SCENES = [
  { name: 'hunt', type: T.CORSAIR, near: is(T.OVERLORD, T.SCOURGE, T.MUTALISK), reach: 300, min: 1, rank: 5 },
  { name: 'chase', type: T.SCOURGE, near: is(T.CORSAIR), reach: 500, min: 1, rank: 5 },
  { name: 'harass', type: T.MUTALISK, near: (u) => u.type === T.PROBE || BUILDING(u), reach: 450, min: 3, rank: 5 },
  { name: 'drones', type: T.ZEALOT, near: is(T.DRONE), reach: 300, min: 1, rank: 4 },
  { name: 'duel', type: T.ZEALOT, near: is(T.ZERGLING), reach: 200, min: 1, rank: 4 },
  { name: 'scout', type: T.ZERGLING, near: (u, away) => u.type === T.PROBE && away(u), reach: 350, min: 1, rank: 4 },
  { name: 'wall', type: T.ZERGLING, near: (u) => u.type === T.PROBE || BUILDING(u), reach: 500, min: 4, rank: 3 },
  { name: 'raid', type: T.ZEALOT, near: BUILDING, reach: 500, min: 2, rank: 3 },
  { name: 'bust', type: T.HYDRALISK, near: BUILDING, reach: 700, min: 6, rank: 3 },
  { name: 'out', type: T.ZEALOT, min: 4, rank: 2 },
  { name: 'out', type: T.HYDRALISK, min: 6, rank: 2 },
];
export const ACTION_RANK = 4;
// The highest rank a scene has without news.
export const TOP_SCENE = 5;
// A scene is watched this long, then left alone a while, so a squad camping outside a wall does not hold the camera.
const HOLD = { action: sec(10), threat: sec(8) };
const REST = { action: sec(6), threat: sec(15) };
// A scene that breaks off for less than this is still the same one.
const GAP = sec(2);
const LEAN = 0.4;
const PAD = 280;
const WIDEST = 1150;

// An army gathering at home, and each Hatchery once there are enough to say what is coming, shown this often.
const GATHERING = [{ type: T.ZEALOT, min: 5 }, { type: T.HYDRALISK, min: 6 }];
const GATHERING_AGAIN = sec(40);
const HATCHERY_AGAIN = sec(90);
const HATCHERIES_FROM = sec(240);
const HATCHERIES_MIN = 3;

const gap = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);
const middle = (units) => ({ x: units.reduce((s, u) => s + u.x, 0) / units.length, y: units.reduce((s, u) => s + u.y, 0) / units.length });
const nearest = (units, p) => units.reduce((m, u) => (!m || gap(u, p) < gap(m, p) ? u : m), null);

// squadOf is the largest group of units standing together, each within SQUAD of one of them.
const squadOf = (units) => units.reduce((best, u) => {
  const group = units.filter((o) => gap(o, u) <= SQUAD);
  return group.length > best.length ? group : best;
}, []);

const awayFromHome = (units) => {
  const halls = units.filter((u) => HALLS.has(u.type));
  return (u) => halls.every((h) => h.owner !== u.owner || gap(h, u) > AWAY);
};

// isPvz is whether two slots' units are one Protoss's and one Zerg's.
export const isPvz = (units, slots) => {
  if (slots.length !== 2) return false;
  const zerg = slots.filter((s) => units.some((u) => u.owner === s && (u.type === T.DRONE || HATCHERIES.has(u.type))));
  const toss = slots.filter((s) => units.some((u) => u.owner === s && (u.type === T.PROBE || u.type === 154)));
  return zerg.length === 1 && toss.length === 1 && zerg[0] !== toss[0];
};

// scenesOf lists the scenes going on among units, the most worth watching first.
export function scenesOf(units, narrowest) {
  const away = awayFromHome(units);
  const out = [];
  SCENES.forEach((s) => {
    const mine = units.filter((u) => u.type === s.type);
    if (mine.length < s.min) return;
    const targets = s.near ? units.filter((u) => u.owner !== mine[0].owner && s.near(u, away)) : [];
    const squad = squadOf(mine.filter((u) => (s.near ? targets.some((o) => gap(o, u) <= s.reach) : away(u))));
    if (squad.length < s.min) return;
    const at = middle(squad);
    const target = nearest(targets, at);
    const spread = Math.max(...squad.map((u) => Math.max(Math.abs(u.x - at.x) * 2, Math.abs(u.y - at.y) * (8 / 3))));
    out.push({
      id: `${s.name}:${s.type}`,
      rank: s.rank,
      slot: squad[0].owner,
      pick: nearest(squad, at).unit,
      x: target ? at.x + (target.x - at.x) * LEAN : at.x,
      y: target ? at.y + (target.y - at.y) * LEAN : at.y,
      w: Math.min(WIDEST, Math.max(narrowest, spread + 2 * PAD)),
    });
  });
  return out.sort((a, b) => b.rank - a.rank);
}

// newsScene is the units of the latest news, wherever the most of them stand: null once it is old, or before any
// of them is out. News is { frame, slot, type, kind }.
export const newsScene = (units, now, news, narrowest) => {
  const n = news.findLast((x) => now >= x.frame && now < x.frame + NEWS[x.kind].watched);
  const squad = n ? squadOf(units.filter((u) => u.owner === n.slot && u.type === n.type)) : [];
  if (!squad.length) return null;
  const at = middle(squad);
  return { ...at, id: `news:${n.type}`, rank: NEWS[n.kind].rank, slot: n.slot, pick: nearest(squad, at).unit, w: narrowest };
};

// createPvzWatch keeps what has been shown: sceneAt(units, now, news) is the scene to watch at a game frame, or null, and
// spotAt(units, slot, now) something of slot's to look at between scenes.
export function createPvzWatch(narrowest) {
  let on = null;
  const resting = new Map();
  const shown = new Map();
  const lengthOf = (table, rank) => (rank >= ACTION_RANK ? table.action : table.threat);
  const leave = (now) => {
    if (on) resting.set(on.id, now + lengthOf(REST, on.rank));
    on = null;
  };
  const sceneAt = (units, now, news = []) => {
    if (on && now - on.last > GAP) on = null;
    if (on && now - on.since >= lengthOf(HOLD, on.rank)) leave(now);
    const scenes = [...scenesOf(units, narrowest), newsScene(units, now, news, narrowest)].filter(Boolean).sort((a, b) => b.rank - a.rank).filter((s) => now >= (resting.get(s.id) ?? 0));
    const same = on && scenes.find((s) => s.id === on.id);
    const best = same && scenes[0].rank <= same.rank ? same : scenes[0];
    if (!best) return null;
    if (on?.id !== best.id) on = { id: best.id, rank: best.rank, since: now };
    on.last = now;
    return { ...best, id: `${best.id}:${on.since}` };
  };
  const due = (key, now, again) => now - (shown.get(key) ?? -Infinity) >= again;
  const spotAt = (units, slot, now) => {
    const mine = units.filter((u) => u.owner === slot);
    for (const g of GATHERING) {
      const squad = squadOf(mine.filter((u) => u.type === g.type));
      const key = `${slot}:${g.type}`;
      if (squad.length < g.min || !due(key, now, GATHERING_AGAIN)) continue;
      shown.set(key, now);
      const at = middle(squad);
      return { ...at, unit: nearest(squad, at).unit };
    }
    const hatcheries = mine.filter((u) => HATCHERIES.has(u.type));
    if (now < HATCHERIES_FROM || hatcheries.length < HATCHERIES_MIN) return null;
    const next = hatcheries.find((u) => due(`hall:${u.unit}`, now, HATCHERY_AGAIN));
    if (!next) return null;
    shown.set(`hall:${next.unit}`, now);
    return { x: next.x, y: next.y, unit: next.unit };
  };
  return { sceneAt, spotAt };
}
