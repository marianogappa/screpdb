import test from 'node:test';
import assert from 'node:assert/strict';
import { flashAt } from './hdClip.js';
import { creepQuads, healthBars, pickUnit, unitBoxes, warpFill } from './hdRender.js';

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
  assert.deepEqual(boxes.get(3), { x0: 96, y0: 96, x1: 104, y1: 104, cx: 100, cy: 100, seen: undefined });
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

test('a building warping in is filled from the warp texture frame of its step, at the art\'s own scale', () => {
  const warp = { tex: { diffuse: 'warp' }, anim: { texW: 1000, texH: 1000, frames: [{ x: 0, y: 0 }, { x: 800, y: 4 }] } };
  const fill = warpFill({ tex: { diffuse: 'gateway' } }, warp, 1, { w: 500, h: 400 });
  assert.deepEqual(fill.tex, { diffuse: 'gateway', team: 'warp' });
  assert.deepEqual(fill.corners, [[0.4, 0.002, 0], [0.65, 0.202, 0]]);
});

test('the warp in flash starts near white and fades to nothing', () => {
  const steps = Array.from({ length: 16 }, (_, i) => flashAt(48 + i));
  assert.ok(steps[0] > 0.9 && steps[15] < 0.02 && steps.every((v, i) => !i || v < steps[i - 1]));
  assert.equal(flashAt(64), 0);
});

test('creepQuads draws runs of creep from the repeating ground and edges from their own frame, in view only', () => {
  const shown = { rows: [{ tx: 5, ty: 2, n: 6 }, { tx: 90, ty: 90, n: 3 }], edges: [{ tx: 4, ty: 2, look: 3 }] };
  const quads = creepQuads(shown, { ground: { w: 128, h: 128 }, edges: { w: 1152, h: 32 } }, { x: 0, y: 0, w: 960, h: 720 });
  assert.equal(quads.length, 2);
  assert.deepEqual(quads[0], { edge: false, x0: 160, y0: 64, x1: 352, y1: 96, u0: 0.25, v0: 0.5, u1: 1.75, v1: 0.75 });
  assert.deepEqual([quads[1].edge, quads[1].x0, quads[1].u0 * 1152, quads[1].u1 * 1152], [true, 128, 64.5, 95.5]);
  assert.equal(creepQuads(shown, { ground: { w: 128, h: 128 }, edges: null }, { x: 0, y: 0, w: 960, h: 720 }).length, 1);
});
