// What a ZvZ broadcast watches between fights: squads face to face, Zerglings and Mutalisks on the move, each Spire as it goes up and as
// it finishes, for whose is up first decides the game, and the first Mutalisks in their eggs. Units are
// { unit, type, owner, x, y, dx, dy }, in map pixels, dx and dy being how far they get in a second.

import { newsScene } from './pvzScenes.js';

const T = { EGG: 36, ZERGLING: 37, DRONE: 41, MUTALISK: 43, SPIRE: 141 };
const FIGHTERS = new Set([T.ZERGLING, 38, T.MUTALISK, 47]);
const HATCHERIES = new Set([131, 132, 133]);
const FPS = 1000 / 42;
const sec = (s) => Math.round(s * FPS);

// A Spire finishing cuts in on anything but a fight; one going up and eggs hatching come before squads, those face to
// face before those on the move.
const RANK = { finishing: 6, event: 5, faceOff: 4, squad: 3 };
const STARTED = { until: 0.25, watched: sec(5) };
const FINISHING = { from: 0.91, after: sec(1) };
const BEHIND = { watched: sec(5) };
// The first eggs are watched once the rest of the batch has had time to join them.
const HATCHING = { after: sec(1.5), watched: sec(5) };
// A fight that breaks in before a thing was watched this long leaves it still to show.
const WATCHED_ENOUGH = sec(3);
const BROKEN_OFF = sec(2);

// A Spire takes this many game frames, and its last seconds are counted down.
const SPIRE_FRAMES = 1800;
const COUNTDOWN = 5;

const SQUADS = [{ type: T.MUTALISK, min: 2 }, { type: T.ZERGLING, min: 4 }];
// Squads this near each other are face to face, standing or not: at a choke both hold still until one goes in.
const FACING = 250;
const FACE_OFF = { most: 3, least: 2 };
const TOGETHER = 350;
const MOVING = 60;
const NEAR_ENEMY = 900;
const NEAR_ENEMY_WORTH = 2;
// A squad is followed this long, then left alone a while so the rest of the game is seen; it stays in the shot this
// long after it stops.
const SQUAD_HOLD = sec(12);
const SQUAD_REST = sec(4);
const SQUAD_STOPPED = sec(1.5);
const LEAD_S = 0.7;
const PAD = 280;
const WIDEST = 1150;
// An Overlord looking at the other's base is worth one glance a game.
const SCOUT_WATCHED = sec(5);

const gap = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);
const mean = (units, key) => units.reduce((s, u) => s + u[key], 0) / units.length;
const moving = (u) => Math.hypot(u.dx, u.dy) >= MOVING;
const largest = (units) => units.reduce((best, u) => {
  const group = units.filter((o) => gap(o, u) <= TOGETHER);
  return group.length > best.length ? group : best;
}, []);

// isZvz is whether two slots' units are both a Zerg's.
export const isZvz = (units, slots) => slots.length === 2
  && slots.every((s) => units.some((u) => u.owner === s && (u.type === T.DRONE || HATCHERIES.has(u.type))));

// firstEggs are the eggs of slot's first Mutalisks, none once one is out. News says when that was.
const firstEggs = (units, slot, now, news, workOn) => {
  const out = news.find((n) => n.slot === slot && n.type === T.MUTALISK);
  if ((out && now >= out.frame) || units.some((u) => u.owner === slot && u.type === T.MUTALISK)) return [];
  return units.filter((u) => u.owner === slot && u.type === T.EGG && workOn(u.unit)?.what === T.MUTALISK);
};

