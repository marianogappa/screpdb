// Bump together with gameAssetIconRenderVersion in internal/dashboard/game_asset_handlers.go
// when icon renderer output changes (scmapanalyzer assets, mapping, etc.).
export const GAME_ASSET_ICON_RENDER_VERSION = '6';

// Bump together with gameAssetMapRenderVersion in internal/dashboard/game_asset_handlers.go
// so browsers refetch map crops after the map renderer changes.
export const GAME_ASSET_MAP_RENDER_VERSION = '2';

// iconQuery adds the optional player color (the sprite's team-color areas take it, as in the game) and
// variant ("burrowed"). Colors other than #rrggbb are ignored, leaving the sprite untinted.
const iconQuery = (mapKey, { color, variant, shadow } = {}) => {
  let q = `name=${encodeURIComponent(mapKey)}&v=${encodeURIComponent(GAME_ASSET_ICON_RENDER_VERSION)}`;
  const hex = /^#([0-9a-f]{6})$/i.exec(String(color || '').trim());
  if (hex) q += `&color=${hex[1].toLowerCase()}`;
  if (variant) q += `&variant=${encodeURIComponent(variant)}`;
  if (shadow) q += '&shadow=1';
  return q;
};

const unitIconURL = (mapKey, opts) => `/api/custom/game-assets/unit?${iconQuery(mapKey, opts)}`;

export const getUpgradeIcon = (name) => (String(name || '').trim()
  ? `/api/custom/game-assets/upgrade?name=${encodeURIComponent(String(name).trim())}&v=${encodeURIComponent(GAME_ASSET_ICON_RENDER_VERSION)}`
  : null);

const RESOURCE_RACES = new Set(['terran', 'protoss', 'zerg']);

// getResourceIcon is the game's top bar icon for 'minerals' or 'gas', which each race draws its own way.
export const getResourceIcon = (resource, race) => {
  const key = String(race || '').toLowerCase();
  const name = resource === 'gas' ? `gas_${RESOURCE_RACES.has(key) ? key : 'terran'}` : resource;
  return `/api/custom/game-assets/resource?name=${name}&v=${encodeURIComponent(GAME_ASSET_ICON_RENDER_VERSION)}`;
};

const buildingIconURL = (mapKey, opts) => `/api/custom/game-assets/building?${iconQuery(mapKey, opts)}`;

export const normalizeUnitName = (value) =>
  String(value || '')
    .toLowerCase()
    .replace(/\s+/g, '')
    .replace(/[^a-z0-9]/g, '');

const stripRacePrefix = (normalized) => {
  const prefixes = ['terran', 'protoss', 'zerg'];
  for (const prefix of prefixes) {
    if (normalized.startsWith(prefix) && normalized.length > prefix.length) {
      return normalized.slice(prefix.length);
    }
  }
  return normalized;
};

const stripModeSuffix = (withoutRace) =>
  withoutRace.replace(/siegemode$/, '').replace(/tankmode$/, '').replace(/turret$/, '');

const resolveIconMapKey = (unitType) => {
  const normalized = normalizeUnitName(unitType);
  if (!normalized) return '';
  const tryKeys = (key) => {
    if (!key) return '';
    if (gameAssetIconURLKeys.has(key)) return key;
    return '';
  };
  const a = tryKeys(normalized);
  if (a) return a;
  const b = tryKeys(stripRacePrefix(normalized));
  if (b) return b;
  const c = tryKeys(stripModeSuffix(stripRacePrefix(normalized)));
  return c || '';
};

