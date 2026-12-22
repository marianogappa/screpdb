import test from 'node:test';
import assert from 'node:assert/strict';
import { teamsAt } from './teamsAt.js';

const players = [{ player_id: 1, team: 1 }, { player_id: 2, team: 2 }, { player_id: 3, team: 1 }, { player_id: 4, team: 2 }];

test('teamsAt follows the alliances in force at the second', () => {
  const timeline = [{ sec: 0, teams: [[1], [2], [3], [4]] }, { sec: 10, teams: [[2, 3], [1], [4]] }];
  assert.deepEqual(teamsAt(timeline, 5, players), [[1], [2], [3], [4]]);
  assert.deepEqual(teamsAt(timeline, 10, players), [[1], [2, 3], [4]]);
});

test('teamsAt falls back to the lobby teams', () => {
  assert.deepEqual(teamsAt(null, 0, players), [[1, 3], [2, 4]]);
  assert.deepEqual(teamsAt([{ sec: 30, teams: [[1, 2]] }], 0, players), [[1, 3], [2, 4]]);
});
