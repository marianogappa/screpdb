import test from 'node:test';
import assert from 'node:assert/strict';

import { timingCatalog, tokenMatches, focusTokens, searchTokens, isLeveled } from './timingCatalog.js';

const game = {
  timings: {
    expansion: [{ player_id: 1, points: [{ second: 221, order: 1 }] }],
    gas: [{ player_id: 1, points: [{ second: 233, order: 1 }] }],
    upgrades: [{ player_id: 1, points: [{ second: 376, order: 1, label: 'Ion Thrusters (Vulture Speed)' }, { second: 423, order: 1, label: 'Terran Vehicle Weapons' }] }],
    tech: [{ player_id: 1, points: [{ second: 391, label: 'Spider Mines' }] }],
  },
  production_timeline: [{ player_id: 1, events: [
    { second: 55, unit_type: 'Supply Depot', is_building: true },
    { second: 90, unit_type: 'Barracks', is_building: true },
    { second: 140, unit_type: 'Marine', is_building: false },
    { second: 400, unit_type: 'Missile Turret', is_building: true },
  ] }],
};

test('every timing of a game becomes an item and a point', () => {
  const c = timingCatalog(game);
  assert.deepEqual([...c.items.keys()].sort(), ['building:Barracks', 'building:Missile Turret', 'building:Supply Depot', 'expansion', 'gas',
    'tech:Spider Mines', 'unit:Marine', 'upgrade:Ion Thrusters (Vulture Speed)', 'upgrade:Terran Vehicle Weapons']);
  assert.equal(c.points.length, 9);
  assert.deepEqual(c.groups.map((g) => g.id), ['expansions', 'gas', 'army', 'production', 'defense', 'research', 'upgrades', 'weapons']);
});

test('groups cover their items and nothing else', () => {
  const { items } = timingCatalog(game);
  assert.ok(tokenMatches('g:weapons', items.get('upgrade:Terran Vehicle Weapons')));
  assert.ok(!tokenMatches('g:weapons', items.get('upgrade:Ion Thrusters (Vulture Speed)')));
  assert.ok(tokenMatches('g:upgrades', items.get('upgrade:Ion Thrusters (Vulture Speed)')));
  assert.ok(tokenMatches('g:production', items.get('building:Barracks')));
  assert.ok(!tokenMatches('g:production', items.get('building:Supply Depot')));
  assert.ok(tokenMatches('i:unit:Marine', items.get('unit:Marine')));
});

test('a chart link asking for buildings picks them when the game has them', () => {
  const { items } = timingCatalog(game);
  assert.deepEqual(focusTokens({ units: 'Missile Turret, Spore Colony' }, items), ['i:building:Missile Turret']);
  assert.deepEqual(focusTokens(null, items), []);
});

test('typing finds groups and items, prefixes first, chosen ones left out', () => {
  const c = timingCatalog(game);
  const labelOf = (token) => token.split(':').pop().replace('_', ' ');
  assert.deepEqual(searchTokens('mi', c, labelOf, []).map((s) => s.token), ['i:building:Missile Turret', 'i:tech:Spider Mines']);
  assert.deepEqual(searchTokens('mi', c, labelOf, ['i:building:Missile Turret']).map((s) => s.token), ['i:tech:Spider Mines']);
  assert.equal(searchTokens('prod', c, labelOf, [])[0].token, 'g:production');
  assert.deepEqual(searchTokens('', c, labelOf, []), []);
});

test('a point finishes when its production did, and expansions and gas borrow their building', () => {
  const c = timingCatalog({
    timings: { expansion: [{ player_id: 1, points: [{ second: 221, order: 1 }] }], upgrades: [{ player_id: 1, points: [{ second: 400, order: 2, label: 'Terran Infantry Weapons', done_second: 666 }] }] },
    production_timeline: [{ player_id: 1, events: [{ second: 222, unit_type: 'Command Center', is_building: true, done_second: 297 }, { second: 140, unit_type: 'Marine', done_second: 0 }] }],
  });
  const at = (key) => c.points.find((p) => p.key === key);
  assert.equal(at('expansion').done, 297);
  assert.equal(at('upgrade:Terran Infantry Weapons').done, 666);
  assert.equal(at('unit:Marine').done, 140);
});

test('only hit point upgrades have levels', () => {
  assert.ok(isLeveled('Terran Infantry Weapons'));
  assert.ok(!isLeveled('Ion Thrusters (Vulture Speed)'));
});