// zvzLabels is what to say over the units in view at a game frame: { kind, key, slot, x, y, saw }, with kind 'spire'
// (seconds until it is done) or 'hatching' (count, all the Mutalisks of a player's first batch). workOn(unit) is
// what a unit is busy with: { kind, what, done, age }, age being the frames since it was seen so. ends keeps when each
// Spire will be done, as progress is too coarse to count evenly by.
export function zvzLabels({ units, slots, now, news, workOn, inView, ends = new Map() }) {
  const spires = units.filter((u) => u.type === T.SPIRE && inView(u)).flatMap((u) => {
    const w = workOn(u.unit);
    if (w?.kind !== 'build') return [];
    const left = (1 - w.done) * SPIRE_FRAMES - w.age;
    if (left > sec(COUNTDOWN + 1)) return [];
    if (!ends.has(u.unit)) ends.set(u.unit, now + left);
    const seconds = Math.max(1, Math.ceil((ends.get(u.unit) - now) / FPS));
    return seconds <= COUNTDOWN ? [{ kind: 'spire', key: u.unit, slot: u.owner, x: u.x, y: u.y, saw: u.seen, seconds }] : [];
  });
  const hatching = slots.flatMap((slot) => {
    const eggs = firstEggs(units, slot, now, news, workOn);
    const shown = eggs.filter(inView);
    return shown.length ? [{ kind: 'hatching', key: slot, slot, x: mean(shown, 'x'), y: Math.min(...shown.map((u) => u.y)), saw: shown.reduce((m, u) => m | u.seen, 0), count: eggs.length }] : [];
  });
  return [...spires, ...hatching];
}

