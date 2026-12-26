import test from 'node:test';
import assert from 'node:assert/strict';

import {
  parseMainRouteSearch,
  buildMainRouteSearch,
  mainRouteSnapshotEqual,
  openableGameTab,
} from './mainRoute.js';

test('old Skill proxies links open Skill', () => {
  assert.equal(parseMainRouteSearch('?view=players&playersTab=apm-histogram').playersTab, 'skill');
  assert.equal(parseMainRouteSearch('?view=players&playersTab=skill').playersTab, 'skill');
  assert.equal(buildMainRouteSearch({ activeView: 'players', mainPlayersTab: 'skill' }), 'view=players&playersTab=skill');
});

test('old player Skill tab links open the summary, where the Skill card now is', () => {
  assert.equal(parseMainRouteSearch('?view=player&player=chobo86&playerTab=skill').playerTab, 'summary');
  assert.equal(parseMainRouteSearch('?view=player&player=chobo86&playerTab=skill-proxies').playerTab, 'summary');
});

test('build order permalink round-trips on the Build Orders tab only', () => {
  const state = { activeView: 'game', selectedReplayId: 42, mainGameTab: 'build-orders', mainGameBuildOrder: '7:bo_terran_2_fact' };
  const search = buildMainRouteSearch(state);
  assert.equal(search, 'view=game&replay=42&gameTab=build-orders&bo=7%3Abo_terran_2_fact');
  assert.equal(parseMainRouteSearch(search).buildOrder, '7:bo_terran_2_fact');
  assert.equal(buildMainRouteSearch({ ...state, mainGameTab: 'summary' }), 'view=game&replay=42');
  assert.equal(parseMainRouteSearch('view=game&replay=42&gameTab=timings&bo=7:x').buildOrder, '');
});

test('old Supply tab links open Economy', () => {
  assert.equal(parseMainRouteSearch('?view=game&replay=1&gameTab=supply-timeline').gameTab, 'economy');
  assert.equal(parseMainRouteSearch('?view=game&replay=1&gameTab=economy').gameTab, 'economy');
});

test('Timings special views round-trip, and old Mutalisk timing links open them', () => {
  const search = buildMainRouteSearch({ activeView: 'game', selectedReplayId: 42, mainGameTab: 'timings', mainTimingView: 'carrier' });
  assert.equal(search, 'view=game&replay=42&gameTab=timings&timing=carrier');
  assert.equal(parseMainRouteSearch(search).timing, 'carrier');
  assert.equal(buildMainRouteSearch({ activeView: 'game', selectedReplayId: 42, mainGameTab: 'timings', mainTimingView: 'all' }), 'view=game&replay=42&gameTab=timings');
  const legacy = parseMainRouteSearch('?view=game&replay=42&gameTab=mutalisk-timing');
  assert.equal(legacy.gameTab, 'timings');
  assert.equal(legacy.timing, 'mutalisk');
  assert.equal(parseMainRouteSearch('?view=game&replay=42&gameTab=timings&focus=timings%7Ccarrier').timing, 'carrier');
  assert.equal(parseMainRouteSearch('?view=game&replay=42&gameTab=timings&focus=timings%7Cothers%7Cunits%3DBunker').timing, 'all');
});

test('a link to army units of one phase round-trips on the all timings view only', () => {
  const state = { activeView: 'game', selectedReplayId: 42, mainGameTab: 'timings', mainTimingView: 'all', mainTimingShow: 'army', mainTimingPhase: 'mid' };
  const search = buildMainRouteSearch(state);
  assert.equal(search, 'view=game&replay=42&gameTab=timings&show=army&phase=mid');
  assert.equal(parseMainRouteSearch(search).timingShow, 'army');
  assert.equal(parseMainRouteSearch(search).timingPhase, 'mid');
  assert.equal(buildMainRouteSearch({ ...state, mainTimingView: 'carrier' }), 'view=game&replay=42&gameTab=timings&timing=carrier');
  assert.equal(buildMainRouteSearch({ ...state, mainGameTab: 'summary' }), 'view=game&replay=42');
  assert.equal(parseMainRouteSearch('view=game&replay=42&gameTab=timings&show=x&phase=y').timingPhase, '');
  assert.ok(!mainRouteSnapshotEqual(search, 'view=game&replay=42&gameTab=timings&show=army'));
});

test('a game the engine could not run opens only the tabs that need no engine', () => {
  for (const tab of ['events', 'build-orders', 'timings', 'economy', 'skill']) {
    assert.equal(openableGameTab(tab, true), 'summary');
    assert.equal(openableGameTab(tab, false), tab);
  }
  for (const tab of ['summary', 'hotkeys', 'alliances']) assert.equal(openableGameTab(tab, true), tab);
});

test('without StarCraft installed only the Replay Viewer is out of reach', () => {
  assert.equal(openableGameTab('events', false, true), 'summary');
  for (const tab of ['summary', 'build-orders', 'timings', 'hotkeys']) assert.equal(openableGameTab(tab, false, true), tab);
});
