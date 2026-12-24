import test from 'node:test';
import assert from 'node:assert/strict';
import { healthBars, pickUnit, unitBoxes } from './hdRender.js';

const art = new Map([[1, { anim: { grpW: 64, grpH: 64, frames: [{ xOff: 16, yOff: 16, w: 32, h: 32 }] } }]]);

test('unitBoxes covers each unit\'s images but not its shadow, and pickUnit takes the nearest', () => {
  const clip = {
    frames: [[
      { image: 1, frame: 0, x: 100, y: 100, modifier: 10, unit: 3 },
      { image: 1, frame: 0, x: 100, y: 100, modifier: 0, unit: 3 },
      { image: 1, frame: 0, x: 104, y: 100, modifier: 0, unit: 4 },
      { image: 1, frame: 0, x: 300, y: 300, modifier: 0, unit: 0 },
    ]],
  };
  const boxes = unitBoxes(clip, 0, art);
  assert.deepEqual([...boxes.keys()], [3, 4]);
  assert.deepEqual(boxes.get(3), { x0: 96, y0: 96, x1: 104, y1: 104, cx: 100, cy: 100 });
  assert.equal(pickUnit(boxes, 99, 100), 3);
  assert.equal(pickUnit(boxes, 106, 100), 4);
  assert.equal(pickUnit(boxes, 300, 300), 0);
});

test('healthBars stacks shields, hit points and energy in cells two pixels wide, lit from the left', () => {
  const quads = healthBars({ width: 22, hp: 0.5, shields: 1, energy: 0 }, 100, 50);
  const boxes = quads.filter((q) => q[4].every((c) => c === 0));
  assert.deepEqual(boxes.map((q) => q.slice(0, 4)), [[89, 50, 111, 55], [89, 54, 111, 59], [89, 58, 111, 63]]);
  const cells = quads.filter((q) => !q[4].every((c) => c === 0));
  assert.equal(cells.length, 21);
  assert.deepEqual(cells[0].slice(0, 4), [90, 51, 92, 54]);
  const hp = cells.slice(7, 14);
  assert.equal(hp.filter((q) => q[4] !== hp[6][4]).length, 4);
  assert.ok(cells.slice(14).every((q) => q[4] === cells[20][4]));
  assert.deepEqual(healthBars({ width: 3, hp: 1 }, 0, 0), []);
});
