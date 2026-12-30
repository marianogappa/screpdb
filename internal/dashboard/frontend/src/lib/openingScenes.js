// What a broadcast watches in the first minutes of a 1v1 that has no scenes of its own (see pvzScenes, zvzScenes): the first
// Zerglings hatching, a squad on its way, a quick look at what waits for it, and the harass itself for as long as
// it lasts. Units are { unit, type, owner, x, y, dx, dy }, in map pixels, dx and dy being how far they get in a second.

const T = { EGG: 36, ZERGLING: 37 };
const FPS = 1000 / 42;
const sec = (s) => Math.round(s * FPS);

export const OPENING_UNTIL = sec(360);
const FIRST_BUILDING = 106;
const HALLS = new Set([106, 131, 132, 133, 154]);
// Workers, Larvae, Eggs, Overlords, Observers, Scarabs, Spider Mines: none of them a squad.
const NOT_SQUAD = new Set([7, 41, 64, 35, 36, 42, 84, 85, 13]);
// Bunker, Barracks, Factory, Sunken Colony, Gateway, Photon Cannon: what says how ready a player is.
const DEFENCES = [125, 146, 162, 111, 160, 113];

const RANK = { raid: 5, hatching: 5, defence: 5, squad: 3 };
const SQUAD_MIN = 2;
const TOGETHER = 400;
const AWAY = 900;
const RAIDING = 700;
const MOVING = 40;
const CLOSING = 15;
// A squad this near the enemy is about to fight, and is not left again until it does.
const ARRIVING = 1300;
const HATCHING = { from: 0.75, watched: sec(5) };
const DEFENCE_WATCHED = sec(3);
// Each is watched this long, then left alone a while so the rest of the game is seen.
const HOLD = { raid: sec(20), squad: sec(8) };
const REST = { raid: sec(5), squad: sec(8) };
// A squad that stands still this long is camping: it is left alone longer.
const CAMPING = { after: sec(4), rest: sec(15) };
// With both sides on the attack, the one on screen keeps the camera this long before a bigger one takes it.
const SETTLED = sec(7);
// This near the enemy's fighters a squad is not left for a look at what waits for it.
const CONTACT = 600;
const GAP = sec(2);
const LEAD_S = 0.7;
const PAD = 280;
const WIDEST = 1150;

const gap = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);
const mean = (units, key) => units.reduce((s, u) => s + u[key], 0) / units.length;
const middle = (units) => ({ x: mean(units, 'x'), y: mean(units, 'y') });
const nearest = (units, p) => units.reduce((m, u) => (!m || gap(u, p) < gap(m, p) ? u : m), null);
const largest = (units) => units.reduce((best, u) => {
  const group = units.filter((o) => gap(o, u) <= TOGETHER);
  return group.length > best.length ? group : best;
}, []);

// squadsOf lists the squads away from home that are among the enemy's buildings (raid) or on their way to them
// (squad), the ones raiding first, then the biggest.
export function squadsOf(units, slots) {
  const buildings = units.filter((u) => u.type >= FIRST_BUILDING);
  const halls = buildings.filter((u) => HALLS.has(u.type));
  return slots.flatMap((slot) => {
    const home = halls.filter((h) => h.owner === slot);
    const theirs = buildings.filter((b) => b.owner !== slot && slots.includes(b.owner));
    const goals = theirs.filter((b) => HALLS.has(b.type));
    const out = units.filter((u) => u.owner === slot && u.type < FIRST_BUILDING && !NOT_SQUAD.has(u.type) && home.every((h) => gap(h, u) > AWAY));
    const raid = largest(out.filter((u) => theirs.some((b) => gap(b, u) <= RAIDING)));
    if (raid.length >= SQUAD_MIN) return [{ kind: 'raid', slot, group: raid }];
    const going = largest(out.filter((u) => {
      const goal = nearest(goals, u);
      return goal && Math.hypot(u.dx, u.dy) >= MOVING && gap(u, goal) - gap({ x: u.x + u.dx, y: u.y + u.dy }, goal) >= CLOSING;
    }));
    return going.length >= SQUAD_MIN ? [{ kind: 'squad', slot, group: going, away: gap(middle(going), nearest(goals, middle(going))) }] : [];
  }).sort((a, b) => (a.kind === b.kind ? b.group.length - a.group.length : a.kind === 'raid' ? -1 : 1));
}

