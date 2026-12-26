import { baseView } from './freeView.js';

// How long each player's opening plays, from the start of the game.
export const OPENER_CLIP_SECONDS = 4;

// splitOpeners turns the game's one openers event into one per player, in the order the players start: their
// own opener only, looking at their base from far enough out to see where on the map it is. With no start
// place known it stays one event.
export function splitOpeners(openers, events, width, height) {
  const starts = (events || []).filter((e) => e?.type === 'player_start' && e.actor?.player_id != null && e.base?.center);
  if (!openers || starts.length === 0 || !(width > 0) || !(height > 0)) return openers ? [openers] : [];
  const entries = Array.isArray(openers.build_orders) ? openers.build_orders : [];
  return starts.map((start) => {
    const id = String(start.actor.player_id);
    const own = entries.filter((e) => String(e?.player_id) === id);
    return {
      ...openers,
      actor: start.actor,
      base: start.base,
      build_orders: own.length ? own : [{ player_id: start.actor.player_id, name: start.actor.name, color: start.actor.color, start_location: start.base.name }],
      engine: {
        snapshot_second: 0,
        end_second: 0,
        point: start.base.center,
        region: baseView(start.base.center, width, height),
        clip_seconds: [0, OPENER_CLIP_SECONDS],
      },
    };
  });
}
