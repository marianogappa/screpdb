import test from 'node:test';
import assert from 'node:assert/strict';
import { autoCamNews } from './autoCamNews.js';

const game = (enemy, corsairs, speed) => ({
  players: [{ player_id: 1, race: 'Protoss' }, { player_id: 2, race: enemy }],
  production_timeline: [{ player_id: 1, events: corsairs.map((done_second) => ({ unit_type: 'Corsair', done_second })) }, { player_id: 2, events: [{ unit_type: 'Scourge', done_second: 440 }] }],
  timings: { upgrades: [{ player_id: 1, points: [{ label: 'Leg Enhancement (Zealot Speed)', done_second: speed }] }] },
});

test('the first Corsair, the first Scourge and Zealot Speed finishing are news in PvZ', () => {
  assert.deepEqual(autoCamNews(game('Zerg', [462, 394], 474)).map((n) => [n.name, n.second, n.player]), [['Corsair', 394, 1], ['Scourge', 440, 2], ['Leg Enhancement (Zealot Speed)', 474, 1]]);
});

test('not against another race, not late, and not when it never finished', () => {
  assert.deepEqual(autoCamNews(game('Terran', [394], 474)), []);
  assert.deepEqual(autoCamNews(game('Zerg', [900], 0)).map((n) => n.name), ['Scourge']);
  assert.deepEqual(autoCamNews(null), []);
});

test('each first Mutalisk is news in ZvZ, the earlier one first', () => {
  const zvz = {
    players: [{ player_id: 1, race: 'Zerg' }, { player_id: 2, race: 'Zerg' }],
    production_timeline: [{ player_id: 1, events: [{ unit_type: 'Mutalisk', done_second: 366 }] }, { player_id: 2, events: [{ unit_type: 'Mutalisk', done_second: 352 }, { unit_type: 'Scourge', done_second: 340 }] }],
  };
  assert.deepEqual(autoCamNews(zvz).map((n) => [n.name, n.second, n.player]), [['Mutalisk', 352, 2], ['Mutalisk', 366, 1]]);
  assert.deepEqual(autoCamNews({ ...zvz, production_timeline: [] }), []);
});
