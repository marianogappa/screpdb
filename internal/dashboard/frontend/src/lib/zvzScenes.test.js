import test from 'node:test';
import assert from 'node:assert/strict';
import { createZvzWatch, isZvz, zvzLabels } from './zvzScenes.js';

const sec = (s) => Math.round((s * 1000) / 42);
const unit = (id, type, owner, x, y, extra = {}) => ({ unit: id, type, owner, x, y, dx: 0, dy: 0, seen: 3, ...extra });
const hall = (owner) => unit(10 + owner, 131, owner, owner * 3000, 100);
const spire = (owner) => unit(20 + owner, 141, owner, owner * 3000, 400);
const pack = (n, from, type, owner, x, extra) => Array.from({ length: n }, (_, i) => unit(from + i, type, owner, x + i * 20, 1500, extra));
const eggs = (n, owner) => pack(n, 60 + owner * 20, 36, owner, owner * 3000);
const bases = [hall(0), hall(1)];
const idle = () => undefined;
const mutalisk = () => ({ kind: 'build', what: 43, done: 0.2, age: 0 });

test('only two Zergs make a ZvZ', () => {
  assert.equal(isZvz(bases, [0, 1]), true);
  assert.equal(isZvz([hall(0), { ...hall(1), type: 154 }], [0, 1]), false);
  assert.equal(isZvz([...bases, hall(2)], [0, 1, 2]), false);
});

test('each Spire is shown as it goes up, then the first as it finishes and how far the other is', () => {
  const watch = createZvzWatch(960);
  const start = [10, 30];
  const seen = [];
  for (let s = 0; s < 120; s += 1) {
    const workOn = (id) => {
      const done = (s - start[id - 20]) / 76;
      return done < 1 ? { kind: 'build', what: 141, done, age: 0 } : undefined;
    };
    const scene = watch.sceneAt([...bases, ...[0, 1].filter((o) => s >= start[o]).map(spire)], sec(s), [], workOn);
    if (scene && seen[seen.length - 1]?.[0] !== scene.id) seen.push([scene.id, s]);
  }
  assert.deepEqual(seen.map(([id]) => id), ['spire:started:20', 'spire:started:21', 'spire:finishing:20', 'spire:behind:21', 'spire:finishing:21']);
  assert.ok(seen[2][1] <= 81 && seen[2][1] + 7 >= 86, 'on it for the whole countdown');
});

test('Zerglings on the move are followed, those attacking first, and standing ones are not', () => {
  const run = { dx: 150, dy: 0 };
  assert.equal(createZvzWatch(960).sceneAt([...bases, ...pack(8, 30, 37, 0, 1500)], 100, [], idle), null);
  assert.equal(createZvzWatch(960).sceneAt([...bases, ...pack(2, 30, 37, 0, 1500, run)], 100, [], idle), null, 'nor a couple');
  const both = [...bases, ...pack(6, 30, 37, 0, 1500, run), ...pack(5, 40, 37, 1, 300, { ...run, y: 400 })];
  const watch = createZvzWatch(960);
  const scene = watch.sceneAt(both, 100, [], idle);
  assert.equal(scene.slot, 1, 'five at a base before six on open ground');
  assert.ok(scene.x > 340, 'with room ahead of them');
  assert.equal(watch.sceneAt(both, 100 + sec(5), [], idle).id, scene.id);
  assert.equal(watch.sceneAt(both, 100 + sec(12), [], idle).slot, 0, 'then the others');
});

test('Mutalisks on the move come before Zerglings, and a Spire before both', () => {
  const run = { dx: 0, dy: 160 };
  const units = [...bases, ...pack(9, 30, 37, 0, 1500, run), ...pack(3, 50, 43, 1, 2000, run)];
  assert.equal(createZvzWatch(960).sceneAt(units, 100, [], idle).slot, 1);
  const scene = createZvzWatch(960).sceneAt([...units, spire(0)], 100, [], () => ({ kind: 'build', what: 141, done: 0.95, age: 0 }));
  assert.equal(scene.pick, 20);
});

test('one Overlord is glanced at, once a game', () => {
  const watch = createZvzWatch(960);
  const [a, b] = [{ id: 'scout:1' }, { id: 'scout:2' }];
  assert.equal(watch.glanceAt(null, 10), null);
  assert.equal(watch.glanceAt(a, 20), a);
  assert.equal(watch.glanceAt(a, 20 + sec(4)), a);
  assert.equal(watch.glanceAt(a, 20 + sec(5)), null);
  assert.equal(watch.glanceAt(b, 20 + sec(9)), null);
});

