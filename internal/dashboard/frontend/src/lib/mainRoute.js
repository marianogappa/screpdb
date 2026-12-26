import { chartFocusSpec, chartMarkSecond } from './chartFocus.js';
/** Main workflow SPA route (query string). */

export const MAIN_VIEWS = ['games', 'players', 'session', 'game', 'player'];

export const MAIN_GAME_TABS = [
  'summary',
  'events',
  'units',
  'hotkeys',
  'skill',
  'economy',
  'timings',
  'build-orders',
  'alliances',
];

// MAIN_TIMING_VIEWS are the Timings tab's special views; 'all' is the one every game has.
export const MAIN_TIMING_VIEWS = ['all', 'carrier', 'hydra', 'mutalisk', 'supply'];

// TIMING_SHOWS are what a link can ask the 'all' view to open on instead of its default timings.
export const TIMING_SHOWS = ['army'];
export const GAME_PHASES = ['early', 'mid', 'late'];

export const MAIN_PLAYERS_TABS = [
  'summary',
  'skill',
];

export const MAIN_PLAYER_TABS = [
  'summary',
  'insights',
  'hotkeys',
  'chat-summary',
  'plays',
];

const normalizeSearch = (search) => {
  if (!search || search === '?') return '';
  return String(search).startsWith('?') ? search.slice(1) : search;
};

export const parseReplayIdParam = (raw) => {
  if (raw == null) return null;
  const s = String(raw).trim();
  if (!s) return null;
  const n = Number(s);
  if (Number.isFinite(n)) return n;
  return s;
};

export const normalizePlayerKeyParam = (raw) => String(raw || '').trim().toLowerCase();

const pickEnum = (value, allowed, fallback) => {
  const v = String(value || '').trim().toLowerCase();
  return allowed.includes(v) ? v : fallback;
};

/**
 * @param {string} search - full `location.search` or without `?`
 * @returns {{
 *   view: string,
 *   replayId: number|string|null,
 *   playerKey: string,
 *   gameTab: string,
 *   buildOrder: string,
 *   playersTab: string,
 *   playerTab: string,
 *   playerSubtab: string,
 * }}
 */
export function parseMainRouteSearch(search) {
  const params = new URLSearchParams(normalizeSearch(search));
  let view = pickEnum(params.get('view'), MAIN_VIEWS, 'games');

  const replayRaw = params.get('replay');
  const playerRaw = params.get('player');
  const gameTabRaw = params.get('gameTab');
  const buildOrderRaw = params.get('bo');
  const playersTabRaw = params.get('playersTab');
  const playerTabRaw = params.get('playerTab');
  const playerSubtabRaw = params.get('playerSubtab');

  let replayId = view === 'game' ? parseReplayIdParam(replayRaw) : null;
  let playerKey = view === 'player' ? normalizePlayerKeyParam(playerRaw) : '';
  // The Skill tab replaced Macro and the Skill proxies views; their old links open it, on the game and the
  // Players page alike.
  const legacyGameTab = { 'supply-timeline': 'economy', macro: 'skill', 'first-unit-efficiency': 'skill', 'unit-production-cadence': 'skill', 'viewport-multitasking': 'skill' };
  let gameTab = pickEnum(legacyGameTab[gameTabRaw] || gameTabRaw, MAIN_GAME_TABS, 'summary');
  // Mutalisk timing was its own game tab before it moved into Timings.
  const legacyMutalisk = String(gameTabRaw || '').trim().toLowerCase() === 'mutalisk-timing';
  if (legacyMutalisk) gameTab = 'timings';
  const focusTarget = String(params.get('focus') || '').split('|');
  const timingRaw = params.get('timing') || (legacyMutalisk ? 'mutalisk' : focusTarget[0] === 'timings' ? focusTarget[1] : '');
  let timing = gameTab === 'timings' ? pickEnum(timingRaw, MAIN_TIMING_VIEWS, 'all') : 'all';
  const showsAll = gameTab === 'timings' && timing === 'all';
  const timingShow = showsAll ? pickEnum(params.get('show'), TIMING_SHOWS, '') : '';
  const timingPhase = showsAll ? pickEnum(params.get('phase'), GAME_PHASES, '') : '';
  let buildOrder = gameTab === 'build-orders' ? String(buildOrderRaw || '').trim() : '';
  const legacyPlayersTab = { 'apm-histogram': 'skill', 'unit-production-cadence': 'skill', 'viewport-multitasking': 'skill' };
  let playersTab = pickEnum(legacyPlayersTab[playersTabRaw] || playersTabRaw, MAIN_PLAYERS_TABS, 'summary');
  // The player's Skill tab is now a card on their summary; its old links open the summary.
  let playerTab = pickEnum(playerTabRaw, MAIN_PLAYER_TABS, 'summary');
  // playerSubtab is a race subtab of the summary: dynamic, so kept as given.
  let playerSubtab = playerTab === 'summary' ? String(playerSubtabRaw || '').trim().toLowerCase() : '';

  if (view === 'game' && replayId == null) {
    view = 'games';
    gameTab = 'summary';
    buildOrder = '';
    replayId = null;
  }
  if (view === 'player' && !playerKey) {
    view = 'games';
    playerKey = '';
  }

  return {
    view,
    replayId,
    playerKey,
    gameTab,
    buildOrder,
    timing,
    timingShow,
    timingPhase,
    playersTab,
    playerTab,
    playerSubtab,
  };
}