// defenceOf is what a player has to stop a squad with: the unit or building nearest where it comes from.
const defenceOf = (units, slot, from) => {
  const theirs = units.filter((u) => u.owner === slot);
  const hall = nearest(theirs.filter((u) => HALLS.has(u.type)), from);
  if (!hall) return null;
  const near = theirs.filter((u) => gap(u, hall) <= AWAY);
  const fighters = near.filter((u) => u.type < FIRST_BUILDING && !NOT_SQUAD.has(u.type));
  return nearest(fighters, from) || DEFENCES.map((type) => near.find((u) => u.type === type)).find(Boolean) || hall;
};

// createOpeningWatch keeps what has been shown: sceneAt(units, slots, now, workOn) is the scene to watch at a game
// frame, or null. workOn(unit) is what a unit is busy with: { kind, what, done }.
export function createOpeningWatch(narrowest) {
  let on = null;
  let glance = null;
  const hatched = new Set();
  const checked = new Set();
  const resting = new Map();

  const glanceAt = (units, slots, now, workOn) => {
    if (glance && now >= glance.until) glance = null;
    for (const slot of glance ? [] : slots) {
      if (hatched.has(slot)) continue;
      if (units.some((u) => u.owner === slot && u.type === T.ZERGLING)) {
        hatched.add(slot);
        continue;
      }
      const eggs = largest(units.filter((u) => u.owner === slot && u.type === T.EGG && workOn(u.unit)?.what === T.ZERGLING));
      if (!eggs.some((u) => workOn(u.unit).done >= HATCHING.from)) continue;
      hatched.add(slot);
      const at = middle(eggs);
      glance = { id: `hatching:${slot}`, slot, pick: nearest(eggs, at).unit, ...at, rank: RANK.hatching, w: narrowest, until: now + HATCHING.watched, brief: HATCHING.watched };
    }
    return glance;
  };

  const frame = (squad) => {
    const { group, slot, kind } = squad;
    const at = middle(group);
    const spread = Math.max(...group.map((u) => Math.max(Math.abs(u.x - at.x) * 2, Math.abs(u.y - at.y) * (8 / 3))));
    return { id: `${on.key}:${on.since}`, slot, rank: RANK[kind], pick: nearest(group, at).unit, x: at.x + mean(group, 'dx') * LEAD_S, y: at.y + mean(group, 'dy') * LEAD_S, w: Math.min(WIDEST, Math.max(narrowest, spread + 2 * PAD)), brief: sec(3) };
  };

  const sceneAt = (units, slots, now, workOn) => {
    if (now > OPENING_UNTIL) return null;
    const shown = glanceAt(units, slots, now, workOn);
    if (shown) return shown;
    if (on && now - on.last > GAP) on = null;
    const squads = squadsOf(units, slots);
    const same = on && squads.find((s) => s.slot === on.slot && s.kind === on.kind);
    if (same && Math.hypot(mean(same.group, 'dx'), mean(same.group, 'dy')) >= MOVING) on.moved = now;
    const camping = on && now - on.moved >= CAMPING.after;
    if (on && (camping || now - on.since >= HOLD[on.kind])) {
      resting.set(on.key, now + (camping ? CAMPING.rest : REST[on.kind]));
      const squad = same && !units.some((u) => u.owner !== on.slot && u.type < FIRST_BUILDING && !NOT_SQUAD.has(u.type) && gap(u, middle(same.group)) <= CONTACT) ? same : null;
      const rival = slots.find((s) => s !== on.slot);
      const defence = on.kind === 'squad' && squad && !checked.has(on.slot) && defenceOf(units, rival, middle(squad.group));
      on = null;
      if (defence) {
        checked.add(squad.slot);
        glance = { id: `defence:${rival}`, slot: rival, pick: defence.unit, x: defence.x, y: defence.y, rank: RANK.defence, w: narrowest, until: now + DEFENCE_WATCHED, brief: DEFENCE_WATCHED };
        return glance;
      }
    }
    const due = squads.filter((s) => now >= (resting.get(`${s.kind}:${s.slot}`) ?? 0) || (s.kind === 'squad' && s.away <= ARRIVING));
    const next = due.find((s) => on && now - on.since < SETTLED && s.slot === on.slot && s.kind === on.kind && (s.kind === 'raid' || due[0].kind !== 'raid')) || due[0];
    if (!next) return null;
    const key = `${next.kind}:${next.slot}`;
    if (on?.key !== key) on = { key, kind: next.kind, slot: next.slot, since: now, moved: now };
    on.last = now;
    return frame(next);
  };
  return { sceneAt };
}