test('the first Mutalisk eggs are watched once, and a first Mutalisk comes before any Spire', () => {
  const watch = createZvzWatch(960);
  const units = [...bases, ...eggs(5, 1)];
  assert.equal(watch.sceneAt(units, 100, [], mutalisk), null, 'the batch is still being laid');
  assert.match(watch.sceneAt(units, 100 + sec(2), [], mutalisk).id, /^hatching/);
  for (let s = 3; s < 7; s += 1) assert.match(watch.sceneAt(units, 100 + sec(s), [], mutalisk).id, /^hatching/);
  assert.equal(watch.sceneAt(units, 100 + sec(8), [], mutalisk), null);
  const cut = createZvzWatch(960);
  cut.sceneAt(units, 100, [], mutalisk);
  assert.match(cut.sceneAt(units, 100 + sec(2), [], mutalisk).id, /^hatching/);
  assert.match(cut.sceneAt(units, 100 + sec(10), [], mutalisk).id, /^hatching/, 'again after a fight broke in on it');
  const news = [{ frame: 100, slot: 0, type: 43, kind: 'unit' }];
  assert.equal(createZvzWatch(960).sceneAt([...bases, spire(1), unit(30, 43, 0, 900, 900)], 110, news, () => ({ kind: 'build', done: 0.1 })).pick, 30);
});

test('a Spire about to finish is counted down', () => {
  const labels = (done, age = 0, inView = () => true) => zvzLabels({ units: [...bases, spire(1)], slots: [0, 1], now: 100, news: [], workOn: (id) => (id === 21 ? { kind: 'build', what: 141, done, age } : undefined), inView });
  assert.deepEqual(labels(0.9), []);
  const [label] = labels(0.95);
  assert.deepEqual([label.kind, label.seconds, label.x, label.slot], ['spire', 4, 3000, 1]);
  assert.equal(labels(0.95, 24)[0].seconds, 3, 'going on between samples');
  const ends = new Map();
  const counted = [0.9, 0.92, 0.94, 0.945, 0.96, 0.98, 1].map((done, i) => zvzLabels({ units: [spire(1)], slots: [0, 1], now: 100 + sec(i), news: [], workOn: () => ({ kind: 'build', what: 141, done, age: 0 }), inView: () => true, ends })[0]?.seconds);
  assert.deepEqual(counted, [undefined, undefined, 5, 4, 3, 2, 1], 'evenly, though progress is not');
  assert.deepEqual(zvzLabels({ units: [spire(1)], slots: [0, 1], now: 900, news: [], workOn: idle, inView: () => true, ends }), [], 'gone once done');
  assert.deepEqual(labels(0.95, 0, () => false), []);
});

test('the first batch of Mutalisk eggs is summed, wherever its eggs are, until one is out', () => {
  const units = [...bases, ...eggs(5, 1), unit(99, 36, 1, 200, 200)];
  const labels = (workOn, extra = {}) => zvzLabels({ units, slots: [0, 1], now: 100, news: [], workOn, inView: (u) => u.x > 2000, ...extra });
  const [label, ...others] = labels(mutalisk);
  assert.deepEqual([label.kind, label.count, label.x, others.length], ['hatching', 6, 3040, 0]);
  assert.deepEqual(labels(() => ({ kind: 'build', what: 37, done: 0.2, age: 0 })), [], 'Zergling eggs do not count');
  const news = [{ frame: 100, slot: 1, type: 43 }];
  assert.deepEqual(labels(mutalisk, { news }), []);
  assert.equal(labels(mutalisk, { news, now: 99 }).length, 1);
  assert.deepEqual(labels(mutalisk, { units: [...units, unit(30, 43, 1, 1, 1)] }), []);
});

test('squads face to face are watched though nobody moves, before fresh Zerglings running', () => {
  const fresh = pack(6, 50, 37, 0, 100, { dx: 150, dy: 0, y: 3000 });
  const attack = [...pack(6, 30, 37, 0, 2000), ...pack(4, 40, 37, 1, 2150)];
  const watch = createZvzWatch(960);
  assert.match(watch.sceneAt([...bases, ...fresh], 100, [], idle).id, /^squad:37/);
  const scene = watch.sceneAt([...bases, ...fresh, ...attack], 100 + sec(2), [], idle);
  assert.match(scene.id, /^squad:face/);
  assert.ok(scene.x > 2000 && scene.x < 2200, 'both sides in the shot');
  assert.ok(scene.rank > 3, 'cutting in on what was watched');
  assert.equal(createZvzWatch(960).sceneAt([...bases, ...pack(6, 30, 37, 0, 2000), ...pack(1, 40, 37, 1, 2150)], 100, [], idle), null, 'a lone scout is no face off');
});
