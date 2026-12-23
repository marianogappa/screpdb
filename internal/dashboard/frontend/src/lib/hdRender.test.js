import test from 'node:test';
import assert from 'node:assert/strict';
import { pickUnit, unitBoxes } from './hdRender.js';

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
