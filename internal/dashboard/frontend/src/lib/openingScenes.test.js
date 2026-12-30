import test from 'node:test';
import assert from 'node:assert/strict';
import { OPENING_UNTIL, createOpeningWatch, squadsOf } from './openingScenes.js';

const sec = (s) => Math.round((s * 1000) / 42);
const unit = (id, type, owner, x, y, dx = 0, dy = 0) => ({ unit: id, type, owner, x, y, dx, dy });
const bases = [unit(1, 131, 0, 500, 500), unit(2, 106, 1, 3500, 500), unit(3, 111, 1, 3300, 700)];
const lings = (x, dx) => [10, 11, 12, 13].map((id, i) => unit(id, 37, 0, x + i * 20, 500, dx));
const idle = () => undefined;
const watchFrom = (watch, units, from, to, workOn = idle) => {
  const seen = [];
  for (let s = from; s < to; s += 1) seen.push(watch.sceneAt(units(s), [0, 1], sec(s), workOn)?.id.split(':')[0] ?? null);
  return seen;
};

test('squadsOf tells a squad on its way from one among the enemy buildings, and from one at home', () => {
  assert.deepEqual(squadsOf([...bases, ...lings(600, 120)], [0, 1]), []);
  assert.equal(squadsOf([...bases, ...lings(2000, 120)], [0, 1])[0].kind, 'squad');
  assert.deepEqual(squadsOf([...bases, ...lings(2000, -120)], [0, 1]), []);
  assert.equal(squadsOf([...bases, ...lings(3000, 0)], [0, 1])[0].kind, 'raid');
});

test('an Overlord or a worker over the enemy base is no squad', () => {
  const scouts = [unit(20, 42, 0, 3400, 500), unit(21, 42, 0, 3420, 500), unit(22, 41, 0, 3440, 500)];
  assert.deepEqual(squadsOf([...bases, ...scouts], [0, 1]), []);
});

test('the first Zerglings are watched hatching, once', () => {
  const eggs = [unit(30, 36, 0, 520, 600), unit(31, 36, 0, 540, 600)];
  const workOn = (done) => () => ({ kind: 'build', what: 37, done });
  const watch = createOpeningWatch(960);
  assert.equal(watch.sceneAt([...bases, ...eggs], [0, 1], sec(100), workOn(0.5)), null);
  assert.equal(watch.sceneAt([...bases, ...eggs], [0, 1], sec(105), workOn(0.8)).id, 'hatching:0');
  assert.equal(watch.sceneAt([...bases, ...eggs], [0, 1], sec(120), workOn(0.8)), null);
});

test('a squad is followed, then what waits for it is shown, then the attack', () => {
  const seen = watchFrom(createOpeningWatch(960), (s) => [...bases, ...lings(Math.min(3100, 1500 + (s - 100) * 80), s < 120 ? 80 : 45)], 100, 130);
  assert.deepEqual([...new Set(seen.filter(Boolean))], ['squad', 'defence', 'raid']);
  assert.equal(seen.filter((x) => x === 'defence').length, 3);
});

test('a squad camping outside the enemy base does not hold the camera', () => {
  const seen = watchFrom(createOpeningWatch(960), () => [...bases, ...lings(3000, 0)], 100, 130);
  assert.ok(seen.filter((x) => x === 'raid').length <= 12, seen.join());
});

test('with both sides attacking the camera does not jump back and forth', () => {
  const both = (s) => [...bases, ...lings(3000, 50), ...[40, 41, 42, 43, 44].slice(0, 3 + (s % 3)).map((id, i) => unit(id, 0, 1, 700 + i * 20, 500, -50))];
  const watch = createOpeningWatch(960);
  let cuts = 0;
  let last = null;
  for (let s = 100; s < 114; s += 1) {
    const { id } = watch.sceneAt(both(s), [0, 1], sec(s), idle);
    if (last && id !== last) cuts += 1;
    last = id;
  }
  assert.ok(cuts <= 2, `${cuts} cuts`);
});

test('nothing is watched past the opening', () => {
  assert.equal(createOpeningWatch(960).sceneAt([...bases, ...lings(3000, 60)], [0, 1], OPENING_UNTIL + 1, idle), null);
});
