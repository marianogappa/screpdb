import React from 'react';
import { useT } from '../lib/i18nContext';

// EngineProgressNote is the game report's running-engine pill for views built on many games: it says the
// engine pass is still going, and links to the spicy settings where it can be sped up.
export default function EngineProgressNote({ coverage, allCores, onSpeedUp }) {
  const t = useT();
  const games = Number(coverage?.games) || 0;
  const total = Number(coverage?.total) || 0;
  if (!coverage || coverage.state === 'off' || coverage.state === 'failed' || total === 0 || games >= total) return null;
  return (
    <span className="engine-notice engine-notice--running" role="status">
      <span>{t('engine.progress.skill', { games, total })}</span>
      {!allCores && onSpeedUp ? (
        <button type="button" className="engine-speedup-link" onClick={onSpeedUp}>{t('engine.speedup.link')}</button>
      ) : null}
    </span>
  );
}
