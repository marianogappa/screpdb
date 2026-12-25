import { slugKey } from './i18n';
import { getUpgradeIcon } from './gameAssets';

// Upgrades bought again and again (weapons, armour, shields) say which level they reached.
const LEVELLED = /(Weapons|Armor|Plating|Attacks|Carapace|Shields)\b/;
// A name's note in brackets is for the unit box; over the map it is noise.
const plain = (name) => String(name || '').replace(/\s*\(.*\)\s*$/, '');

// calloutLabel is what a callout from calloutsIn says, in the reader's language.
export function calloutLabel(t, c) {
  if (c.kind === 'kills') return t('viewer.killStreak', { count: c.count });
  const name = plain(t.server(`server.name.${slugKey(c.name)}`, c.name));
  return c.kind === 'upgrade' && c.level > 0 && LEVELLED.test(c.name) ? `+${c.level} ${name}` : name;
}

export const calloutIcon = (c) => (c.kind === 'kills' ? null : getUpgradeIcon(c.name) || null);
