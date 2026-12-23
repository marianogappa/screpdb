import test from 'node:test';
import assert from 'node:assert/strict';
import { killTallies, killsAt, overlaySpec, placeBadge } from './clipOverlay.js';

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

test('a drop counts its Reavers kills in the clip, not before it', () => {
  const spec = overlaySpec({ type: 'reaver_drop', engine: { subject: { slot: 1 } } });
  const clip = { tracks: [
    { frame: 0, stats: stats([[5, 83, 1, 12], [6, 83, 0, 3], [7, 65, 1, 9]]) },
    { frame: 24, stats: stats([[5, 83, 1, 15], [6, 83, 0, 8], [7, 65, 1, 11]]) },
  ] };
  const units = killTallies(clip, spec);
  assert.deepEqual(killsAt(units, 10), []);
  assert.deepEqual(killsAt(units, 30), [{ unit: 5, kills: 3 }]);
});

test('an event with nothing to count has no overlay', () => {
  assert.equal(overlaySpec({ type: 'elevator', engine: { subject: { slot: 1 } } }), null);
});

test('a badge goes above its unit unless something is there, and stays put while it can', () => {
  const unit = { x0: 100, y0: 100, x1: 120, y1: 120 };
  const bounds = { x0: 0, y0: 0, x1: 400, y1: 300 };
  const free = placeBadge(unit, 30, 16, [], bounds);
  assert.equal(free.spot, 0);
  assert.ok(free.box.y1 <= unit.y0);
  const blocked = placeBadge(unit, 30, 16, [{ x0: 90, y0: 70, x1: 130, y1: 98 }], bounds);
  assert.notEqual(blocked.spot, 0);
  const kept = placeBadge(unit, 30, 16, [{ x0: 128, y0: 86, x1: 132, y1: 90 }], bounds, blocked.spot);
  assert.equal(kept.spot, blocked.spot);
  const edge = placeBadge({ x0: 100, y0: 0, x1: 120, y1: 20 }, 30, 16, [], bounds);
  assert.ok(edge.box.y0 >= 0);
});

test('a raid counts the workers it killed near its focus, a Queen every unit she turned', async () => {
  const { overlaySpec, tollAt } = await import('./clipOverlay.js');
  const event = { type: 'zergling_runby', engine: { subject: { slot: 2 }, focus: { x: 0, y: 0, w: 640, h: 640 } } };
  const d = (frame, type, x = 100) => ({ frame, type, killer: 2, owner: 1, x, y: 100 });
  const clip = { frames: new Array(100).fill([]), deaths: [d(10, 41), d(20, 37), d(30, 41), d(40, 41, 5000)] };
  const spec = overlaySpec(event);
  assert.equal(tollAt(clip, spec, 5), 0);
  assert.equal(tollAt(clip, spec, 99), 2);
  const brood = { ...event, type: 'broodlings' };
  assert.equal(tollAt({ ...clip }, overlaySpec(brood), 99), 3);
  assert.equal(overlaySpec({ ...event, type: 'elevator' }), null);
});

test('a mine blast counts only what the Spider Mines killed', async () => {
  const { overlaySpec, tollAt } = await import('./clipOverlay.js');
  const event = { type: 'mine_blast', engine: { subject: { slot: 2 } } };
  const d = (frame, killerType) => ({ frame, type: 37, killer: 2, owner: 1, x: 0, y: 0, killerType });
  const clip = { frames: new Array(50).fill([]), deaths: [d(5, 13), d(6, 13), d(7, 2)] };
  assert.equal(tollAt(clip, overlaySpec(event), 49), 2);
});
