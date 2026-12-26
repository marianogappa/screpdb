import test from 'node:test';
import assert from 'node:assert/strict';
import { SELECT_MOST, unitsInBox, unitsLike, observerTakesBack } from './unitSelect.js';

const MUTALISK = 43;
const OVERLORD = 42;
const HATCHERY = 131;
const MINERALS = 176;

const scene = (rows) => {
  const v = new DataView(new ArrayBuffer(rows.length * 16));
  const boxes = new Map();
  rows.forEach(([unit, type, owner, x, y, seen = 0xff], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint16(i * 16 + 2, type, true);
    v.setUint8(i * 16 + 4, owner);
    boxes.set(unit, { x0: x - 8, y0: y - 8, x1: x + 8, y1: y + 8, cx: x, cy: y, seen });
  });
  return { boxes, track: { frame: 0, stats: v } };
};
const everything = { x0: 0, y0: 0, x1: 1000, y1: 1000 };
const view = { x: 0, y: 0, w: 1000, h: 1000 };

test('a box selects up to twelve units of one player', () => {
  const rows = Array.from({ length: 15 }, (_, i) => [i + 1, MUTALISK, 0, 100 + i * 10, 100]);
  const s = scene([...rows, [40, MUTALISK, 1, 120, 100]]);
  const picked = unitsInBox({ ...s, rect: everything });
  assert.equal(picked.length, SELECT_MOST);
  assert.ok(!picked.includes(40));
  assert.deepEqual(unitsInBox({ ...s, rect: everything, prefer: 1 }), [40]);
});

test('a box never mixes a building with units, and takes one building', () => {
  const s = scene([[1, HATCHERY, 0, 100, 100], [2, HATCHERY, 0, 480, 500], [3, OVERLORD, 0, 300, 300], [4, MINERALS, 11, 500, 500]]);
  assert.deepEqual(unitsInBox({ ...s, rect: everything }), [3]);
  s.boxes.delete(3);
  assert.deepEqual(unitsInBox({ ...s, rect: everything }), [2]);
  assert.deepEqual(unitsInBox({ ...s, rect: { x0: 495, y0: 495, x1: 505, y1: 505 } }), [4]);
  assert.deepEqual(unitsInBox({ ...s, rect: { x0: 700, y0: 700, x1: 800, y1: 800 } }), []);
});

test('a box leaves out what the fog hides', () => {
  const s = scene([[1, MUTALISK, 0, 100, 100, 1], [2, MUTALISK, 0, 120, 100, 2]]);
  assert.deepEqual(unitsInBox({ ...s, rect: everything, fogMask: 2 }), [2]);
});

test('units like one are its type and owner in view, nearest first, and a building is alone', () => {
  const s = scene([
    [1, MUTALISK, 0, 500, 500], [2, MUTALISK, 0, 700, 500], [3, MUTALISK, 0, 520, 500],
    [4, MUTALISK, 1, 510, 500], [5, OVERLORD, 0, 505, 500], [6, MUTALISK, 0, 1500, 500],
    [7, HATCHERY, 0, 100, 100], [8, HATCHERY, 0, 200, 100],
  ]);
  assert.deepEqual(unitsLike({ ...s, unit: 1, view }), [1, 3, 2]);
  assert.deepEqual(unitsLike({ ...s, unit: 7, view }), [7]);
  const many = scene(Array.from({ length: 20 }, (_, i) => [i + 1, MUTALISK, 0, 100 + i, 100]));
  assert.equal(unitsLike({ ...many, unit: 1, view }).length, SELECT_MOST);
});

test('the Observer takes the unit box back once its camera moves on, or after a while', () => {
  const picked = { at: 1000, shot: 900 };
  assert.equal(observerTakesBack(picked, { at: 1100, shot: 900 }), false);
  assert.equal(observerTakesBack(picked, { at: 1030, shot: 1020 }), true);
  assert.equal(observerTakesBack(picked, { at: 1200, shot: 900 }), true);
});
