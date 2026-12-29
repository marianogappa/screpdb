import test from 'node:test';
import assert from 'node:assert/strict';
import { COUNT_HOLD, COUNT_SHOWN, ENGAGED, NEW_FIGHT, createAirGroups } from './airGroups.js';

const MUTALISK = 43;
const MARINE = 0;
const CARRIER = 72;
const HATCHERY = 131;
const FRAMES = 700;
const SAMPLE = 10;
const view = { x: 0, y: 0, w: 640, h: 480 };
const range = (from, to) => Array.from({ length: to - from + 1 }, (_, i) => from + i);

const always = () => true;
const never = () => false;

const stats = (rows) => {
  const v = new DataView(new ArrayBuffer(rows.length * 16));
  rows.forEach(([unit, type, owner, hp], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint16(i * 16 + 2, type, true);
    v.setUint8(i * 16 + 4, owner);
    v.setUint16(i * 16 + 6, hp, true);
  });
  return v;
};

// clipOf is a clip whose units ([unit, type, owner, diesAt]) stand at at(frame), beside an enemy Hatchery that loses
// hit points on the samples where hits(frame).
const HATCH = 900;
const clipOf = (units, selections, { at = () => ({ x: 100, y: 100 }), seen = 0xff, hits = always, hatch = { x: 200, y: 100 } } = {}) => ({
  from: 1000,
  selections: selections.map(([frame, owner, picked]) => ({ frame, owner, units: picked })),
  unitTypes: new Map([[MUTALISK, { name: 'Mutalisk' }], [CARRIER, { name: 'Carrier' }]]),
  tracks: range(0, FRAMES / SAMPLE).map((i) => ({ frame: i * SAMPLE, stats: stats([...units.filter((u) => !(u[3] <= i * SAMPLE)).map(([u, type, owner]) => [u, type, owner, 100]), [HATCH, HATCHERY, 1, 1250 - range(1, i).filter((k) => hits(k * SAMPLE)).length]]) })),
  frames: range(0, FRAMES).map((f) => units.filter((u) => !(u[3] <= f)).map(([unit]) => ({ unit, ...at(f), seen })).concat({ unit: HATCH, ...hatch, seen: 0xff })),
});

// shownRuns plays the clip and lists each stretch a count was up: [count, first frame, frames].
const shownRuns = (clip, fogMask = 0, from = 0) => {
  const groups = createAirGroups();
  const runs = [];
  for (let f = from; f < FRAMES; f += 1) {
    for (const g of groups.at(clip, f, view, fogMask)) {
      const run = runs.find((r) => r.key === `${g.key}:${g.count}` && r.first + r.frames === f);
      if (run) run.frames += 1;
      else runs.push({ key: `${g.key}:${g.count}`, count: g.count, first: f, frames: 1 });
    }
  }
  return runs.map((r) => [r.count, r.first, r.frames]);
};
const mutas = (n, owner = 0, from = 1) => range(from, from + n - 1).map((u) => [u, MUTALISK, owner]);

test('a group is counted once for a second, however often its player selects it', () => {
  const eight = range(1, 8);
  const clip = clipOf([...mutas(8), [50, MARINE, 0]], [[0, 0, eight], [60, 0, [50]], [90, 0, eight], [120, 0, [...eight].reverse()]]);
  assert.deepEqual(shownRuns(clip), [[8, COUNT_HOLD, COUNT_SHOWN]]);
});

test('it is counted again when units join it or die, even unselected', () => {
  const units = [...mutas(8).map((u, i) => (i < 2 ? [...u, 200] : u)), [9, MUTALISK, 0], [50, MARINE, 0]];
  const clip = clipOf(units, [[0, 0, range(1, 8)], [100, 0, range(1, 9)], [150, 0, [50]]]);
  assert.deepEqual(shownRuns(clip).map((r) => r[0]), [8, 9, 7]);
});

test('two hotkeyed groups keep their own counts, and a few pulled out of one change nothing', () => {
  const units = mutas(16);
  const big = range(1, 12);
  const small = range(13, 16);
  const clip = clipOf(units, [[0, 0, big], [60, 0, small], [120, 0, big], [150, 0, small], [180, 0, range(1, 3)], [210, 0, big]]);
  assert.deepEqual(shownRuns(clip).map((r) => r[0]), [12, 4]);
});

test('it waits until the group comes into view', () => {
  const clip = clipOf(mutas(6), [[0, 0, range(1, 6)]], { at: (f) => ({ x: f < 200 ? 750 : 500, y: 100 }), hatch: { x: 620, y: 100 } });
  assert.deepEqual(shownRuns(clip), [[6, 200, COUNT_SHOWN]]);
});

test('too few units, units on the ground and units in the fog are not counted', () => {
  assert.deepEqual(shownRuns(clipOf(mutas(2), [[0, 0, [1, 2]]])), []);
  assert.deepEqual(shownRuns(clipOf(range(1, 9).map((u) => [u, MARINE, 0]), [[0, 0, range(1, 9)]])), []);
  assert.deepEqual(shownRuns(clipOf(mutas(6), [[0, 0, range(1, 6)]], { seen: 1 }), 2), []);
  assert.deepEqual(shownRuns(clipOf([[1, CARRIER, 0], [2, CARRIER, 0]], [[0, 0, [1, 2]]])).map((r) => r[0]), [2]);
});

test('a jump in the game starts over, from what is selected there', () => {
  const clip = clipOf(mutas(6), [[0, 0, range(1, 6)]]);
  assert.deepEqual(shownRuns(clip, 0, 300), [[6, 300 + COUNT_HOLD, COUNT_SHOWN]]);
});

test('a group flying about, or far from the fighting, is not counted', () => {
  assert.deepEqual(shownRuns(clipOf(mutas(6), [[0, 0, range(1, 6)]], { hits: never })), []);
  assert.deepEqual(shownRuns(clipOf(mutas(6), [[0, 0, range(1, 6)]], { hatch: { x: 600, y: 100 } })), []);
});

test('it is counted as it engages, and not again between hits of the same fight', () => {
  const clip = clipOf(mutas(6), [[0, 0, range(1, 6)]], { hits: (f) => f === 200 || f === 200 + NEW_FIGHT - SAMPLE });
  assert.deepEqual(shownRuns(clip), [[6, 200, COUNT_SHOWN]]);
});

test('its next fight counts it again', () => {
  const next = Math.ceil((200 + NEW_FIGHT) / SAMPLE + 1) * SAMPLE;
  const clip = clipOf(mutas(6), [[0, 0, range(1, 6)]], { hits: (f) => f === 200 || f === next });
  assert.deepEqual(shownRuns(clip), [[6, 200, COUNT_SHOWN], [6, next, COUNT_SHOWN]]);
});

test('a loss once the fight is over waits for the next one', () => {
  const units = mutas(8).map((u, i) => (i < 2 ? [...u, 200 + ENGAGED + 50] : u));
  assert.deepEqual(shownRuns(clipOf(units, [[0, 0, range(1, 8)]], { hits: (f) => f === 200 })).map((r) => r[0]), [8]);
});
