// The ticks under the Game Events progress bar: which events get an icon when they are too close together.

const INSIGHTS = new Set([
  'hydra_bust', 'vulture_runby', 'zergling_runby', 'hold_lurkers', 'undetected_cloak', 'undefended_air_harass',
  'overlord_hunt', 'elevator', 'eraser', 'defilers_irradiated', 'nydus_denied', 'lurker_contain', 'maelstrom', 'overrun',
  'worker_stolen', 'muta_flock', 'scourged_corsairs', 'scourged_vessels', 'irradiates',
  'broodlings', 'mine_blast', 'muta_faceoff',
]);
const DECISIVE = new Set(['leave_game', 'player_dropped', 'mass_disconnect', 'player_stopped_playing', 'late_alliance']);
const ACTION = new Set([
  'drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop', 'recall', 'nuke', 'nydus_attack',
  'zergling_rush', 'muta_arrival', 'carrier_switch', 'mech_transition',
]);
const FIGHTS = new Set(['attack', 'worker_kills']);

// tickPriority ranks a stop for an icon of its own: turning points, then insights, games ending, action, fights by
// what they cost, the openers, the rest, and phase markers last.
export function tickPriority(stop) {
  const event = stop?.event;
  if (!event) return 1;
  if (event.why) return 100;
  const type = String(event.type || '');
  if (INSIGHTS.has(type)) return 80;
  if (DECISIVE.has(type)) return 70;
  if (ACTION.has(type)) return 60;
  if (FIGHTS.has(type)) {
    const o = event.outcome || {};
    return 30 + Math.min(25, (Number(o.workers) || 0) + 2 * (Number(o.buildings) || 0) + (o.town_hall ? 10 : 0));
  }
  if (type === 'bo_openers') return 40;
  if (type === 'expansion') return 20;
  return 10;
}

// iconTicks picks the stops that show an icon on a track width pixels wide, icons size pixels across: by
// priority, then earliest, each where it does not cover one already placed. The selected stop always shows.
export function iconTicks(stops, duration, width, size, selectedKey) {
  if (!(duration > 0) || !(width > 0)) return new Set();
  const x = (stop) => (Math.min(duration, Math.max(0, stop.second)) / duration) * width;
  const order = [...stops].sort((a, b) => {
    if (a.key === selectedKey) return -1;
    if (b.key === selectedKey) return 1;
    return tickPriority(b) - tickPriority(a) || a.second - b.second;
  });
  const placed = [];
  const shown = new Set();
  for (const stop of order) {
    const at = x(stop);
    if (placed.some((p) => Math.abs(p - at) < size)) continue;
    placed.push(at);
    shown.add(stop.key);
  }
  return shown;
}
