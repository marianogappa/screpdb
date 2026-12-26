const ZEALOT_SPEED = 'Leg Enhancement (Zealot Speed)';
// Later than this none of it is news.
const UNTIL = 600;

const earliest = (seconds) => Math.min(...seconds.map(Number).filter((s) => s > 0));
const of = (rows, player) => (rows || []).filter((p) => p.player_id === player);

// pvzNews is what Auto-cam says on screen as it happens in a Protoss against Zerg: { second, player, type, kind,
// name }, with type the unit it is about. A 'unit' is a player's first Corsair or Scourge; an 'upgrade' is
// Zealot Speed finishing.
export function pvzNews(game) {
  const players = game?.players || [];
  const raced = (race) => players.filter((p) => String(p.race).toLowerCase() === race).map((p) => p.player_id);
  const [[protoss, ...moreProtoss], [zerg, ...moreZerg]] = [raced('protoss'), raced('zerg')];
  if (players.length !== 2 || !protoss || !zerg || moreProtoss.length || moreZerg.length) return [];
  const first = (player, name, type) => ({
    second: earliest(of(game.production_timeline, player).flatMap((p) => p.events || []).filter((e) => e.unit_type === name).map((e) => e.done_second)),
    player, type, kind: 'unit', name,
  });
  const speed = earliest(of(game.timings?.upgrades, protoss).flatMap((p) => p.points || []).filter((p) => p.label === ZEALOT_SPEED).map((p) => p.done_second));
  return [
    first(protoss, 'Corsair', 60),
    first(zerg, 'Scourge', 47),
    { second: speed, player: protoss, type: 65, kind: 'upgrade', name: ZEALOT_SPEED },
  ].filter((n) => n.second < UNTIL);
}
