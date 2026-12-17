import test from 'node:test';
import assert from 'node:assert/strict';

import { fitLanes, foldMarks, hatchTogether, inPhase, packLanes, phaseWindows, ticksBetween } from './timingRows.js';

const unit = (name, second, done, count = 1, playerId = 1) => ({ key: `unit:${name}`, kind: 'unit', name, playerId, second, done, count });

test('a game has only the phases it went through', () => {
  assert.deepEqual(phaseWindows({ duration_seconds: 900, early_game_ends_at_second: 300, mid_game_ends_at_second: 700 }),
    [{ phase: 'early', from: 0, to: 300 }, { phase: 'mid', from: 300, to: 700 }, { phase: 'late', from: 700, to: 900 }]);
  assert.deepEqual(phaseWindows({ duration_seconds: 400 }), [{ phase: 'early', from: 0, to: 400 }]);
  assert.deepEqual(phaseWindows({ duration_seconds: 900, mid_game_ends_at_second: 700 }).map((w) => w.phase), ['early', 'late']);
});

test('a unit belongs to the phase it was started in, as in the composition bars', () => {
  const game = { duration_seconds: 900, early_game_ends_at_second: 300 };
  assert.ok(inPhase(game, 'early')(unit('Marine', 295, 310)));
  assert.ok(!inPhase(game, 'mid')(unit('Marine', 295, 310)));
  assert.ok(inPhase(game, '')(unit('Marine', 295, 310)));
});

test('Zerg units started in the same second hatch together, other races never join', () => {
  const zerg = (pid) => pid === 1;
  const larvae = [unit('Mutalisk', 331, 357), unit('Mutalisk', 331, 358), unit('Mutalisk', 334, 361)];
  assert.deepEqual(hatchTogether(larvae, zerg).map((p) => [p.count, p.second, p.done]), [[2, 331, 358], [1, 334, 361]]);
  assert.deepEqual(hatchTogether([unit('Zergling', 100, 118, 2)], zerg).map((p) => p.count), [2]);
  assert.equal(hatchTogether([unit('Goliath', 510, 535, 1, 2), unit('Goliath', 510, 535, 1, 2)], zerg).length, 2);
  assert.equal(larvae[0].count, 1);
});

test('spans that touch take different lanes, and a free lane is used again', () => {
  assert.deepEqual(packLanes([[0, 10], [5, 15], [12, 20]]), [0, 1, 0]);
});

const layout = (room) => ({ room, laneHeight: (scale) => 20 * scale, spanOf: (p) => [p.second, p.done] });

test('unit types share lanes, at full size when they fit', () => {
  const fit = fitLanes([unit('Medic', 200, 220), unit('Marine', 100, 115), unit('Marine', 105, 120)], layout(40));
  assert.equal(fit.scale, 1);
  assert.deepEqual(fit.placed.map((m) => [m.p.name, m.lane]), [['Marine', 0], ['Marine', 1], ['Medic', 0]]);
});

test('marks shrink to fit, then what has no lane is left over', () => {
  const five = [1, 2, 3, 4, 5].map((n) => unit('Goliath', 100 + n, 125 + n));
  assert.equal(fitLanes(five, layout(80)).scale, 0.8);
  const tight = fitLanes(five, layout(36));
  assert.deepEqual([tight.scale, tight.lanes, tight.placed.length, tight.leftover.length], [0.6, 3, 2, 3]);
  assert.equal(fitLanes(five, layout(Infinity)).scale, 1);
  assert.equal(fitLanes([], layout(80)).lanes, 0);
});

test('left over marks that finish close together fold into one count', () => {
  const groups = foldMarks([unit('Goliath', 100, 125), unit('Zergling', 110, 130, 2), unit('Goliath', 300, 325)], (s) => s, 30);
  assert.deepEqual(groups.map((g) => [g.count, g.second, g.done]), [[3, 100, 130], [1, 300, 325]]);
});

test('ticks get sparser as the time they cover grows', () => {
  assert.deepEqual(ticksBetween(345, 450, 1000), [360, 390, 420, 450]);
  assert.equal(ticksBetween(0, 2640, 1000)[1], 300);
});