// createZvzWatch keeps what has been shown: sceneAt(units, now, news, workOn) is the scene to watch at a game
// frame, or null, and glanceAt(scout, now) lets one scout through, once.
export function createZvzWatch(narrowest) {
  let on = null;
  let squad = null;
  let glance = null;
  const shown = new Set();
  const eggsSince = new Map();
  const resting = new Map();

  const eventAt = (units, now, news, workOn) => {
    const spires = units.filter((u) => u.type === T.SPIRE).map((u) => ({ ...u, done: workOn(u.unit)?.kind === 'build' ? workOn(u.unit).done : null })).filter((u) => u.done != null);
    const isNew = (cue) => (u) => !shown.has(`${cue}:${u.unit}`);
    const begin = (cue, u, watched, id = `${cue}:${u.unit}`) => {
      shown.add(id);
      on = { id, cue, unit: u.unit, since: now, last: now, until: now + watched, x: u.x, y: u.y, slot: u.owner };
    };
    if (on && now - on.last > BROKEN_OFF) {
      if (on.last - on.since < WATCHED_ENOUGH) shown.delete(on.id);
      on = null;
    }
    if (on && now >= on.until) on = null;
    if (on) on.last = now;
    const finishing = spires.filter((u) => u.done >= FINISHING.from).find(isNew('spire:finishing'));
    if (finishing && on?.cue !== 'spire:finishing') begin('spire:finishing', finishing, (1 - finishing.done) * SPIRE_FRAMES + FINISHING.after);
    for (const slot of new Set(units.map((u) => u.owner))) {
      const eggs = firstEggs(units, slot, now, news, workOn);
      if (!eggs.length) continue;
      if (!eggsSince.has(slot)) eggsSince.set(slot, now);
      if (on || shown.has(`hatching:${slot}`) || now - eggsSince.get(slot) < HATCHING.after) continue;
      const near = largest(eggs);
      begin('hatching', { unit: near[0].unit, owner: slot, x: mean(near, 'x'), y: mean(near, 'y') }, HATCHING.watched, `hatching:${slot}`);
    }
    if (!on) {
      const rival = [...shown].some((k) => k.startsWith('spire:finishing:')) && spires.filter((u) => u.done < FINISHING.from).find(isNew('spire:behind'));
      const started = spires.filter((u) => u.done < STARTED.until).find(isNew('spire:started'));
      if (rival) begin('spire:behind', rival, BEHIND.watched);
      else if (started) begin('spire:started', started, STARTED.watched);
    }
    if (on && !units.some((u) => u.unit === on.unit)) on = null;
    return on ? { id: on.id, rank: on.cue === 'spire:finishing' ? RANK.finishing : RANK.event, slot: on.slot, pick: on.unit, x: on.x, y: on.y, w: narrowest } : null;
  };

  const faceOff = (units, now) => {
    const fighters = units.filter((u) => FIGHTERS.has(u.type));
    const group = largest(fighters.filter((u) => fighters.some((o) => o.owner !== u.owner && gap(o, u) <= FACING)));
    const sides = [...new Set(group.map((u) => u.owner))].map((slot) => ({ slot, n: group.filter((u) => u.owner === slot).length })).sort((a, b) => b.n - a.n);
    if (sides.length < 2 || sides[0].n < FACE_OFF.most || sides[1].n < FACE_OFF.least || now < (resting.get('face') ?? 0)) return [];
    return [{ key: 'face', slot: sides[0].slot, group, rank: RANK.faceOff }];
  };

  const squadsMoving = (units, now) => SQUADS.flatMap(({ type, min }, i) => [...new Set(units.map((u) => u.owner))].flatMap((slot) => {
    const key = `${type}:${slot}`;
    const group = largest(units.filter((u) => u.owner === slot && u.type === type && moving(u)));
    if (group.length < min || now < (resting.get(key) ?? 0)) return [];
    const at = { x: mean(group, 'x'), y: mean(group, 'y') };
    const attacking = units.some((u) => u.owner !== slot && gap(u, at) <= NEAR_ENEMY);
    return [{ key, slot, group, rank: RANK.squad, first: i, worth: group.length * (attacking ? NEAR_ENEMY_WORTH : 1) }];
  })).sort((a, b) => a.first - b.first || b.worth - a.worth);

  const squadAt = (units, now) => {
    if (squad && now - squad.since >= SQUAD_HOLD) {
      resting.set(squad.key, now + SQUAD_REST);
      squad = null;
    }
    const going = [...faceOff(units, now), ...squadsMoving(units, now)];
    if (squad && going.length && going[0].rank > squad.rank) squad = null;
    const same = squad && going.find((g) => g.key === squad.key && g.group.some((u) => squad.units.has(u.unit)));
    if (same) squad = { ...squad, units: new Set(same.group.map((u) => u.unit)), moved: now };
    else if (!squad || now - squad.moved > SQUAD_STOPPED) squad = going.length ? { key: going[0].key, rank: going[0].rank, slot: going[0].slot, units: new Set(going[0].group.map((u) => u.unit)), since: now, moved: now } : null;
    const here = squad ? units.filter((u) => squad.units.has(u.unit)) : [];
    if (!here.length) {
      squad = null;
      return null;
    }
    const at = { x: mean(here, 'x'), y: mean(here, 'y') };
    const spread = Math.max(...here.map((u) => Math.max(Math.abs(u.x - at.x) * 2, Math.abs(u.y - at.y) * (8 / 3))));
    const pick = here.reduce((m, u) => (gap(u, at) < gap(m, at) ? u : m)).unit;
    return { id: `squad:${squad.key}:${squad.since}`, rank: squad.rank, slot: squad.slot, pick, x: at.x + mean(here, 'dx') * LEAD_S, y: at.y + mean(here, 'dy') * LEAD_S, w: Math.min(WIDEST, Math.max(narrowest, spread + 2 * PAD)) };
  };

  const sceneAt = (units, now, news, workOn) => {
    const event = eventAt(units, now, news, workOn);
    const first = newsScene(units, now, news, narrowest);
    if (first) return { ...first, id: `${first.id}:${first.slot}` };
    return event || squadAt(units, now);
  };
  const glanceAt = (scout, now) => {
    if (!scout || (glance && (scout.id !== glance.id || now - glance.since >= SCOUT_WATCHED))) return null;
    glance = glance || { id: scout.id, since: now };
    return scout;
  };
  return { sceneAt, glanceAt };
}
