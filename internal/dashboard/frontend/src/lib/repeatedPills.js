const REPEATED_BY_BUILD = {
  cannon_rush: ['bo_p_cannon_rush_expand'],
  bunker_rush: ['bo_bunker_rush'],
  first_reaver: ['bo_p_1gate_reaver', 'bo_p_1gate_expand_reaver'],
  wraiths: ['bo_t_2starport_wraith', 'bo_t_3starport_wraith'],
};

// repeatsBuildName says whether a pill only says again what the player's build order is called.
export const repeatsBuildName = (key, patterns) => (patterns || []).some((p) => {
  const build = String(p?.event_type || '');
  if (!build.startsWith('bo_')) return false;
  return (Boolean(p?.payload?.label) && String(key).startsWith('nhatch_')) || (REPEATED_BY_BUILD[key] || []).includes(build);
});