/**
 * @param {{
 *   activeView: string,
 *   selectedReplayId: number|string|null,
 *   selectedPlayerKey: string,
 *   mainGameTab: string,
 *   mainGameBuildOrder?: string,
 *   mainPlayersTab: string,
 *   mainPlayerTab: string,
 *   mainPlayerSubtab: string,
 * }} s
 * @returns {string} query string without leading `?` (empty = default games home)
 */
export function buildMainRouteSearch(s) {
  const view = pickEnum(s.activeView, MAIN_VIEWS, 'games');
  const params = new URLSearchParams();

  if (view === 'games') {
    return '';
  }

  params.set('view', view);

  if (view === 'game' && s.selectedReplayId != null && String(s.selectedReplayId).trim() !== '') {
    params.set('replay', String(s.selectedReplayId));
    const tab = pickEnum(s.mainGameTab, MAIN_GAME_TABS, 'summary');
    if (tab !== 'summary') {
      params.set('gameTab', tab);
    }
    const focus = chartFocusSpec(s.selectedReplayId);
    if (focus) {
      params.set('focus', focus);
    }
    const mark = chartMarkSecond(s.selectedReplayId);
    if (mark != null) {
      params.set('mark', String(mark));
    }
    const buildOrder = String(s.mainGameBuildOrder || '').trim();
    if (tab === 'build-orders' && buildOrder) {
      params.set('bo', buildOrder);
    }
    const timing = pickEnum(s.mainTimingView, MAIN_TIMING_VIEWS, 'all');
    if (tab === 'timings' && timing !== 'all') {
      params.set('timing', timing);
    }
    if (tab === 'timings' && timing === 'all') {
      const show = pickEnum(s.mainTimingShow, TIMING_SHOWS, '');
      const phase = pickEnum(s.mainTimingPhase, GAME_PHASES, '');
      if (show) params.set('show', show);
      if (phase) params.set('phase', phase);
    }
  }

  if (view === 'player' && s.selectedPlayerKey) {
    params.set('player', s.selectedPlayerKey);
    const tab = pickEnum(s.mainPlayerTab, MAIN_PLAYER_TABS, 'summary');
    if (tab !== 'summary') {
      params.set('playerTab', tab);
    }
    const sub = String(s.mainPlayerSubtab || '').trim().toLowerCase();
    if (tab === 'summary' && sub) {
      // Race subtab — opaque; persist only when set.
      params.set('playerSubtab', sub);
    }
  }

  if (view === 'players') {
    const tab = pickEnum(s.mainPlayersTab, MAIN_PLAYERS_TABS, 'summary');
    if (tab !== 'summary') {
      params.set('playersTab', tab);
    }
  }

  return params.toString();
}

export function mainRouteHref(searchWithoutQuestion) {
  const path = typeof window !== 'undefined' ? window.location.pathname || '/' : '/';
  if (!searchWithoutQuestion) return path || '/';
  return `${path}?${searchWithoutQuestion}`;
}

/** Compare two query strings (with or without `?`) for same key/value pairs. */
export function mainRouteSearchEquivalent(a, b) {
  const sa = new URLSearchParams(normalizeSearch(a));
  const sb = new URLSearchParams(normalizeSearch(b));
  const keysA = [...new Set([...sa.keys()])].sort();
  const keysB = [...new Set([...sb.keys()])].sort();
  if (keysA.length !== keysB.length) return false;
  for (let i = 0; i < keysA.length; i += 1) {
    if (keysA[i] !== keysB[i]) return false;
    if (sa.get(keysA[i]) !== sb.get(keysA[i])) return false;
  }
  return true;
}

/** Semantic equality (e.g. `view=games` vs empty search both mean games home). */
export function mainRouteSnapshotEqual(searchA, searchB) {
  const ra = parseMainRouteSearch(searchA);
  const rb = parseMainRouteSearch(searchB);
  return ra.view === rb.view
    && String(ra.replayId ?? '') === String(rb.replayId ?? '')
    && ra.playerKey === rb.playerKey
    && ra.gameTab === rb.gameTab
    && ra.buildOrder === rb.buildOrder
    && ra.timingShow === rb.timingShow
    && ra.timingPhase === rb.timingPhase
    && ra.playersTab === rb.playersTab
    && ra.playerTab === rb.playerTab
    && ra.playerSubtab === rb.playerSubtab;
}

/** A build order section's key in the `bo` parameter: one player's one build order. */
export const buildOrderKey = (bo) => `${bo?.player_id}:${bo?.feature_key}`;

/** The Game Events tab keeps a tab state after the game page closes, so its page-wide effects need both. */
// A game the engine could not run has only the tabs that need no engine; any other leads to its Summary.
const ENGINELESS_GAME_TABS = ['summary', 'hotkeys', 'alliances'];
export const openableGameTab = (tab, engineUnavailable, gameMissing = false) => {
  if (gameMissing && tab === 'events') return 'summary';
  return engineUnavailable && !ENGINELESS_GAME_TABS.includes(tab) ? 'summary' : tab;
};

export const gameEventsOpen = (activeView, gameTab) => activeView === 'game' && gameTab === 'events';
