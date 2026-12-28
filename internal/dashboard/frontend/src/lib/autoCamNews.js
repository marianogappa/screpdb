const ZEALOT_SPEED = 'Leg Enhancement (Zealot Speed)';
// Later than this none of it is news.
const UNTIL = 600;

const earliest = (seconds) => Math.min(...seconds.map(Number).filter((s) => s > 0));
const of = (rows, player) => (rows || []).filter((p) => p.player_id === player);

// autoCamNews is what Auto-cam says on screen as it happens in a PvZ or a ZvZ: { second, player, type, kind, name },
// with type the unit it is about. A 'unit' is a player's first Corsair or Scourge, or Mutalisk in ZvZ; an 'upgrade'
// is Zealot Speed finishing.
export function autoCamNews(game) {
  const players = game?.players || [];
  const raced = (race) => players.filter((p) => String(p.race).toLowerCase() === race).map((p) => p.player_id);
  const [[protoss, ...moreProtoss], [zerg, ...moreZerg]] = [raced('protoss'), raced('zerg')];
  const first = (player, name, type) => ({
    second: earliest(of(game.production_timeline, player).flatMap((p) => p.events || []).filter((e) => e.unit_type === name).map((e) => e.done_second)),
    player, type, kind: 'unit', name,
  });
  if (players.length !== 2 || !zerg) return [];
  if (moreZerg.length) return [zerg, ...moreZerg].map((p) => first(p, 'Mutalisk', 43)).filter((n) => n.second < UNTIL).sort((a, b) => a.second - b.second);
  if (!protoss || moreProtoss.length) return [];
  const speed = earliest(of(game.timings?.upgrades, protoss).flatMap((p) => p.points || []).filter((p) => p.label === ZEALOT_SPEED).map((p) => p.done_second));
  return [
    first(protoss, 'Corsair', 60),
    first(zerg, 'Scourge', 47),
    { second: speed, player: protoss, type: 65, kind: 'upgrade', name: ZEALOT_SPEED },
  ].filter((n) => n.second < UNTIL);
}
