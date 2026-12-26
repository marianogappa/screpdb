import test from 'node:test';
import assert from 'node:assert/strict';
import { createPvzWatch, isPvz, scenesOf } from './pvzScenes.js';

const TOSS = 0;
const ZERG = 1;
let next = 1;
const at = (type, owner, x, y) => { next += 1; return { unit: next, type, owner, x, y }; };
const many = (n, type, owner, x, y) => Array.from({ length: n }, (_, i) => at(type, owner, x + i * 20, y));
const NEXUS = at(154, TOSS, 500, 500);
const HATCHERY = at(131, ZERG, 3500, 3500);
const bases = [NEXUS, HATCHERY, at(64, TOSS, 520, 560), at(41, ZERG, 3520, 3560)];
const top = (units) => scenesOf([...bases, ...units], 960)[0];
const sec = (s) => Math.round((s * 1000) / 42);

test('only one Protoss against one Zerg is PvZ', () => {
  assert.equal(isPvz(bases, [TOSS, ZERG]), true);
  assert.equal(isPvz(bases, [TOSS, ZERG, 2]), false);
  assert.equal(isPvz([NEXUS, at(154, ZERG, 9, 9)], [TOSS, ZERG]), false);
});

test('each thing a PvZ broadcast watches is a scene', () => {
  assert.equal(top([at(37, ZERG, 3000, 2000), at(64, TOSS, 3100, 2000)]).id, 'scout:37');
  assert.equal(top([at(65, TOSS, 3400, 3500)]).id, 'drones:65');
  assert.equal(top(many(5, 37, ZERG, 700, 700)).id, 'wall:37');
  assert.equal(top([at(60, TOSS, 2000, 2000), at(42, ZERG, 2100, 2000)]).id, 'hunt:60');
  assert.equal(top([at(60, TOSS, 2000, 2000), at(47, ZERG, 2400, 2000)]).id, 'chase:47');
  assert.equal(top(many(4, 43, ZERG, 600, 600)).id, 'harass:43');
  assert.equal(top(many(5, 65, TOSS, 2000, 2000)).id, 'out:65');
  assert.equal(top(many(7, 38, ZERG, 800, 800)).id, 'bust:38');
});

test('a Probe mining at home and an army at home are no scene', () => {
  assert.equal(top([at(37, ZERG, 3400, 3400), ...many(8, 65, TOSS, 600, 600), ...many(8, 38, ZERG, 3400, 3300)]), undefined);
});

test('a scene is held, then rests, and a hunt takes over from a threat', () => {
  const watch = createPvzWatch(960);
  const lings = many(5, 37, ZERG, 700, 700);
  const first = watch.sceneAt([...bases, ...lings], 0);
  assert.match(first.id, /^wall:37/);
  assert.equal(watch.sceneAt([...bases, ...lings], sec(1)).id, first.id);
  assert.match(watch.sceneAt([...bases, ...lings, at(60, TOSS, 2000, 2000), at(42, ZERG, 2100, 2000)], sec(2)).id, /^hunt:60/);
  for (let s = 3; s < 12; s += 1) watch.sceneAt([...bases, ...lings], sec(s));
  assert.equal(watch.sceneAt([...bases, ...lings], sec(12)), null);
  assert.match(watch.sceneAt([...bases, ...lings], sec(40)).id, /^wall:37/);
});

test('between scenes it looks at an army gathering, then at each Hatchery', () => {
  const watch = createPvzWatch(960);
  const halls = [at(131, ZERG, 3000, 3500), at(132, ZERG, 3500, 3000)];
  const units = [...bases, ...halls, ...many(7, 38, ZERG, 3300, 3300)];
  const now = sec(300);
  const seen = [0, 1, 2, 3, 4].map((i) => watch.spotAt(units, ZERG, now + i));
  assert.equal(units.find((u) => u.unit === seen[0].unit).type, 38);
  assert.deepEqual(new Set(seen.slice(1, 4).map((s) => s.unit)), new Set([HATCHERY.unit, ...halls.map((h) => h.unit)]));
  assert.equal(seen[4], null);
  assert.equal(watch.spotAt(units, TOSS, now), null);
});

test('news is watched on the units it is about, once they are out', () => {
  const news = [{ frame: sec(300), slot: TOSS, type: 65, kind: 'upgrade' }];
  const zealots = many(3, 65, TOSS, 600, 600);
  const watch = createPvzWatch(960);
  assert.equal(watch.sceneAt([...bases, ...zealots], sec(299), news), null);
  const seen = watch.sceneAt([...bases, ...zealots], sec(300), news);
  assert.match(seen.id, /^news:65/);
  assert.ok(zealots.some((z) => z.unit === seen.pick));
  assert.equal(watch.sceneAt([...bases, ...zealots], sec(307), news), null);
  assert.equal(createPvzWatch(960).sceneAt(bases, sec(300), news), null);
});