const gameAssetIconURLKeys = new Set([
  'probe',
  'scv',
  'drone',
  'arbiter',
  'protossarbiter',
  'corsair',
  'protosscorsair',
  'scout',
  'protossscout',
  'reaver',
  'protossreaver',
  'overlord',
  'zergoverlord',
  'scourge',
  'zergscourge',
  'observer',
  'protossobserver',
  'carrier',
  'battlecruiser',
  'terranbattlecruiser',
  'dropship',
  'terrandropship',
  'sciencevessel',
  'terransciencevessel',
  'wraith',
  'terranwraith',
  'marine',
  'siegetank',
  'siegetanktankmode',
  'siegetankturrettankmode',
  'terransiegetanksiegemode',
  'siegetankturretsiegemode',
  'zealot',
  'dragoon',
  'zergling',
  'hydralisk',
  'mutalisk',
  'ultralisk',
  'goliath',
  'vulture',
  'medic',
  'defiler',
  'zergdefiler',
  'firebat',
  'darktemplar',
  'hightemplar',
  'lurker',
  'archon',
  'ghost',
  'valkyrie',
  'devourer',
  'darkarchon',
  'guardian',
  'infestedterran',
  'queen',
  'shuttle',
  'academy',
  'arbitertribunal',
  'armory',
  'assimilator',
  'barracks',
  'bunker',
  'citadelofadun',
  'commandcenter',
  'comsat',
  'controltower',
  'covertops',
  'creepcolony',
  'cyberneticscore',
  'defilermound',
  'engineeringbay',
  'evolutionchamber',
  'extractor',
  'factory',
  'fleetbeacon',
  'forge',
  'gateway',
  'greaterspire',
  'hatchery',
  'hive',
  'hydraliskden',
  'infestedcc',
  'lair',
  'machineshop',
  'missileturret',
  'nexus',
  'nyduscanal',
  'observatory',
  'photoncannon',
  'physicslab',
  'pylon',
  'queensnest',
  'refinery',
  'roboticsfacility',
  'roboticssupportbay',
  'sciencefacility',
  'shieldbattery',
  'spawningpool',
  'spire',
  'sporecolony',
  'stargate',
  'starport',
  'sunkencolony',
  'supplydepot',
  'templararchives',
  'ultraliskcavern',
]);

const buildingKeys = new Set([
  'academy',
  'arbitertribunal',
  'armory',
  'assimilator',
  'barracks',
  'bunker',
  'citadelofadun',
  'commandcenter',
  'comsat',
  'controltower',
  'covertops',
  'creepcolony',
  'cyberneticscore',
  'defilermound',
  'engineeringbay',
  'evolutionchamber',
  'extractor',
  'factory',
  'fleetbeacon',
  'forge',
  'gateway',
  'greaterspire',
  'hatchery',
  'hive',
  'hydraliskden',
  'infestedcc',
  'lair',
  'machineshop',
  'missileturret',
  'nexus',
  'nyduscanal',
  'observatory',
  'photoncannon',
  'physicslab',
  'pylon',
  'queensnest',
  'refinery',
  'roboticsfacility',
  'roboticssupportbay',
  'sciencefacility',
  'shieldbattery',
  'spawningpool',
  'spire',
  'sporecolony',
  'stargate',
  'starport',
  'sunkencolony',
  'supplydepot',
  'templararchives',
  'ultraliskcavern',
]);

// spriteKeyOf is the asset name a unit type resolves to, or '' when there is no sprite.
export const spriteKeyOf = (unitType) => resolveIconMapKey(unitType);

export const getUnitIcon = (unitType, opts) => {
  const key = resolveIconMapKey(unitType);
  if (!key) return null;
  if (buildingKeys.has(key)) {
    return buildingIconURL(key, opts);
  }
  return unitIconURL(key, opts);
};

// getWorkerIconForRace maps a race string ("Protoss"/"Terran"/"Zerg") to its
// worker icon. Used by the game list to prefix player names with the player's
// race-of-choice at a glance.
export const getWorkerIconForRace = (race) => {
  switch (String(race || '').toLowerCase()) {
    case 'protoss': return getUnitIcon('probe');
    case 'terran':  return getUnitIcon('scv');
    case 'zerg':    return getUnitIcon('drone');
    default:        return null;
  }
};
