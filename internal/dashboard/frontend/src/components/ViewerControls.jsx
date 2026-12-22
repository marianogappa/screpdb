import React from 'react';
import { useT } from '../lib/i18nContext';
import { OBSERVER } from '../lib/autoCam';

const Icon = ({ children }) => (
  <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
    {children}
  </svg>
);

const ARROWS = { events: ['←', '→'], auto: [], manual: ['←', '↑', '↓', '→'] };
export const VIEW_MODES = ['events', 'auto', 'manual'];

// ViewerControls is how the Replay Viewer plays: event to event, an automatic camera (the Observer's, or a
// player's own), or the reader's own camera over the game as it plays on; the keys each way answers to;
// pausing; and the game's sound, off until asked for. V steps through every view; its key lights up whenever
// a view is picked by hand, so the key teaches itself.
export default function ViewerControls({ mode, onMode, pov, povs = [], onPov, keyLit = false, paused, onPause, muted, onMute, review = null }) {
  const t = useT();
  return (
    <div className="viewer-controls">
      <div className="viewer-mode" role="group">
        {VIEW_MODES.map((m) => (
          <button key={m} type="button" className={`viewer-mode-option${mode === m ? ' is-on' : ''}`} aria-pressed={mode === m} onClick={() => onMode(m)}>
            {t(`viewer.${m}`)}
          </button>
        ))}
      </div>
      <kbd className={`viewer-cycle-key${keyLit ? ' is-lit' : ''}`} data-tip={t('viewer.nextView')} aria-label={t('viewer.nextView')}>V</kbd>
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
      {mode === 'auto' ? (
        <div className="viewer-povs" role="group">
          {[{ id: OBSERVER, name: t('viewer.observer') }, ...povs].map((p) => (
            <button
              key={p.id}
              type="button"
              className={`viewer-pov${pov === p.id ? ' is-on' : ''}`}
              aria-pressed={pov === p.id}
              style={p.css ? { '--pov-color': p.css } : undefined}
              onClick={() => onPov(p.id)}
            >
              {p.css ? <span className="viewer-pov-dot" /> : <span className="viewer-pov-eye" aria-hidden="true">👁</span>}
              {p.name}
            </button>
          ))}
        </div>
      ) : null}
      {review}
    </div>
  );
}
