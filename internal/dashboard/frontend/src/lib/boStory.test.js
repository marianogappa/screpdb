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

const lateItem = (name, second, off, events) => ({ key: name, subject: name, found: true, actual_second: second, build_time_seconds: 20, timing: { start: second, low: second - off - 4, mid: second - off - 2, high: second - off, why: { kind: events[0].kind, events } } });
const span = (kind, second, end, name) => ({ kind, second, done: end, end, name });
const lostScvs = (second, count) => ({ kind: 'lost', second, done: second, end: second, units: [{ name: 'SCV', count }] });
const explainedOf = (...events) => buildSteps(t, { events }, null, 'pro').map((s) => [s.subject, s.off, Boolean(s.why)]);

test('one cause is explained on the first step it delays', () => {
  assert.deepEqual(explainedOf(
    lateItem('Starport', 220, 13, [lostScvs(184, 4)]),
    lateItem('Wraith', 260, 10, [lostScvs(184, 4)]),
    lateItem('Engineering Bay', 300, 24, [lostScvs(184, 4), lostScvs(270, 1)]),
    lateItem('Academy', 340, 30, [lostScvs(184, 4), lostScvs(310, 9)]),
  ), [['Starport', 13, true], ['Wraith', 10, false], ['Engineering Bay', 24, false], ['Academy', 30, true]]);
});

test('a step held up by a late building keeps only its seconds once that building is explained', () => {
  const core = [span('building', 280, 335, 'Cybernetics Core')];
  const steps = (gateway) => explainedOf(gateway, lateItem('Stargate', 336, 60, core), lateItem('Corsair', 384, 62, [...core, span('building', 335, 382, 'Stargate')]));
  assert.deepEqual(steps(lateItem('Forge', 100, 8, [span('minerals', 92, 100)])).map((s) => s[2]), [true, true, false]);
  assert.deepEqual(explainedOf(lateItem('Factory', 180, 6, [span('gasShort', 170, 180)]), lateItem('Starport', 300, 90, [span('building', 210, 300, 'Factory')])).map((s) => s[2]), [true, true]);
  assert.deepEqual(explainedOf(lateItem('Factory', 180, 50, [span('gasShort', 130, 180)]), lateItem('Starport', 240, 45, [span('building', 195, 240, 'Factory')])).map((s) => s[2]), [true, false]);
});

test('a miss too small to name does not count as explained, and separate stretches of the same trouble do', () => {
  assert.deepEqual(explainedOf(lateItem('Depot', 60, 3, [span('minerals', 50, 60)]), lateItem('Barracks', 64, 9, [span('minerals', 50, 64)]), lateItem('Refinery', 120, 9, [span('minerals', 110, 120)])).map((s) => s[2]), [true, true, true]);
});

test("a plan's Hatcheries leave out the ones the opening times, however close", () => {
  const hatch = (key, second) => ({ key, subject: 'Hatchery', found: true, actual_second: second, build_time_seconds: 75 });
  const row = (n, second) => ({ key: `hatchery:${n}`, kind: 'building', subject: 'Hatchery', reached: true, second, build_seconds: 75 });
  const steps = buildSteps(t, { feature_key: 'bo', events: [hatch('Hatchery', 108), hatch('Third Hatchery', 143)] }, { rows: [row(2, 108), row(3, 143), row(4, 166)] }, 'pro');
  assert.deepEqual(steps.map((s) => s.id), ['bo-Hatchery', 'bo-Third Hatchery', 'ms-hatchery:4']);
});

test('opening steps are named in the reader\'s language, like the later steps', () => {
  const ko = Object.assign((k) => k, { server: (k, f) => ({ 'server.name.supply_depot': '서플라이', 'server.name.spawning_pool': '스포닝 풀' }[k] ?? f) });
  const names = buildSteps(ko, { feature_key: 'bo', events: [{ ...forge, key: 'Supply Depot', subject: 'Supply Depot' }, { ...forge, key: 'Spawning Pool', subject: 'Spawning Pool' }, forge] }, null, 'pro').map((s) => s.name);
  assert.deepEqual(names.sort(), ['Forge', '서플라이', '스포닝 풀'].sort());
  const en = buildSteps(t, { feature_key: 'bo', events: [{ ...forge, key: 'Supply Depot', subject: 'Supply Depot' }] }, null, 'pro');
  assert.equal(en[0].name, 'Depot');
});
