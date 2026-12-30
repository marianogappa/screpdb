import test from 'node:test';
import assert from 'node:assert/strict';
import { createByteCache } from './byteCache.js';

const of = (bytes) => async () => ({ bytes });

test('the least recently used goes first once over the budget', async () => {
  const cache = createByteCache(100, (v) => v.bytes);
  await cache.load('a', of(40));
  await cache.load('b', of(40));
  await cache.load('a', of(40));
  await cache.load('c', of(40));
  assert.deepEqual(['a', 'b', 'c'].map(cache.has), [true, false, true]);
});

test('one bigger than the budget is not kept, and one still loading is', async () => {
  const cache = createByteCache(50, (v) => v.bytes);
  let finish;
  const late = cache.load('late', () => new Promise((resolve) => { finish = resolve; }));
  await cache.load('big', of(60));
  assert.deepEqual(['late', 'big'].map(cache.has), [true, false]);
  finish({ bytes: 50 });
  await late;
  assert.equal(cache.has('late'), true);
});

test('a load that fails is tried again', async () => {
  const cache = createByteCache(50, (v) => v.bytes);
  await assert.rejects(cache.load('a', async () => { throw new Error('no'); }));
  assert.equal((await cache.load('a', of(1))).bytes, 1);
});
