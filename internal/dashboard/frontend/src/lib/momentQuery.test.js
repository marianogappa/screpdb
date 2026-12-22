import test from 'node:test';
import assert from 'node:assert/strict';
import { momentQuery, momentSecondOf } from './momentQuery.js';

test('a fight asks for every second of its loop and the area the loop films', () => {
  const event = { type: 'attack', second: 100, engine: { snapshot_second: 104, end_second: 110, region: { x: 1000, y: 1000, w: 400, h: 300 } } };
  const q = new URLSearchParams(momentQuery(event, 4096, 4096));
  assert.equal(momentSecondOf(event), 104);
  assert.ok(Number(q.get('from')) < 100);
  assert.ok(Number(q.get('to')) > 110);
  assert.deepEqual(['x', 'y', 'w', 'h'].map((k) => Number(q.get(k))), [600, 700, 1200, 900]);
});

test('an event with no loop asks only for its moment', () => {
  const q = new URLSearchParams(momentQuery({ type: 'expansion', second: 118 }, 4096, 4096));
  assert.deepEqual([...q.entries()], [['from', '118'], ['to', '118']]);
});
