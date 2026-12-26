import { slugKey } from './i18n';
import { getUpgradeIcon } from './gameAssets';
import { shortUpgradeName } from './upgradeName.js';

// upgradeLabel is an upgrade's short name in the reader's language, with its level if it has levels.
export const upgradeLabel = (t, u) => shortUpgradeName(u, String(t.server(`server.name.${slugKey(u.name)}`, u.name) || ''));

// calloutLabel is what a callout from calloutsIn says, in the reader's language.
export function calloutLabel(t, c) {
  if (c.kind === 'kills') return t('viewer.killStreak', { count: c.count });
  return t('viewer.upgradeDone', { name: upgradeLabel(t, c) });
}

export const calloutIcon = (c) => (c.kind === 'kills' ? null : getUpgradeIcon(c.name) || null);
