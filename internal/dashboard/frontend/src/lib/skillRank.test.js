import test from 'node:test';
import assert from 'node:assert/strict';
import { divergeOf, spreadShares, tugOf } from './skillRank.js';

test('the worst player sits on the left edge and the best on the right', () => {
  assert.deepEqual(spreadShares([0.4, 3.6, 2.0]), [0, 1, 0.5]);
});

test('players keep their distances between the edges', () => {
  const shares = spreadShares([1, 1.5, 3]);
  assert.deepEqual(shares, [0, 0.25, 1]);
});

test('players who all sit together go to the middle', () => {
  assert.deepEqual(spreadShares([2, 2, 2]), [0.5, 0.5, 0.5]);
  assert.deepEqual(spreadShares([1.3]), [0.5]);
  assert.deepEqual(spreadShares([]), []);
});

test('a tug bar grows toward the player ahead, in proportion to the lead', () => {
  assert.deepEqual(tugOf(1, 1.75), { side: 'right', share: 0.25 });
  assert.deepEqual(tugOf(2, 1.25), { side: 'left', share: 0.25 });
});

test('a tug bar stops at the end of its half however wide the lead', () => {
  assert.deepEqual(tugOf(0, 4), { side: 'right', share: 0.5 });
});

test('level players pull no bar', () => {
  assert.equal(tugOf(2, 2).share, 0);
});

test('a team game bar grows from the game average, on the tug scale', () => {
  const bars = divergeOf([1, 1.5, 2]);
  assert.deepEqual(bars.map((b) => b.share), [-2 / 3, 0, 2 / 3]);
});

test('a team game bar stops at the end of its half however far ahead', () => {
  assert.equal(divergeOf([0, 0, 4])[2].share, 1);
});

test('only the player ahead of everyone is marked first', () => {
  assert.deepEqual(divergeOf([1, 3, 2]).map((b) => b.top), [false, true, false]);
  assert.deepEqual(divergeOf([3, 3, 2]).map((b) => b.top), [true, true, false]);
});

test('players who all sit together pull no bar and nobody is first', () => {
  assert.deepEqual(divergeOf([2, 2, 2]), [{ share: 0, top: false }, { share: 0, top: false }, { share: 0, top: false }]);
  assert.deepEqual(divergeOf([]), []);
});
