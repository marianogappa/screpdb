import test from 'node:test';
import assert from 'node:assert/strict';
import { openerSpot } from './openerCard.js';

const track = (dots) => ({ frame: 0, dots: new Uint8Array(dots.flat()) });

test('openerSpot sits on the side of the base away from its minerals', () => {
  const minerals = [[20, 8, 2, 1, 11], [20, 10, 2, 1, 11], [20, 12, 2, 1, 11]];
  const s = openerSpot({ tracks: [track(minerals)] }, { x: 16 * 32, y: 10 * 32 });
  assert.ok(s.x < 16 * 32, 'left of the base, minerals are to its right');
  assert.equal(s.ax, -1);
  assert.equal(s.ay, -0.5);
});

test('openerSpot ignores far resources and players, and falls back to the right', () => {
  const s = openerSpot({ tracks: [track([[90, 90, 2, 1, 11], [17, 10, 4, 3, 0]])] }, { x: 16 * 32, y: 10 * 32 });
  assert.ok(s.x > 16 * 32);
  assert.equal(s.ax, 0);
});

test('openerSpot measures from the town hall, not the base point', () => {
  const stats = new DataView(new ArrayBuffer(16));
  stats.setUint16(0, 5, true);
  stats.setUint16(2, 106, true);
  const minerals = [[30, 10, 2, 1, 11]];
  const clip = { frames: [[{ unit: 5, x: 20 * 32, y: 10 * 32 }]], tracks: [{ frame: 0, dots: new Uint8Array(minerals.flat()), stats }] };
  const s = openerSpot(clip, { x: 26 * 32, y: 10 * 32 });
  assert.ok(Math.abs(s.x - (20 * 32 - 6 * 32)) < 1);
});
