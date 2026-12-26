import React from 'react';
import { useT } from '../lib/i18nContext';

// ResultCard closes a game played to its end with who won it: [{ id, name, css }].
export default function ResultCard({ winners }) {
  const t = useT();
  return (
    <div className="result-card" role="status">
      <span className="result-card-crown" aria-hidden="true">👑</span>
      <span className="result-card-label">{t('common.winner')}</span>
      <span className="result-card-names">
        {winners.map((w) => <strong key={w.id} style={{ '--winner': w.css }}>{w.name}</strong>)}
      </span>
    </div>
  );
}
