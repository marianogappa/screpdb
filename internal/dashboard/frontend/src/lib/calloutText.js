import { slugKey } from './i18n';
import { getUpgradeIcon } from './gameAssets';
import { shortUpgradeName } from './upgradeName.js';
import { unitName } from './boStory.js';
import { nth } from './buildingCounts.js';

// upgradeLabel is an upgrade's short name in the reader's language, with its level if it has levels.
export const upgradeLabel = (t, u) => shortUpgradeName(u, String(t.server(`server.name.${slugKey(u.name)}`, u.name) || ''));

// calloutLabel is what a callout from calloutsIn says, in the reader's language.
export function calloutLabel(t, c) {
  if (c.kind === 'kills') return t('viewer.killStreak', { count: c.count });
  if (c.kind === 'group') return t('viewer.unitCount', { count: c.count, unit: unitName(t, c.name) });
  if (c.kind === 'building') return t('viewer.nthBuilding', { nth: nth(c.count, t.locale), unit: unitName(t, c.name) });
  if (c.kind === 'spire') return t('viewer.spireDoneIn', { seconds: c.seconds });
  if (c.kind === 'hatching') return t.plural('viewer.mutalisksHatching', c.count);
  if (c.kind === 'lost' || c.kind === 'cancelled') return t(`viewer.research${c.kind === 'lost' ? 'Lost' : 'Cancelled'}`, { name: upgradeLabel(t, c) });
  return t('viewer.upgradeDone', { name: upgradeLabel(t, c) });
}

export const calloutIcon = (c) => (c.kind === 'kills' ? null : getUpgradeIcon(c.name) || null);
