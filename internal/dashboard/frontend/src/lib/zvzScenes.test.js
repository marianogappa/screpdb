import test from 'node:test';
import assert from 'node:assert/strict';
import { createZvzWatch, isZvz } from './zvzScenes.js';

const sec = (s) => Math.round((s * 1000) / 42);
const hall = (owner) => ({ unit: 10 + owner, type: 131, owner, x: owner * 3000, y: 100 });
const spire = (owner) => ({ unit: 20 + owner, type: 141, owner, x: owner * 3000, y: 400 });
const bases = [hall(0), hall(1)];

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
    const done = (unit) => (s - start[unit - 20]) / 76;
    const units = [...bases, ...[0, 1].filter((o) => s >= start[o]).map(spire)];
    const scene = watch.sceneAt(units, sec(s), [], (unit) => (done(unit) >= 1 ? null : done(unit)));
    if (scene && seen[seen.length - 1]?.[0] !== scene.id) seen.push([scene.id, s]);
  }
  assert.deepEqual(seen.map(([id]) => id), ['spire:started:20', 'spire:started:21', 'spire:finishing:20', 'spire:behind:21', 'spire:finishing:21']);
  assert.ok(seen[2][1] < 86 && seen[2][1] + 7 >= 86, 'on it as it finishes');
});

test('a first Mutalisk comes before any Spire', () => {
  const mutalisk = { unit: 30, type: 43, owner: 0, x: 900, y: 900 };
  const news = [{ frame: 100, slot: 0, type: 43, kind: 'unit' }];
  assert.equal(createZvzWatch(960).sceneAt([...bases, spire(1), mutalisk], 110, news, () => 0.1).pick, 30);
});
