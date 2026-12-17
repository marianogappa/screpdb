import test from 'node:test';
import assert from 'node:assert/strict';
import { buildSteps, doneOf, placedSteps, variation } from './boStory.js';

const t = Object.assign((k) => k, { server: (k, f) => f });
const forge = { key: 'Forge', subject: 'Forge', found: true, actual_second: 100, target_second: 76, tolerance_early_seconds: 5, tolerance_late_seconds: 5, build_time_seconds: 25 };
const stepOf = (event, reference = 'pro') => buildSteps(t, { feature_key: 'bo', events: [event] }, null, reference)[0];
const timing = { start: 101, low: 90, mid: 95, high: 99, moved: [{ name: 'Zealot', count: 2 }], why: { kind: 'lost', events: [] }, usual_why: { kind: 'steal', events: [] } };

test('a range made for the game replaces the fixed one, with its reason', () => {
  const step = stepOf({ ...forge, timing });
  assert.deepEqual([step.second, step.band, step.off, step.why.kind], [101, { lo: 90, hi: 99, mid: 95 }, 2, 'lost']);
  assert.deepEqual(variation([step]).extras, timing.moved);
});

test('against their own games a player keeps their usual range and the facts behind it', () => {
  const step = stepOf({ ...forge, usual_second: 80, usual_low_second: 78, usual_high_second: 84, timing }, 'player');
  assert.deepEqual([step.band.mid, step.why.kind, variation([step])], [80, 'steal', null]);
});

test('an item in range has no reason, and one no range fits has neither', () => {
  assert.equal(stepOf({ ...forge, timing: { ...timing, high: 105 } }).why, null);
  const unfit = stepOf({ ...forge, timing: { no_range: true, why: timing.why } });
  assert.deepEqual([unfit.band, unfit.verdict, unfit.why], [null, 'none', null]);
});

test('a later item follows the opening step that moved', () => {
  const row = { key: 'Goliath', kind: 'unit', subject: 'Goliath', reached: true, second: 300, pro: { low: 280, mid: 285, high: 290 } };
  const [step] = buildSteps(t, { events: [], later: { Goliath: { shift: 12 } } }, { rows: [row] }, 'pro');
  assert.deepEqual([step.band.hi, step.verdict], [302, 'in']);
});

test('items show when they were really placed and finished, judged by when they were ordered', () => {
  const event = { key: 'Forge', subject: 'Forge', found: true, actual_second: 80, target_second: 76, tolerance_early_seconds: 5, tolerance_late_seconds: 5, build_time_seconds: 25, placed_second: 84, done_second: 112 };
  const [forge] = buildSteps(t, { feature_key: 'bo', events: [event] }, null, 'pro');
  assert.deepEqual([forge.second, doneOf(forge), forge.verdict], [84, 112, 'in']);
  const [ordered] = buildSteps(t, { feature_key: 'bo', events: [{ ...event, placed_second: 0, done_second: 0 }] }, null, 'pro');
  assert.deepEqual([ordered.second, doneOf(ordered), ordered.verdict], [80, 105, 'in']);
});

test('the map marks buildings with the times of the timeline', () => {
  const steps = [{ id: 'bo-Forge', opening: true, subject: 'Forge', second: 84, build: 28 }, { id: 'ms-Nexus', opening: false, subject: 'Nexus', second: 90, build: 75 }];
  const marks = placedSteps(steps, [{ building: 'Forge', second: 80, build_seconds: 25 }, { building: 'Nexus', second: 90 }]);
  assert.deepEqual(marks.map((m) => [m.id, doneOf(m)]), [['bo-Forge', 112]]);
});
