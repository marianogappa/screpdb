import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { gameEventsOpen } from './mainRoute.js';

test('Game Events counts as open only on the game page', () => {
  assert.equal(gameEventsOpen('game', 'events'), true);
  assert.equal(gameEventsOpen('games', 'events'), false);
  assert.equal(gameEventsOpen('player', 'events'), false);
  assert.equal(gameEventsOpen('game', 'summary'), false);
});

test('page wide Game Events effects are gated on the game page, not the tab state alone', () => {
  const app = readFileSync(new URL('../App.jsx', import.meta.url), 'utf8');
  assert.doesNotMatch(app, /if \(mainGameTab !== 'events'\) return/);
  const snapEffect = app.match(/useLayoutEffect\(\(\) => \{\n\s*if \((.+?)\) return undefined;\n\s*document\.documentElement\.classList\.add\('events-snap'\)/);
  assert.ok(snapEffect, 'events-snap effect not found');
  assert.equal(snapEffect[1], '!eventsTabOpen');
});
