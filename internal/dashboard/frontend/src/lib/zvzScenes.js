// What decides a ZvZ is whose Spire is up first, so a ZvZ broadcast checks each Spire as it goes up, and, as the
// first is about to finish, how far behind the other is.

import { newsScene } from './pvzScenes.js';

const SPIRE = 141;
const DRONE = 41;
const HATCHERIES = new Set([131, 132, 133]);
const FPS = 1000 / 42;
const sec = (s) => Math.round(s * FPS);
// Above an Overlord scouting or Zerglings on their way, below the first Mutalisk.
const RANK = 5;
const STARTED = { until: 0.25, watched: sec(5) };
const FINISHING = { from: 0.91, watched: sec(7) };
const BEHIND = { watched: sec(5) };

// isZvz is whether two slots' units are both a Zerg's.
export const isZvz = (units, slots) => slots.length === 2
  && slots.every((s) => units.some((u) => u.owner === s && (u.type === DRONE || HATCHERIES.has(u.type))));

// createZvzWatch keeps what has been shown: sceneAt(units, now, news, built) is the scene to watch at a game frame,
// or null, with built(unit) how much of a building stands (0 to 1), or null once it is done.
export function createZvzWatch(narrowest) {
  let on = null;
  const shown = new Set();
  const begin = (spire, cue, now, watched) => {
    shown.add(`${cue}:${spire.unit}`);
    on = { id: `spire:${cue}:${spire.unit}`, unit: spire.unit, until: now + watched };
  };
  const next = (spires, now) => {
    const isNew = (cue) => (s) => !shown.has(`${cue}:${s.unit}`);
    const finishing = spires.filter((s) => s.done >= FINISHING.from).find(isNew('finishing'));
    if (finishing) return begin(finishing, 'finishing', now, FINISHING.watched);
    const rival = spires.filter(isNew('behind')).find((s) => s.done < FINISHING.from && [...shown].some((k) => k.startsWith('finishing:')));
    if (rival) return begin(rival, 'behind', now, BEHIND.watched);
    const started = spires.filter((s) => s.done < STARTED.until).find(isNew('started'));
    return started ? begin(started, 'started', now, STARTED.watched) : null;
  };
  const sceneAt = (units, now, news, built) => {
    const first = newsScene(units, now, news, narrowest);
    if (first) return { ...first, id: `${first.id}:${first.slot}` };
    const spires = units.filter((u) => u.type === SPIRE);
    if (on && (now >= on.until || !spires.some((s) => s.unit === on.unit))) on = null;
    if (!on) next(spires.map((s) => ({ ...s, done: built(s.unit) })).filter((s) => s.done != null), now);
    const spire = on && spires.find((s) => s.unit === on.unit);
    return spire ? { id: on.id, rank: RANK, slot: spire.owner, pick: spire.unit, x: spire.x, y: spire.y, w: narrowest } : null;
  };
  return { sceneAt };
}
