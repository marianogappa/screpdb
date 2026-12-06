import React, { useEffect, useState } from 'react';
import { t } from '../lib/i18nContext';

export const STAR_NOTE_MAX = 30;

export function StarButton({ starred, onToggle, className = '' }) {
  const label = starred ? t('games.star.remove') : t('games.star.add');
  return (
    <button
      type="button"
      className={`game-star${starred ? ' game-star--on' : ''} ${className}`.trim()}
      aria-pressed={starred}
      aria-label={label}
      title={label}
      onClick={(event) => {
        event.stopPropagation();
        onToggle(!starred);
      }}
    >
      <span className="game-star-glyph" aria-hidden="true">{starred ? '★' : '☆'}</span>
      <span>{starred ? t('omnibar.axis.starred') : t('games.star.add')}</span>
    </button>
  );
}

export function StarNoteInput({ note, onSave }) {
  const [draft, setDraft] = useState(note || '');
  useEffect(() => { setDraft(note || ''); }, [note]);
  const commit = () => {
    if (draft.trim() !== (note || '')) onSave(draft.trim());
  };
  return (
    <input
      type="text"
      className="game-star-note-input"
      value={draft}
      maxLength={STAR_NOTE_MAX}
      placeholder={t('games.star.notePlaceholder')}
      onChange={(event) => setDraft(event.target.value)}
      onBlur={commit}
      onKeyDown={(event) => {
        if (event.key === 'Enter') event.currentTarget.blur();
        if (event.key === 'Escape') {
          setDraft(note || '');
          event.currentTarget.blur();
        }
      }}
    />
  );
}
