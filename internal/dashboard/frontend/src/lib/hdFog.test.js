import test from 'node:test';
import assert from 'node:assert/strict';
import { FOG_EXPLORED, FOG_HIDDEN, FOG_SEEN, createFog } from './hdFog.js';

const changes = (...tiles) => Uint8Array.from(tiles.flatMap(([i, vis, exp]) => [i & 255, i >> 8, vis, exp]));
const tracks = [
  { frame: 0, fog: changes([0, 0b01, 0b01], [3, 0b10, 0b10]) },
  { frame: 8, fog: changes([0, 0, 0b01]) },
];

test('createFog shades what the player sees, has seen and never saw', () => {
  const fog = createFog(2, 2, 1);
  assert.equal(fog.at(tracks, 0), true);
  assert.deepEqual([...fog.shade], [FOG_SEEN, FOG_HIDDEN, FOG_HIDDEN, FOG_HIDDEN]);
  assert.equal(fog.sees(10, 10), true);
  assert.equal(fog.sees(40, 40), false);
  assert.equal(fog.at(tracks, 7), false);
  fog.at(tracks, 8);
  assert.equal(fog.shade[0], FOG_EXPLORED);
  assert.equal(fog.explored(10, 10), true, 'out of sight is still explored');
  assert.equal(fog.explored(40, 40), false);
  assert.equal(fog.at(tracks, 12), false);
});

test('createFog starts over to go back', () => {
  const fog = createFog(2, 2, 2);
  fog.at(tracks, 9);
  fog.at(tracks, 3);
  assert.deepEqual([...fog.shade], [FOG_HIDDEN, FOG_HIDDEN, FOG_HIDDEN, FOG_SEEN]);
});
