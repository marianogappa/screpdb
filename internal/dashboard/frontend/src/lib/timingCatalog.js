// The Timings tab compares when things happened. Everything a game can show is an item (a unit or building
// type, an upgrade, a researched tech, expansions, gas); groups bundle the items people usually compare.

const PRODUCTION = new Set([
  'Barracks', 'Factory', 'Starport', 'Gateway', 'Robotics Facility', 'Stargate',
]);

const TECH_BUILDINGS = new Set([
  'Academy', 'Armory', 'Engineering Bay', 'Machine Shop', 'Control Tower', 'Science Facility', 'Physics Lab',
  'Covert Ops', 'Nuclear Silo', 'Forge', 'Cybernetics Core', 'Citadel of Adun', 'Robotics Support Bay',
  'Observatory', 'Templar Archives', 'Fleet Beacon', 'Arbiter Tribunal', 'Spawning Pool', 'Evolution Chamber',
  'Hydralisk Den', 'Spire', 'Greater Spire', "Queen's Nest", 'Defiler Mound', 'Ultralisk Cavern', 'Lair', 'Hive',
]);

const DEFENSE = new Set([
  'Bunker', 'Missile Turret', 'Photon Cannon', 'Shield Battery', 'Creep Colony', 'Sunken Colony', 'Spore Colony',
]);

const NOT_ARMY = new Set(['SCV', 'Probe', 'Drone', 'Overlord', 'Larva', 'Egg', 'Lurker Egg', 'Mutalisk Cocoon', 'Scarab', 'Interceptor', 'Nuclear Missile']);

const HP_UPGRADE = /(Weapons|Armor|Plating|Carapace|Attacks|Shields)$/;

// isLeveled says an upgrade goes +1, +2, +3 rather than being had or not.
export const isLeveled = (name) => HP_UPGRADE.test(String(name || ''));

const TOWN_HALLS = new Set(['Command Center', 'Hatchery', 'Nexus']);
const REFINERIES = new Set(['Refinery', 'Extractor', 'Assimilator']);

export const TIMING_GROUPS = [
  { id: 'expansions', labelKey: 'timings.group.expansions', has: (item) => item.kind === 'expansion' },
  { id: 'gas', labelKey: 'timings.group.gas', has: (item) => item.kind === 'gas' },
  { id: 'army', labelKey: 'timings.group.army', has: (item) => item.kind === 'unit' && !NOT_ARMY.has(item.name) },
  { id: 'production', labelKey: 'timings.group.production', has: (item) => item.kind === 'building' && PRODUCTION.has(item.name) },
  { id: 'tech_buildings', labelKey: 'timings.group.techBuildings', has: (item) => item.kind === 'building' && TECH_BUILDINGS.has(item.name) },
  { id: 'defense', labelKey: 'timings.group.defense', has: (item) => item.kind === 'building' && DEFENSE.has(item.name) },
  { id: 'research', labelKey: 'timings.group.research', has: (item) => item.kind === 'tech' },
  { id: 'upgrades', labelKey: 'timings.group.upgrades', has: (item) => item.kind === 'upgrade' && !HP_UPGRADE.test(item.name) },
  { id: 'weapons', labelKey: 'timings.group.weapons', has: (item) => item.kind === 'upgrade' && HP_UPGRADE.test(item.name) },
];

export const DEFAULT_TIMING_TOKENS = ['g:expansions', 'g:gas'];

const itemKey = (kind, name) => (kind === 'expansion' || kind === 'gas' ? kind : `${kind}:${name}`);

