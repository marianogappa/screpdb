import test from 'node:test';
import assert from 'node:assert/strict';
import { nextTrack, raceTracks, seededRandom } from './viewerMusic.js';

test('raceTracks are a race\'s four tracks, Terran for anything else', () => {
  assert.deepEqual(raceTracks('Zerg'), ['zerg1', 'zerg2', 'zerg3', 'zerg4']);
  assert.deepEqual(raceTracks('random'), ['terran1', 'terran2', 'terran3', 'terran4']);
});

test('nextTrack never plays the same track twice in a row and follows the seed', () => {
  const tracks = raceTracks('protoss');
  const order = (seed) => {
    const random = seededRandom(seed);
    const out = [nextTrack(tracks, null, random)];
    for (let i = 0; i < 40; i += 1) out.push(nextTrack(tracks, out[out.length - 1], random));
    return out;
  };
  const a = order(1234);
  a.slice(1).forEach((t, i) => assert.notEqual(t, a[i]));
  assert.deepEqual(order(1234), a);
  assert.equal(new Set(a).size, 4);
});
