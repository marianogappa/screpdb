import React from 'react';
import { t as tStatic, useT } from '../../lib/i18nContext';

export const MIN_PLAYER_GAMES = 3;

export const buildOrderLabel = (group) => {
  const label = String(group?.build_order || '');
  if (!group?.feature_key) return tStatic.buildLabel(label);
  return tStatic.buildLabel(tStatic.serverExact(`server.marker.${group.feature_key}.name`, label));
};

export const hasPlayerReference = (group) => (group?.events || []).some((e) => e.usual_second);

// BuildOrderReferenceSwitch picks what each step is judged against: the usual progamer window, or the
// player's own usual timings from their other games with this opener.
export function BuildOrderReferenceSwitch({ reference, onChange, playerLabel, playerUnavailable, proUnavailable }) {
  const t = useT();
  return (
    <div className={`bo-ref-switch is-${reference}`} role="radiogroup">
      <button
        type="button"
        role="radio"
        aria-checked={reference === 'pro'}
        aria-disabled={proUnavailable ? true : undefined}
        className={reference === 'pro' ? 'is-on' : ''}
        onClick={() => !proUnavailable && onChange('pro')}
        data-tip={proUnavailable || undefined}
      >
        {t('chart.bo.ref.pro')}
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={reference === 'player'}
        aria-disabled={playerUnavailable ? true : undefined}
        className={reference === 'player' ? 'is-on' : ''}
        onClick={() => !playerUnavailable && onChange('player')}
        data-tip={playerUnavailable || undefined}
      >
        {playerLabel}
      </button>
    </div>
  );
}
