import test from 'node:test';
import assert from 'node:assert/strict';
import { soundMix, soundsBetween } from './hdSound.js';

test('soundsBetween takes the frames after one up to another', () => {
  const sounds = [{ frame: 1, id: 1 }, { frame: 3, id: 2 }, { frame: 3, id: 3 }, { frame: 7, id: 4 }];
  assert.deepEqual(soundsBetween(sounds, 1, 3).map((s) => s.id), [2, 3]);
  assert.deepEqual(soundsBetween(sounds, -1, 0), []);
  assert.deepEqual(soundsBetween(sounds, -1, 9).map((s) => s.id), [1, 2, 3, 4]);
});

test('soundMix is loud in the middle of the screen and fades off it', () => {
  const view = { x: 0, y: 0, w: 640, h: 480 };
  assert.deepEqual(soundMix(320, 240, view, 100), { gain: 1, pan: 0 });
  assert.equal(soundMix(320, 240, view, 50).gain, 0.5);
  const right = soundMix(640, 240, view, 100);
  assert.ok(right.gain > 0.5 && right.gain < 1);
  assert.equal(right.pan, 0.7);
  assert.equal(soundMix(3000, 240, view, 100).gain, 0);
  assert.deepEqual(soundMix(-32768, -32768, view, 100, true), { gain: 1, pan: 0 }, 'an advisor is heard everywhere');
});
