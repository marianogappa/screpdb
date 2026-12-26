import test from 'node:test';
import assert from 'node:assert/strict';
import { splitOpeners } from './openerStops.js';

const openers = { type: 'bo_openers', second: 0, build_orders: [{ player_id: 1, build_order: '9 Pool' }, { player_id: 2, build_order: '1 Gate Core' }] };
const start = (id, x, y) => ({ type: 'player_start', actor: { player_id: id, name: `p${id}` }, base: { name: '7', center: { x, y } } });

test('splitOpeners gives each player their own opener at their base', () => {
  const out = splitOpeners(openers, [start(2, 3900, 200), start(1, 124, 3836)], 4096, 4096);
  assert.equal(out.length, 2);
  assert.deepEqual(out[0].build_orders, [{ player_id: 2, build_order: '1 Gate Core' }]);
  assert.deepEqual(out[0].engine.region, { x: 2496, y: 0, w: 1600, h: 1200 });
  assert.deepEqual(out[1].engine.clip_seconds, [0, 4]);
  assert.equal(out[1].actor.player_id, 1);
});

test('splitOpeners keeps one event without start places and names a player with no opener', () => {
  assert.deepEqual(splitOpeners(openers, [], 4096, 4096), [openers]);
  assert.deepEqual(splitOpeners(null, [start(1, 0, 0)], 4096, 4096), []);
  const out = splitOpeners({ ...openers, build_orders: [] }, [start(3, 100, 100)], 4096, 4096);
  assert.deepEqual(out[0].build_orders, [{ player_id: 3, name: 'p3', color: undefined, start_location: '7' }]);
});