// timingCatalog reads a game payload into the items it can show and every moment one of them happened.
export const timingCatalog = (game) => {
  const items = new Map();
  const points = [];
  const add = (kind, name, playerId, second, done, extra = {}) => {
    if (!Number.isFinite(second)) return;
    const key = itemKey(kind, name);
    if (!items.has(key)) items.set(key, { key, kind, name, first: second });
    else items.get(key).first = Math.min(items.get(key).first, second);
    points.push({ key, kind, name, playerId, second, done: Number.isFinite(done) && done > second ? done : second, ...extra });
  };
  const timings = game?.timings || {};
  const productions = (Array.isArray(game?.production_timeline) ? game.production_timeline : [])
    .flatMap((pl) => (pl?.events || []).map((e) => ({ ...e, playerId: pl.player_id })));
  const builtAt = (playerId, second, types) => productions
    .find((e) => e.playerId === playerId && types.has(e.unit_type) && Math.abs(Number(e.second) - second) <= 3)?.done_second;
  const series = (list, fn) => (Array.isArray(list) ? list : []).forEach((ps) => (ps?.points || []).forEach((p) => fn(ps.player_id, p)));
  series(timings.expansion, (pid, p) => add('expansion', 'expansion', pid, Number(p.second), builtAt(pid, Number(p.second), TOWN_HALLS), { order: Number(p.order) || 1 }));
  series(timings.gas, (pid, p) => add('gas', 'gas', pid, Number(p.second), builtAt(pid, Number(p.second), REFINERIES), { order: Number(p.order) || 1 }));
  series(timings.upgrades, (pid, p) => add('upgrade', String(p.label || '').trim(), pid, Number(p.second), Number(p.done_second), { order: Number(p.order) || 1 }));
  series(timings.tech, (pid, p) => add('tech', String(p.label || '').trim(), pid, Number(p.second), Number(p.done_second)));
  for (const e of productions) {
    add(e.is_building ? 'building' : 'unit', String(e.unit_type || '').trim(), e.playerId, Number(e.second), Number(e.done_second), { count: Number(e.count) || 1 });
  }
  const groups = TIMING_GROUPS.filter((g) => [...items.values()].some(g.has));
  return { items, points, groups };
};

// tokenMatches says whether a chosen token ("g:<group>" or "i:<item key>") covers an item.
export const tokenMatches = (token, item) => {
  if (token.startsWith('g:')) return Boolean(TIMING_GROUPS.find((g) => g.id === token.slice(2))?.has(item));
  return token.slice(2) === item.key;
};

// focusTokens are the tokens a chart link asks for: units=A,B names building or unit types.
export const focusTokens = (focus, items) => {
  const names = String(focus?.units || '').split(',').map((s) => s.trim()).filter(Boolean);
  const keys = names.flatMap((name) => ['building', 'unit', 'upgrade', 'tech'].map((kind) => `${kind}:${name}`).filter((k) => items.has(k)));
  return keys.map((k) => `i:${k}`);
};

// searchTokens ranks what the typed text could mean: groups and items whose shown or raw name contains it,
// names that start with it first.
export const searchTokens = (query, { items, groups }, labelOf, chosen, limit = 8) => {
  const q = String(query || '').trim().toLowerCase();
  if (!q) return [];
  const candidates = [
    ...groups.map((g) => ({ token: `g:${g.id}`, label: labelOf(`g:${g.id}`), raw: g.id, rank: 0 })),
    ...[...items.values()].filter((i) => i.kind !== 'expansion' && i.kind !== 'gas')
      .map((i) => ({ token: `i:${i.key}`, label: labelOf(`i:${i.key}`), raw: i.name, rank: 1 })),
  ].filter((c) => !chosen.includes(c.token));
  const score = (c) => {
    const label = c.label.toLowerCase();
    const raw = c.raw.toLowerCase();
    if (label.startsWith(q) || raw.startsWith(q)) return 0;
    if (label.split(/\s+/).some((w) => w.startsWith(q)) || raw.split(/\s+/).some((w) => w.startsWith(q))) return 1;
    if (label.includes(q) || raw.includes(q)) return 2;
    return -1;
  };
  return candidates
    .map((c) => ({ ...c, score: score(c) }))
    .filter((c) => c.score >= 0)
    .sort((a, b) => a.score - b.score || a.rank - b.rank || a.label.localeCompare(b.label))
    .slice(0, limit);
};
