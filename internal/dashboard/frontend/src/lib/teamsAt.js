// teamsAt groups players into the teams they are in at second: from the alliance timeline when the game has
// one (alliances can change during a melee game), else from the lobby teams. Teams keep the order of their
// first player in players, and players keep theirs within a team.
export function teamsAt(timeline, second, players) {
  const order = (players || []).map((p) => p.player_id);
  const snapshots = (timeline || []).filter((s) => Number(s.sec) <= second);
  const live = snapshots.length ? snapshots[snapshots.length - 1].teams : null;
  const teamOf = new Map();
  if (live) live.forEach((team, i) => team.forEach((id) => teamOf.set(id, `a${i}`)));
  (players || []).forEach((p) => { if (!teamOf.has(p.player_id)) teamOf.set(p.player_id, `t${p.team ?? p.player_id}`); });
  const groups = new Map();
  order.forEach((id) => {
    const key = teamOf.get(id);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(id);
  });
  return [...groups.values()];
}
