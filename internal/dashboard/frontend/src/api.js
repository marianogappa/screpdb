import { t } from './lib/i18nContext';
import { GAME_ASSET_ICON_RENDER_VERSION } from './lib/gameAssets';

const API_BASE = '/api';
const API_CUSTOM = `${API_BASE}/custom`;

// Every request below goes through this instead of the global fetch, which is
// why it deliberately shadows the name: a call site that forgets would be the
// one that leaks the raw browser error.
//
// When nothing is listening, fetch rejects with a TypeError whose message is
// the browser's own wording, "Failed to fetch" in Chrome and "Load failed" in
// Safari. That reached the screen untranslated and told the reader nothing they
// could act on. The usual cause is the local server having stopped, so say
// that. A non-2xx response is a different matter and is left alone: the server
// answered, and each caller already has something specific to say about it.
const fetch = async (...args) => {
  try {
    return await globalThis.fetch(...args);
  } catch (err) {
    if (err instanceof TypeError) {
      throw new Error(t('errors.serverDown'));
    }
    throw err;
  }
};
const buildWebSocketURL = (path) => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}${path}`;
};

export const api = {
  getLibrarySettings: async () => {
    const response = await fetch(`${API_CUSTOM}/library/settings`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load replay library settings');
    }
    return response.json();
  },

  updateLibrarySettings: async ({ replay_dir }) => {
    const response = await fetch(`${API_CUSTOM}/library/settings`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ replay_dir }),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to update replay library settings');
    }
    return response.json();
  },

  loadSampleSet: async () => {
    const response = await fetch(`${API_CUSTOM}/sample-set/load`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({}),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load example replays');
    }
    return response.json();
  },

  createLibraryEventsSocket: () => new WebSocket(buildWebSocketURL(`${API_CUSTOM}/library/events`)),

  getHealth: async () => {
    const response = await fetch(`${API_BASE}/health`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load health status');
    }
    return response.json();
  },

  sendFeedback: async (feedback) => {
    try {
      const response = await fetch(`${API_CUSTOM}/feedback`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(feedback),
      });
      const body = await response.json().catch(() => ({}));
      return body.result || 'failed';
    } catch {
      return 'failed';
    }
  },

  quit: async () => {
    const response = await fetch(`${API_CUSTOM}/quit`, { method: 'POST' });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to stop screpdb');
    }
    return response.json();
  },

  getUpdateStatus: async () => {
    const response = await fetch(`${API_CUSTOM}/update/status`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load update status');
    }
    return response.json();
  },

  applyUpdate: async () => {
    const response = await fetch(`${API_CUSTOM}/update/apply`, { method: 'POST' });
    let payload = null;
    try {
      payload = await response.json();
    } catch (_err) {
      payload = null;
    }
    if (!response.ok) {
      throw new Error(payload?.error || 'Failed to apply update');
    }
    return payload;
  },

  getGlobalReplayFilter: async () => {
    const response = await fetch(`${API_CUSTOM}/global-replay-filter`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get global replay filter');
    }
    return response.json();
  },

  updateGlobalReplayFilter: async (data) => {
    const response = await fetch(`${API_CUSTOM}/global-replay-filter`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to update global replay filter');
    }
    return response.json();
  },

  listGames: async ({ limit = 20, offset = 0, filters = {} } = {}) => {
    const params = new URLSearchParams();
    params.set('limit', String(limit));
    params.set('offset', String(offset));
    const playerFilters = Array.isArray(filters.player) ? filters.player : [];
    const mapFilters = Array.isArray(filters.map) ? filters.map : [];
    const durationFilters = Array.isArray(filters.duration) ? filters.duration : [];
    const featuringFilters = Array.isArray(filters.featuring) ? filters.featuring : [];
    const matchupFilters = Array.isArray(filters.matchup) ? filters.matchup : [];
    const mapKindFilters = Array.isArray(filters.mapKind) ? filters.mapKind : [];
    playerFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('player', String(value).trim());
    });
    mapFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('map', String(value).trim());
    });
    durationFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('duration', String(value).trim());
    });
    featuringFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('featuring', String(value).trim());
    });
    matchupFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('matchup', String(value).trim());
    });
    mapKindFilters.forEach((value) => {
      if (String(value || '').trim()) params.append('map_kind', String(value).trim());
    });
    (Array.isArray(filters.starred) ? filters.starred : []).forEach((value) => {
      if (String(value || '').trim()) params.append('starred', String(value).trim());
    });
    const name = String(filters.name || '').trim();
    if (name) params.set('name', name);
    const response = await fetch(`${API_BASE}/games?${params.toString()}`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to list games');
    }
    return response.json();
  },

  setStar: async (replayId, { starred, note = '' }) => {
    const response = await fetch(`${API_BASE}/custom/games/${encodeURIComponent(replayId)}/star`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ starred, note }),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to save star');
    }
    return response.json();
  },

  listPlayers: async ({
    limit = 20,
    offset = 0,
    sortBy = 'games',
    sortDir = 'desc',
    filters = {},
  } = {}) => {
    const params = new URLSearchParams();
    params.set('limit', String(limit));
    params.set('offset', String(offset));
    params.set('sort_by', String(sortBy || 'games'));
    params.set('sort_dir', String(sortDir || 'desc'));

    const name = String(filters.name || '').trim();
    if (name) params.set('name', name);

    const lastPlayedFilters = Array.isArray(filters.lastPlayed) ? filters.lastPlayed : [];
    lastPlayedFilters.forEach((value) => {
      const v = String(value || '').trim();
      if (v) params.append('last_played', v);
    });

    [['races', filters.races], ['apm', filters.apm], ['games', filters.games]].forEach(([param, values]) => {
      (Array.isArray(values) ? values : []).forEach((value) => {
        const v = String(value || '').trim();
        if (v) params.append(param, v);
      });
    });

    if (filters.onlyFivePlus) params.set('only_5_plus', '1');

    const response = await fetch(`${API_BASE}/players?${params.toString()}`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to list players');
    }
    return response.json();
  },




  getPlayersSkill: async () => {
    const response = await fetch(`${API_CUSTOM}/players/skill`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get players Skill');
    }
    return response.json();
  },

  getGame: async (replayId) => {
    const response = await fetch(`${API_BASE}/games/${encodeURIComponent(replayId)}`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get game');
    }
    return response.json();
  },

  seeGame: async (replayId, variant) => {
    const query = variant ? `?variant=${encodeURIComponent(variant)}` : '';
    const response = await fetch(`${API_BASE}/games/${encodeURIComponent(replayId)}/see${query}`, {
      method: 'POST',
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to stage replay for watch');
    }
    return response.json();
  },

  downloadSBGame: async (gameId) => {
    const response = await fetch(`${API_BASE}/custom/sb/games/${encodeURIComponent(gameId)}/download`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    });
    return { status: response.status, body: await response.json().catch(() => null) };
  },

  sbGameDownloadStatus: async (gameId) => {
    const response = await fetch(`${API_BASE}/custom/sb/games/${encodeURIComponent(gameId)}/download`);
    return { status: response.status, body: await response.json().catch(() => null) };
  },

  getHighlights: async () => {
    const response = await fetch(`${API_BASE}/custom/highlights`);
    if (!response.ok) throw new Error('Failed to get highlights');
    return (await response.json()).highlights || [];
  },
  starHighlight: async ({ replayId, type, second, actorPlayerId, starred }) => {
    const response = await fetch(`${API_BASE}/custom/highlights/star`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ replay_id: replayId, type, second, actor_player_id: actorPlayerId || 0, starred }),
    });
    if (!response.ok) throw new Error((await response.text()) || 'Failed to star');
    return (await response.json()).highlights || [];
  },
  editHighlights: async (highlights) => {
    const response = await fetch(`${API_BASE}/custom/highlights`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ highlights }),
    });
    if (!response.ok) throw new Error((await response.text()) || 'Failed to save the reel');
    return (await response.json()).highlights || [];
  },
  getPlaysReview: async ({ games = 300, order = 'top' } = {}) => {
    const response = await fetch(`${API_BASE}/custom/plays/review?${new URLSearchParams({ games: String(games), order })}`);
    if (!response.ok) throw new Error((await response.text()) || 'Failed to find plays');
    return (await response.json()).plays || [];
  },
  savePlayReview: async (note) => {
    const response = await fetch(`${API_BASE}/custom/plays/review`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(note) });
    if (!response.ok) throw new Error((await response.text()) || 'Failed to save the verdict');
  },
  getPlayerPlays: async (playerKey) => {
    const response = await fetch(`${API_BASE}/custom/players/${encodeURIComponent(playerKey)}/plays`);
    if (!response.ok) throw new Error((await response.text()) || 'Failed to find plays');
    return (await response.json()).plays || [];
  },

  getEngineSnapshot: async (replayId, second, { exact = false, seconds = [] } = {}) => {
    const params = new URLSearchParams({ second: String(second) });
    if (exact) {
      params.set('exact', '1');
      params.set('seconds', seconds.join(','));
    }
    const response = await fetch(`${API_BASE}/custom/games/${encodeURIComponent(replayId)}/engine-snapshot?${params}`);
    if (!response.ok) throw new Error('Failed to get engine snapshot');
    return response.json();
  },
  getEngineWhere: async (replayId, { playerId, subject, second }) => {
    const params = new URLSearchParams({ player_id: String(playerId), subject: String(subject), second: String(second) });
    const response = await fetch(`${API_BASE}/custom/games/${encodeURIComponent(replayId)}/where?${params}`);
    if (!response.ok) return null;
    return response.json();
  },
  getSpriteMetrics: async (names) => {
    const response = await fetch(`${API_BASE}/custom/game-assets/sprite-metrics?names=${encodeURIComponent(names.join(','))}&v=${GAME_ASSET_ICON_RENDER_VERSION}`);
    if (!response.ok) throw new Error('Failed to get sprite metrics');
    return response.json();
  },
  getPlayer: async (playerKey) => {
    const response = await fetch(`${API_BASE}/players/${encodeURIComponent(playerKey)}`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get player');
    }
    return response.json();
  },

  getGameHotkeys: async (replayId) => {
    const response = await fetch(`${API_BASE}/games/${encodeURIComponent(replayId)}/hotkeys`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get game hotkeys');
    }
    return response.json();
  },

  getPlayerHotkeySignature: async (playerKey) => {
    const response = await fetch(`${API_BASE}/players/${encodeURIComponent(playerKey)}/hotkey-signature`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get player hotkey signature');
    }
    return response.json();
  },

  getPlayerLastGames: async (playerKey) => {
    const response = await fetch(`${API_BASE}/players/${encodeURIComponent(playerKey)}/last-games`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get player last games');
    }
    return response.json();
  },

  getPlayerChatSummary: async (playerKey) => {
    const response = await fetch(`${API_BASE}/players/${encodeURIComponent(playerKey)}/chat-summary`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get player chat summary');
    }
    return response.json();
  },




  getScrepColors: async () => {
    const response = await fetch(`${API_BASE}/screp-colors`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get screp colors');
    }
    return response.json();
  },

  getMarkerDefinitions: async () => {
    const response = await fetch(`${API_CUSTOM}/markers/definitions`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get marker definitions');
    }
    return response.json();
  },

  getFeatureFlags: async () => {
    const response = await fetch(`${API_CUSTOM}/feature-flags`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load feature flags');
    }
    return response.json();
  },

  setFeatureFlag: async (key, enabled) => {
    const response = await fetch(`${API_CUSTOM}/feature-flags`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ key, enabled }),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to save feature flag');
    }
    return response.json();
  },

  getSpicySettings: async () => {
    const response = await fetch(`${API_CUSTOM}/spicy-settings`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load spicy settings');
    }
    return response.json();
  },

  setEngineRerun: async (running) => {
    const response = await fetch(`${API_CUSTOM}/engine/rerun${running ? '' : '/stop'}`, { method: 'POST' });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to change the engine rerun');
    }
    return response.json();
  },

  setMaxReplays: async (maxReplays) => {
    const response = await fetch(`${API_CUSTOM}/library/max-replays`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ max_replays: maxReplays }),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to save the replay limit');
    }
    return response.json();
  },

  getGamingSession: async () => {
    const response = await fetch(`${API_CUSTOM}/gaming-session`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to load gaming session');
    }
    return response.json();
  },

  getBnetStatus: async () => {
    const response = await fetch(`${API_CUSTOM}/bnet/status`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get Battle.net bridge status');
    }
    return response.json();
  },

  // Cache-only lookup: never triggers a fetch, so a page can poll this while a
  // backfill runs without spending any bridge budget.
  getBnetCountryCodes: async (players) => {
    const list = (players || []).filter(Boolean);
    if (list.length === 0) return { country_codes: {}, pending: false };
    const response = await fetch(`${API_CUSTOM}/bnet/country-codes?players=${encodeURIComponent(list.join(','))}`);
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to get country codes');
    }
    return response.json();
  },

  setBnetDisabled: async (disabled) => {
    const response = await fetch(`${API_CUSTOM}/bnet/toggle`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ disabled }),
    });
    if (!response.ok) {
      const text = await response.text();
      throw new Error(text || 'Failed to toggle Battle.net bridge');
    }
    return response.json();
  },
};
