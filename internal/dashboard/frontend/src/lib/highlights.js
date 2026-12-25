import { useCallback, useEffect, useMemo, useState } from 'react';
import { api } from '../api';
import { eventHighlightKey, highlightKey, shortTitle } from './reel';

// useHighlights is the starred events of every game, the highlight reel, kept in step with the server.
export function useHighlights(enabled) {
  const [list, setList] = useState([]);
  useEffect(() => {
    if (enabled) api.getHighlights().then(setList).catch(() => {});
  }, [enabled]);
  const byKey = useMemo(() => new Map(list.map((h) => [highlightKey(h.replay_id, h.type, h.second, h.actor_player_id), h])), [list]);
  const isStarred = useCallback((replayId, event) => byKey.has(eventHighlightKey(replayId, event)), [byKey]);
  const star = useCallback(async (replayId, event, starred) => {
    setList(await api.starHighlight({ replayId, type: event.type, second: event.second, actorPlayerId: event.actor?.player_id, starred }));
  }, []);
  const save = useCallback(async (items) => {
    setList(await api.editHighlights(items.map((i) => ({ id: i.highlightId, title: i.title || '', trim_in: i.trimIn || 0, trim_out: i.trimOut || 0, skip: Boolean(i.skip), cut: i.short === false ? 'full' : 'short' }))));
  }, []);
  return { list, byKey, isStarred, star, save };
}

const games = new Map();
const gameOf = (replayId) => {
  if (!games.has(replayId)) {
    games.set(replayId, api.getGame(replayId).catch((err) => { games.delete(replayId); throw err; }));
  }
  return games.get(replayId);
};

// clipSource is what the video export needs of one event: where it is, its title, trims and cut (short or
// full).
export function clipSource({ key, replayId, event, game, title, trimIn = 0, trimOut = 0, skip = false, short = true, highlightId, opener = null }) {
  const actor = (game.players || []).find((p) => p.player_id === event.actor?.player_id);
  return {
    key,
    highlightId,
    replayId,
    event,
    mapW: Number(game.map_width_pixels) || 0,
    mapH: Number(game.map_height_pixels) || 0,
    title: shortTitle(title),
    trimIn,
    trimOut,
    skip,
    short,
    race: actor?.race || '',
    players: (game.players || []).map((p) => ({ id: p.player_id, name: p.name, race: String(p.race || '').toLowerCase() })),
    opener,
  };
}

// A highlight saved before videos had cuts was trimmed on its full clip, so it stays full when trimmed.
export const savedShort = (h) => (h.cut ? h.cut === 'short' : !h.trim_in && !h.trim_out);

// Videos only cut short clips now; a trim made on a full clip would cut the short one in the wrong places.
export const shortTrim = (h) => (h && savedShort(h) ? { trimIn: h.trim_in || 0, trimOut: h.trim_out || 0 } : { trimIn: 0, trimOut: 0 });

// highlightSources finds each highlight's event in its game, leaving out any the game no longer shows.
export async function highlightSources(list, titleOf) {
  const found = await Promise.all(list.map(async (h) => {
    const game = await gameOf(h.replay_id).catch(() => null);
    const event = game && (game.game_events || []).find((e) => e.type === h.type && Number(e.second) === Number(h.second) && (e.actor?.player_id || 0) === (h.actor_player_id || 0));
    if (!event?.engine) return null;
    return clipSource({ key: h.id, highlightId: h.id, replayId: h.replay_id, event, game, title: h.title || titleOf(event), ...shortTrim(h), skip: h.skip });
  }));
  return found.filter(Boolean);
}
