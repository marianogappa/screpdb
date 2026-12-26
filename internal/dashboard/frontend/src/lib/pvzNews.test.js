import test from 'node:test';
import assert from 'node:assert/strict';
import { pvzNews } from './pvzNews.js';

const game = (enemy, corsairs, speed) => ({
  players: [{ player_id: 1, race: 'Protoss' }, { player_id: 2, race: enemy }],
  production_timeline: [{ player_id: 1, events: corsairs.map((done_second) => ({ unit_type: 'Corsair', done_second })) }, { player_id: 2, events: [{ unit_type: 'Scourge', done_second: 440 }] }],
  timings: { upgrades: [{ player_id: 1, points: [{ label: 'Leg Enhancement (Zealot Speed)', done_second: speed }] }] },
});

test('the first Corsair, the first Scourge and Zealot Speed finishing are news in PvZ', () => {
  assert.deepEqual(pvzNews(game('Zerg', [462, 394], 474)).map((n) => [n.name, n.second, n.player]), [['Corsair', 394, 1], ['Scourge', 440, 2], ['Leg Enhancement (Zealot Speed)', 474, 1]]);
});

test('not against another race, not late, and not when it never finished', () => {
  assert.deepEqual(pvzNews(game('Terran', [394], 474)), []);
  assert.deepEqual(pvzNews(game('Zerg', [900], 0)).map((n) => n.name), ['Scourge']);
  assert.deepEqual(pvzNews(null), []);
});
