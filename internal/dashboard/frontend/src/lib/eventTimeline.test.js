import test from 'node:test';
import assert from 'node:assert/strict';
import { iconTicks, tickPriority } from './eventTimeline.js';

test('tickPriority puts turning points and insights over fights and phase markers', () => {
  const why = tickPriority({ event: { type: 'attack', why: true } });
  const insight = tickPriority({ event: { type: 'eraser' } });
  const big = tickPriority({ event: { type: 'attack', outcome: { workers: 9 } } });
  const small = tickPriority({ event: { type: 'attack' } });
  const phase = tickPriority({ phase: 'mid' });
  assert.ok(why > insight && insight > big && big > small && small > phase);
});

test('iconTicks gives close stops one icon, the selected one always', () => {
  const stops = [
    { key: 'a', second: 100, event: { type: 'expansion' } },
    { key: 'b', second: 101, event: { type: 'eraser' } },
    { key: 'c', second: 500, event: { type: 'attack' } },
  ];
  assert.deepEqual([...iconTicks(stops, 1000, 1000, 20, '')].sort(), ['b', 'c']);
  assert.deepEqual([...iconTicks(stops, 1000, 1000, 20, 'a')].sort(), ['a', 'c']);
  assert.equal(iconTicks(stops, 0, 1000, 20, '').size, 0);
});
