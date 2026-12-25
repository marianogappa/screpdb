import test from 'node:test';
import assert from 'node:assert/strict';
import { KILLS_SHOWN, calloutsAt, calloutsIn } from './unitCallouts.js';

const stats = (rows) => {
  const v = new DataView(new ArrayBuffer(rows.length * 16));
  rows.forEach(([unit, type, owner, kills], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint16(i * 16 + 2, type, true);
    v.setUint8(i * 16 + 4, owner);
    v.setUint16(i * 16 + 14, kills, true);
  });
  return v;
};

const work = (rows) => {
  const v = new DataView(new ArrayBuffer(rows.length * 16));
  rows.forEach(([unit, kind, level, what, done], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint8(i * 16 + 2, kind);
    v.setUint8(i * 16 + 3, level);
    v.setUint16(i * 16 + 4, what, true);
    v.setUint16(i * 16 + 6, done, true);
    for (let q = 0; q < 4; q += 1) v.setUint16(i * 16 + 8 + q * 2, 0xffff, true);
  });
  return v;
};

const UPGRADE = 5;
const RESEARCH = 4;

test('calloutsIn calls out each tenth kill and finished tech, not cancelled tech', () => {
  const clip = {
    workNames: new Map([['upgrade:7', 'Terran Infantry Weapons'], ['tech:2', 'Stim Packs']]),
    tracks: [
      { frame: 0, stats: stats([[1, 0, 0, 9], [2, 112, 0, 0], [3, 112, 0, 0]]), work: work([[2, UPGRADE, 1, 7, 950], [3, RESEARCH, 0, 2, 400]]) },
      { frame: 12, stats: stats([[1, 0, 0, 10], [2, 112, 0, 0], [3, 112, 0, 0]]), work: work([]) },
      { frame: 24, stats: stats([[1, 0, 0, 12], [2, 112, 0, 0], [3, 112, 0, 0]]), work: work([]) },
    ],
  };
  const out = calloutsIn(clip);
  assert.deepEqual(out.map((c) => [c.kind, c.unit, c.frame]), [['kills', 1, 12], ['upgrade', 2, 12]]);
  assert.equal(out[0].count, 10);
  assert.equal(out[0].until, 12 + KILLS_SHOWN);
  assert.equal(out[1].name, 'Terran Infantry Weapons');
  assert.equal(out[1].level, 1);
});

test('calloutsAt places a callout on its unit while it lasts', () => {
  const clip = {
    workNames: new Map(),
    frames: Array.from({ length: 80 }, () => [{ unit: 1, x: 300, y: 400, seen: 1 }]),
    tracks: [
      { frame: 0, stats: stats([[1, 0, 0, 19]]), work: work([]) },
      { frame: 10, stats: stats([[1, 0, 0, 20]]), work: work([]) },
    ],
  };
  assert.deepEqual(calloutsAt(clip, 5), []);
  const [c] = calloutsAt(clip, 20);
  assert.equal(c.count, 20);
  assert.deepEqual([c.x, c.y], [300, 400]);
  assert.deepEqual(calloutsAt(clip, 10 + KILLS_SHOWN), []);
});
