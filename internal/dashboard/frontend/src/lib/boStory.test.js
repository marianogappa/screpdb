import test from 'node:test';
import assert from 'node:assert/strict';
import { explainSteps, storyOf } from './boStory.js';

const late = (subject, kind = 'building') => ({ id: 'late', subject, kind, name: subject, second: 300, build: 10, band: { lo: 200, hi: 210, mid: 205 }, drift: 95, off: 90, verdict: 'off' });
const whyOf = (step, { extras = [], sightings = [], blocks = [] }) => explainSteps([step], storyOf({ extras, sightings, deaths: [], slack: [], blocks }, [step]))[0].why;
const bought = (second, name, cost = 100) => [second, name, cost, second + 20];

test('a sighting explains what was bought after it to fight it', () => {
  assert.equal(whyOf(late('Nexus'), { sightings: [[180, 'Zealot']], extras: [bought(190, 'Dragoon')] }).kind, 'saw');
});

[
  ['units bought before the sighting', [[260, 'Scourge']], [bought(240, 'Corsair')]],
  ['a building that cannot attack the base', [[180, 'Photon Cannon']], [bought(190, 'Marine')]],
  ['units that cannot hit what was seen', [[180, 'Zealot']], [bought(190, 'Corsair')]],
  ['units bought long after the sighting', [[100, 'Zealot']], [bought(190, 'Dragoon')]],
].forEach(([name, sightings, extras]) => test(`a sighting does not explain ${name}`, () => {
  assert.equal(whyOf(late('Nexus'), { sightings, extras }).kind, 'extra');
}));

test('a supply block delays units and not buildings', () => {
  const blocks = [[220, 240]];
  assert.equal(whyOf(late('Factory'), { blocks }), null);
  assert.equal(whyOf(late('Dragoon', 'unit'), { blocks }).kind, 'supply');
});

test('a sighting shows only the purchases that answer it', () => {
  const { events } = whyOf(late('Nexus'), { sightings: [[180, 'Zealot']], extras: [bought(170, 'Dragoon'), bought(190, 'Dragoon'), bought(230, 'Dragoon')] });
  assert.deepEqual(events.map((e) => [e.kind, e.second]), [['saw', 180], ['extra', 190], ['extra', 230]]);
});
