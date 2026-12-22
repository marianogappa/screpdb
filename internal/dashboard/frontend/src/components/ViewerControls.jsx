import React from 'react';
import { useT } from '../lib/i18nContext';

const Icon = ({ children }) => (
  <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
    {children}
  </svg>
);

const ARROWS = { events: ['←', '→'], manual: ['←', '↑', '↓', '→'] };

// ViewerControls is how the Replay Viewer plays: event to event, or the reader's own camera over the game
// as it plays on; the keys each way answers to; pausing; and the game's sound, off until asked for.
export default function ViewerControls({ mode, onMode, paused, onPause, muted, onMute }) {
  const t = useT();
  return (
    <div className="viewer-controls">
      <div className="viewer-mode" role="group">
        {['events', 'manual'].map((m) => (
          <button key={m} type="button" className={`viewer-mode-option${mode === m ? ' is-on' : ''}`} aria-pressed={mode === m} onClick={() => onMode(m)}>
            {t(`viewer.${m}`)}
          </button>
        ))}
      </div>
      <span className="viewer-keys" aria-hidden="true">
        {ARROWS[mode].map((a) => <kbd key={a}>{a}</kbd>)}
      </span>
      <button type="button" className="viewer-button" aria-pressed={paused} aria-label={paused ? t('viewer.play') : t('viewer.pause')} data-tip={paused ? t('viewer.play') : t('viewer.pause')} onClick={onPause}>
        <Icon>{paused ? <path d="M5 3l8 5-8 5z" fill="currentColor" /> : <path d="M5.5 3v10M10.5 3v10" />}</Icon>
        <kbd>P</kbd>
      </button>
      <button type="button" className="viewer-button" aria-pressed={!muted} aria-label={t('viewer.sound')} data-tip={t('viewer.sound')} onClick={onMute}>
        <Icon>
          <path d="M2.5 6h2.5l3.5-3v10L5 10H2.5z" />
          {muted ? <path d="M11 6l3.5 4M14.5 6L11 10" /> : <path d="M11 5.5a3.5 3.5 0 0 1 0 5M12.5 3.5a6 6 0 0 1 0 9" />}
        </Icon>
      </button>
    </div>
  );
}
