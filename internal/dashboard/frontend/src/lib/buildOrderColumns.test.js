import test from 'node:test';
import assert from 'node:assert/strict';

import { budgetColumns, buildOrderColumns, columnVerdict, frameCrop, referenceBand, snapToEngine } from './buildOrderColumns.js';

const step = (key, actual, target, extra = {}) => ({
  key, found: actual != null, actual_second: actual ?? 0, target_second: target, tolerance_early_seconds: 5, tolerance_late_seconds: 5, ...extra,
});
const building = (name, second) => ({ building: name, second, footprint: { x: 0, y: 0, w: 64, h: 64 } });

test('every building placed during the opening gets a column, in the order it went down', () => {
  const events = [step('Pylon', 51, 47), step('1st Gateway', 82, 73), step('2nd Gateway', 111, 90)];
  const buildings = [building('Pylon', 51), building('Gateway', 82), building('Gateway', 111), building('Pylon', 115), building('Forge', 140)];

  const columns = buildOrderColumns(events, buildings);

  assert.deepEqual(columns.map((c) => [c.building?.building ?? null, c.step?.key ?? null]), [
    ['Pylon', 'Pylon'],
    ['Gateway', '1st Gateway'],
    ['Gateway', '2nd Gateway'],
    ['Pylon', null],
  ]);
});

test('a step that is not a building keeps its own column at its time', () => {
  const events = [step('Pylon', 51, 47), step('First Zealot', 133, 116)];
  const buildings = [building('Pylon', 51), building('Gateway', 82)];

  const columns = buildOrderColumns(events, buildings);

  assert.deepEqual(columns.map((c) => c.step?.key ?? c.building.building), ['Pylon', 'Gateway', 'First Zealot']);
});

test('the player reference judges against the middle half of their own games', () => {
  const e = step('Pylon', 60, 47, { usual_second: 58, usual_low_second: 55, usual_high_second: 62 });

  assert.deepEqual(referenceBand(e, 'player'), { lo: 55, hi: 62, mid: 58 });
  assert.equal(columnVerdict({ step: e }, 'player'), 'onPace');
  assert.equal(columnVerdict({ step: e }, 'pro'), 'later');
  assert.equal(columnVerdict({ step: null, building: building('Forge', 1) }, 'pro'), 'extra');
});

test('a step without the player history has no band in player mode', () => {
  assert.equal(referenceBand(step('Pylon', 60, 47), 'player'), null);
  assert.equal(columnVerdict({ step: step('Pylon', 60, 47) }, 'player'), 'unjudged');
});

test('an unmeasured progamer step is not judged against the pro window but still against the player', () => {
  const e = step('Forge', 200, 96, { unmeasured: true, usual_second: 190, usual_low_second: 185, usual_high_second: 205 });

  assert.equal(referenceBand(e, 'pro'), null);
  assert.equal(columnVerdict({ step: e }, 'pro'), 'unjudged');
  assert.equal(columnVerdict({ step: e }, 'player'), 'onPace');
});

test('the crop frames only the start and the buildings shown, inside the map', () => {
  const start = { x: 2016, y: 3744, w: 128, h: 96 };
  const shown = [{ footprint: { x: 1568, y: 3616, w: 128, h: 96 } }];

  assert.deepEqual(frameCrop(start, shown, 4096, 4096), { x: 1376, y: 3424, w: 1088, h: 672 });
});

test('a placement whose spot never held the building moves onto the engine one nearby', () => {
  const pool = { building: 'Spawning Pool', second: 77, footprint: { x: 320, y: 352, w: 96, h: 64 } };
  const pylon = { building: 'Pylon', second: 50, footprint: { x: 0, y: 0, w: 64, h: 64 } };
  const snapshot = { buildings: [
    { unit_type: 'Spawning Pool', player_id: 7, x: 208, y: 352, w: 96, h: 64 },
    { unit_type: 'Spawning Pool', player_id: 9, x: 320, y: 384, w: 96, h: 64 },
  ] };

  const [movedPool, untouchedPylon] = snapToEngine([pool, pylon], snapshot, 7);

  assert.deepEqual(movedPool.footprint, { x: 160, y: 320, w: 96, h: 64 });
  assert.equal(untouchedPylon, pylon);
});

test('exact placements retime the step that made the building', () => {
  const events = [{ key: 'Gateway', found: true, actual_second: 60 }];
  const buildings = [{ building: 'Gateway', second: 52, footprint: { x: 0, y: 0, w: 128, h: 96 } }];
  assert.equal(buildOrderColumns(events, buildings)[0].step.actual_second, 60);
  assert.equal(buildOrderColumns(events, buildings, true)[0].step.actual_second, 52);
});

const fp = { x: 0, y: 0, w: 64, h: 64 };
const placed = (building, second) => ({ building, second, footprint: fp });

test('buildings no step names share one column per type', () => {
  const events = [{ key: 'Barracks', found: true, actual_second: 90 }];
  const columns = buildOrderColumns(events, [placed('Barracks', 90), placed('Supply Depot', 60), placed('Supply Depot', 80)]);
  assert.deepEqual(columns.map((c) => [c.step ? 'step' : c.building.building, c.buildings.length]), [['Supply Depot', 2], ['step', 1]]);
});

test('the budget keeps every step and folds supply before tech', () => {
  const events = [{ key: 'Barracks', found: true, actual_second: 300 }];
  const buildings = [placed('Barracks', 300), placed('Supply Depot', 10), placed('Missile Turret', 20), placed('Factory', 200), placed('Refinery', 30)];
  const { shown, folded } = budgetColumns(buildOrderColumns(events, buildings), 4);
  assert.deepEqual(shown.map((c) => c.building.building), ['Refinery', 'Factory', 'Barracks']);
  assert.deepEqual(folded.map((c) => c.building.building), ['Supply Depot', 'Missile Turret']);
});

test('a short opening is never folded', () => {
  const { folded } = budgetColumns(buildOrderColumns([], [placed('Pylon', 10)]), 4);
  assert.equal(folded.length, 0);
});
