import test from 'node:test';
import assert from 'node:assert/strict';
import { STOPPED_SHOWN, stoppedResearch } from './stoppedResearch.js';

const list = [
  { player_id: 1, kind: 'research', research: 'Tank Siege Mode', level: 0, x: 500, y: 500, frame: 1000, destroyed: true },
  { player_id: 2, kind: 'upgrade', research: 'Protoss Ground Weapons', level: 2, x: 3000, y: 500, frame: 1000, destroyed: false },
];
const clip = { from: 900, slots: new Map([[1, 0], [2, 3]]) };
const at = (frame, x) => stoppedResearch(list, clip, frame, { x, y: 0, w: 1000, h: 800 });

test('research lost with its building is told apart from research cancelled, and only its player sees it in the fog', () => {
  assert.deepEqual(at(100, 0).map((r) => [r.kind, r.name, r.seen]), [['lost', 'Tank Siege Mode', 1]]);
  assert.deepEqual(at(100, 2500).map((r) => [r.kind, r.level, r.seen]), [['cancelled', 2, 8]]);
});

test('it shows for a few seconds from the moment it happens, where the building is in view', () => {
  assert.equal(at(99, 0).length, 0);
  assert.equal(at(100 + STOPPED_SHOWN - 1, 0).length, 1);
  assert.equal(at(100 + STOPPED_SHOWN, 0).length, 0);
  assert.equal(at(100, 5000).length, 0);
});
