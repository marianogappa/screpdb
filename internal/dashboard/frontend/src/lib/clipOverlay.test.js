import test from 'node:test';
import assert from 'node:assert/strict';
import { overlaySpec, tollAt, tollIcon } from './clipOverlay.js';

const death = (frame, type, killerType, x = 100) => ({ frame, type, killer: 2, owner: 1, killerType, x, y: 100 });
const frames = (n) => new Array(n).fill([]);
const focus = { x: 0, y: 0, w: 640, h: 640 };

test('a raid counts the workers it killed near its focus', () => {
  const event = { type: 'zergling_runby', second: 0, engine: { subject: { slot: 2 }, focus } };
  const clip = { frames: frames(100), deaths: [death(10, 41, 37), death(20, 37, 37), death(30, 41, 37), death(40, 41, 37, 5000)] };
  const spec = overlaySpec(event);
  assert.equal(tollAt(clip, spec, 5), 0);
  assert.equal(tollAt(clip, spec, 99), 2);
  assert.equal(overlaySpec({ ...event, type: 'elevator' }), null);
});

test('a play counts only what its own units killed', () => {
  const at = (type, deaths) => tollAt({ frames: frames(50), deaths }, overlaySpec({ type, second: 0, engine: { subject: { slot: 2 } } }), 49);
  assert.equal(at('mine_blast', [death(5, 37, 13), death(6, 37, 13), death(7, 37, 2)]), 2);
  assert.equal(at('reaver_drop', [death(5, 64, 85), death(6, 65, 83), death(7, 64, 11)]), 2);
  assert.equal(at('eraser', [death(5, 43, 9), death(6, 43, 1)]), 1);
  assert.equal(at('broodlings', [death(5, 5, 45), death(6, 1, 45), death(7, 3, 45)]), 2);
});

test('a Maelstrom counts the Mutalisks that died once it landed', () => {
  const spec = overlaySpec({ type: 'maelstrom', second: 1, engine: { subject: { slot: 2 } } });
  const clip = { from: 0, frames: frames(100), deaths: [death(10, 43, 0), death(30, 43, 0), death(40, 37, 0)] };
  assert.equal(tollAt(clip, spec, 99), 1);
});

test('a drop counts the kills of the units its transports carried', () => {
  const stats = new DataView(new ArrayBuffer(16));
  stats.setUint16(0, 7, true);
  stats.setUint8(4, 2);
  const cargo = new DataView(new ArrayBuffer(8));
  cargo.setUint16(0, 7, true);
  cargo.setUint16(2, 32, true);
  const spec = overlaySpec({ type: 'drop', second: 0, engine: { subject: { slot: 2 } } });
  const clip = { frames: frames(50), tracks: [{ frame: 0, stats, cargo }], deaths: [death(5, 64, 32), death(6, 64, 0)] };
  assert.equal(tollAt(clip, spec, 49), 1);
});

test('broodlings and irradiates count with their spell icon, the rest with the skull', () => {
  const spec = (type) => overlaySpec({ type, engine: { subject: { slot: 0 } } });
  assert.match(tollIcon(spec('broodlings')), /Spawn%20Broodlings/);
  assert.match(tollIcon(spec('eraser')), /Irradiate/);
  assert.equal(tollIcon(spec('reaver_drop')), null);
});
