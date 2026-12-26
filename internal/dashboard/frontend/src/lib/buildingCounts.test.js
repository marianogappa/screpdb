import test from 'node:test';
import assert from 'node:assert/strict';
import { BUILDING_COUNT_SHOWN, createBuildingCounts, nth } from './buildingCounts.js';

const HATCHERY = 131;
const stats = new DataView(new ArrayBuffer(16));
stats.setUint16(0, 7, true);
stats.setUint16(2, HATCHERY, true);
const counts = [{ player_id: 1, type: HATCHERY, building: 'Hatchery', count: 3, x: 500, y: 500, from_frame: 100, to_frame: 400 }];
const clip = { from: 0, slots: new Map([[1, 0]]), tracks: [{ frame: 0, stats }], frames: Array.from({ length: 500 }, () => [{ unit: 7, x: 502, y: 495, seen: 1 }]) };
const near = { x: 0, y: 0, w: 1000, h: 800 };
const away = { x: 2000, y: 0, w: 1000, h: 800 };

test('nth spells the count as an ordinal', () => {
  assert.deepEqual([2, 3, 4, 11, 12, 13, 21, 22].map((n) => nth(n)), ['2nd', '3rd', '4th', '11th', '12th', '13th', '21st', '22nd']);
  assert.equal(nth(3, 'ko'), '3번째');
});

test('a count shows for a second once its building goes up', () => {
  const b = createBuildingCounts();
  assert.equal(b.at(counts, clip, 99, near).length, 0);
  assert.deepEqual([b.at(counts, clip, 100, near)[0]].map((c) => [c.name, c.count]), [['Hatchery', 3]]);
  assert.equal(b.at(counts, clip, 100 + BUILDING_COUNT_SHOWN - 1, near).length, 1);
  assert.equal(b.at(counts, clip, 100 + BUILDING_COUNT_SHOWN, near).length, 0);
});

test('a count waits for its building to come on screen, while it is still going up', () => {
  const b = createBuildingCounts();
  assert.equal(b.at(counts, clip, 100, away).length, 0);
  assert.equal(b.at(counts, clip, 300, near).length, 1);
  assert.equal(createBuildingCounts().at(counts, clip, 400, near).length, 0);
});

test('going back in the game shows the count again', () => {
  const b = createBuildingCounts();
  b.at(counts, clip, 100, near);
  assert.equal(b.at(counts, clip, 200, near).length, 0);
  assert.equal(b.at(counts, clip, 50, near).length, 0);
  assert.equal(b.at(counts, clip, 100, near).length, 1);
});
