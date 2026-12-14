import test from 'node:test';
import assert from 'node:assert/strict';

import { armyClusters, reasonStart, reasonUnits, finishedRange, milestoneDomain, milestoneTicks, milestoneVerdict, unitShortName, upgradeShortName } from './milestoneLanes.js';

test('milestoneVerdict judges against the middle half of the range', () => {
  const range = { low: 100, mid: 120, high: 140 };
  assert.equal(milestoneVerdict(90, range), 'earlier');
  assert.equal(milestoneVerdict(120, range), 'onPace');
  assert.equal(milestoneVerdict(150, range), 'later');
  assert.equal(milestoneVerdict(150, null), 'unjudged');
});

test('finishedRange moves an order time range to when the thing finished', () => {
  assert.deepEqual(finishedRange({ low: 100, mid: 120, high: 140, games: 9 }, 25), { low: 125, mid: 145, high: 165 });
  assert.equal(finishedRange(null, 25), null);
});

test('milestoneDomain spans orders, finishes, the opponent and the shown range in whole minutes', () => {
  const rows = [
    { reached: true, second: 190, build_seconds: 75, opponent: { reached: true, second: 150, build_seconds: 75 }, pro: { low: 180, mid: 190, high: 200 } },
    { reached: false, second: 0, build_seconds: 25, pro: { low: 550, mid: 570, high: 600 } },
  ];
  assert.deepEqual(milestoneDomain(rows, (row) => row.pro), [120, 660]);
  assert.deepEqual(milestoneDomain([], (row) => row.pro), [0, 60]);
  assert.deepEqual(milestoneTicks(120, 240), [120, 180, 240]);
});

test('upgradeShortName keeps only the effect in parentheses', () => {
  assert.equal(upgradeShortName('Gravitic Drive (Shuttle Speed)'), 'Shuttle Speed');
  assert.equal(upgradeShortName('안테나 (오버로드 시야)'), '오버로드 시야');
  assert.equal(upgradeShortName('Tank Siege Mode'), 'Tank Siege Mode');
});

test('unitShortName drops the mode in parentheses', () => {
  assert.equal(unitShortName('Siege Tank (Tank Mode)'), 'Siege Tank');
  assert.equal(unitShortName('Mutalisk'), 'Mutalisk');
});

test('reasonUnits groups events by unit, most frequent first', () => {
  const units = reasonUnits([{ unit: 'Drone', second: 200 }, { unit: 'Hatchery', second: 250 }, { unit: 'Drone', second: 205 }]);
  assert.deepEqual(units.map((u) => [u.unit, u.count, u.seconds]), [['Drone', 2, [200, 205]], ['Hatchery', 1, [250]]]);
  const split = reasonUnits([{ unit: 'Bunker', second: 159, opponent: true }, { unit: 'Bunker', second: 200, killed: true }]);
  assert.deepEqual(split.map((u) => [u.opponent, u.killed]), [[true, false], [false, true]]);
});

test('reasonStart is the earliest thing a reason shows', () => {
  assert.equal(reasonStart({ events: [{ second: 200 }], spans: [[150, 170]] }), 150);
  assert.equal(reasonStart({ series: [[120, 5, 3], [135, 6, 3]] }), 120);
});

test('armyClusters merges production close in time into one picture', () => {
  const clusters = armyClusters([{ unit: 'Zergling', seconds: [126, 126, 130, 160, 161] }]);
  assert.deepEqual(clusters.map((c) => [c.start, c.end, c.count]), [[126, 130, 3], [160, 161, 2]]);
});

