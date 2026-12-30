import test from 'node:test';
import assert from 'node:assert/strict';
import { KILLS_SHOWN, LANDED_LATE, calloutsAt, calloutsIn, landedIn, unitPlace } from './unitCallouts.js';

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

test('landedIn announces an upgrade only over a fight its units are in', () => {
  const clip = {
    workNames: new Map([['upgrade:13', 'Protoss Ground Weapons'], ['upgrade:14', 'Protoss Air Weapons']]),
    typeUpgrades: new Map([[65, { levelled: [13, 5, 15], perks: [{ kind: 'upgrade', id: 34 }] }], [64, { levelled: [5], perks: [] }]]),
    upgrades: [{ frame: 0, owner: 1, kind: 'upgrade', id: 13, level: 1 }, { frame: 100, owner: 1, kind: 'upgrade', id: 13, level: 2 }, { frame: 100, owner: 1, kind: 'upgrade', id: 14, level: 1 }, { frame: 100, owner: 0, kind: 'upgrade', id: 13, level: 1 }, { frame: 100, owner: 1, kind: 'upgrade', id: 5, level: 1 }],
    heat: [{ frame: 95, x: 1000, y: 1000, shots: 80 }],
    frames: Array.from({ length: 300 }, () => [{ unit: 1, x: 1000, y: 1000 }, { unit: 2, x: 1010, y: 1000 }]),
    tracks: [{ frame: 0, stats: stats([[1, 65, 1], [2, 64, 0]]) }],
  };
  const view = { x: 600, y: 600, w: 960, h: 720 };
  assert.deepEqual(landedIn(clip, 110, view).map((u) => [u.name, u.level, u.owner]), [['Protoss Ground Weapons', 2, 1], ['', 1, 1]]);
  assert.deepEqual(landedIn(clip, 99, view), [], 'not before it lands');
  assert.deepEqual(landedIn(clip, 100 + LANDED_LATE, view), [], 'nor long after');
  assert.deepEqual(landedIn(clip, 110, { ...view, x: 3000 }), [], 'nor away from the fight');
  assert.deepEqual(landedIn({ ...clip, heat: [] }, 110, view), [], 'nor with no fight');
});

test('unitPlace is on the unit, not its shadow, and glides with it between frames', () => {
  const SHADOW = 10;
  const flyer = (x) => [{ unit: 1, image: 930, modifier: SHADOW, x, y: 142, seen: 1 }, { unit: 1, image: 929, modifier: 0, x, y: 100, seen: 1 }];
  const clip = { frames: [flyer(200), flyer(208)] };
  assert.deepEqual(unitPlace(clip, 0, 1), { x: 200, y: 100, seen: 1 });
  assert.deepEqual(unitPlace(clip, 0, 1, 0.5), { x: 204, y: 100, seen: 1 });
  assert.deepEqual(unitPlace(clip, 1, 1, 0.5), { x: 208, y: 100, seen: 1 });
  assert.equal(unitPlace(clip, 0, 2), null);
});
