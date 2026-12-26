import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { OBSERVER } from '../lib/autoCam';
import { getWorkerIconForRace } from '../lib/gameAssets';

const Icon = ({ children }) => (
  <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
    {children}
  </svg>
);

const ARROW_PATHS = {
  left: 'M9.5 4L5.5 8l4 4',
  right: 'M6.5 4l4 4-4 4',
  up: 'M4 9.5l4-4 4 4',
  down: 'M4 6.5l4 4 4-4',
};

const Key = ({ k }) => (
  <span className="viewer-key">
    {ARROW_PATHS[k] ? <Icon><path d={ARROW_PATHS[k]} /></Icon> : k}
  </span>
);

const Eye = () => (
  <Icon>
    <path d="M1.5 8s2.4-4.5 6.5-4.5S14.5 8 14.5 8s-2.4 4.5-6.5 4.5S1.5 8 1.5 8z" />
    <circle cx="8" cy="8" r="2" />
  </Icon>
);

export const VIEW_MODES = ['events', 'auto', 'manual'];

const MODE_KEYS = {
  events: [{ keys: ['left', 'right'], label: 'viewer.keyStep' }, { keys: ['V'], label: 'viewer.keyView' }, { keys: ['P'], label: 'viewer.keyPause' }],
  auto: [{ keys: ['left', 'right'], label: 'viewer.keySkip' }, { keys: ['V'], label: 'viewer.keyView' }, { keys: ['P'], label: 'viewer.keyPause' }],
  manual: [{ keys: ['left', 'right'], label: 'viewer.keySkip' }, { keys: ['up', 'down'], label: 'viewer.keyScroll' }, { keys: ['V'], label: 'viewer.keyView' }, { keys: ['P'], label: 'viewer.keyPause' }],
};

// KeyTip is a control's hover card: what it does in a line, then each key it answers to, drawn as a key.
function KeyTip({ text, rows = [] }) {
  const t = useT();
  return (
    <span className="viewer-tip" role="tooltip">
      {text ? <span className="viewer-tip-text">{text}</span> : null}
      {rows.map((row) => (
        <span key={row.label} className="viewer-tip-row">
          <span className="viewer-tip-keys">{row.keys.map((k) => <Key key={k} k={k} />)}</span>
          <span>{t(row.label)}</span>
        </span>
      ))}
    </span>
  );
}

// Up to this many players get a button each to see through their eyes; more are picked from a list by name, since a
// row of same looking eyes says little and does not fit.
export const MOST_POV_BUTTONS = 2;

function PovName({ p }) {
  const icon = p.css ? getWorkerIconForRace(p.race) : null;
  return (
    <>
      {p.css ? <span className="viewer-pov-dot" style={{ background: p.css }} /> : <Eye />}
      {icon ? <img className="viewer-pov-race" src={icon} alt="" /> : null}
      <span className="viewer-pov-name">{p.name}</span>
    </>
  );
}

// PovMenu is one button that says whose view plays and opens the list of the others.
function PovMenu({ pov, povs, onPov }) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const ref = useRef(null);
  useEffect(() => {
    if (!open) return undefined;
    const away = (e) => { if (!ref.current?.contains(e.target)) setOpen(false); };
    const esc = (e) => { if (e.key === 'Escape') setOpen(false); };
    document.addEventListener('pointerdown', away);
    window.addEventListener('keydown', esc);
    return () => {
      document.removeEventListener('pointerdown', away);
      window.removeEventListener('keydown', esc);
    };
  }, [open]);
  const choices = [{ id: OBSERVER, name: t('viewer.observer') }, ...povs];
  const current = choices.find((p) => p.id === pov) || choices[0];
  return (
    <div className="viewer-pov-menu" ref={ref}>
      <button type="button" className="viewer-button viewer-pov-toggle" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((v) => !v)}>
        <PovName p={current} />
        <Icon><path d={open ? ARROW_PATHS.down : ARROW_PATHS.up} /></Icon>
      </button>
      {open ? (
        <div className="viewer-pov-list" role="menu">
          {choices.map((p) => (
            <button
              key={p.id}
              type="button"
              role="menuitemradio"
              aria-checked={p.id === current.id}
              className={`viewer-pov-choice${p.id === current.id ? ' is-on' : ''}`}
              onClick={() => { setOpen(false); onPov(p.id); }}
            >
              <PovName p={p} />
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}

// ViewerControls is how the Replay Viewer plays: event to event, an automatic camera (the Observer's, or a
// player's own), or the reader's own camera over the game as it plays on; pausing; the game's sound and
// music, off until asked for; and, in Auto-cam, whose eyes it sees through. The views light up whenever V
// picks one, so the key teaches itself.
// Without summary, that view is not offered yet; summaryFresh points it out as it arrives, until onSummarySeen.
export default function ViewerControls({ summary = true, summaryFresh = false, onSummarySeen, mode, onMode, pov, povs = [], onPov, keyLit = false, paused, onPause, muted, onMute, music = false, onMusic, review = null }) {
  const t = useT();
  return (
    <div className="viewer-controls">
      <div className={`viewer-mode${keyLit ? ' is-lit' : ''}`} role="group">
        {VIEW_MODES.filter((m) => summary || m !== 'events').map((m) => (
          <button
            key={m}
            type="button"
            className={`viewer-mode-option viewer-has-tip${mode === m ? ' is-on' : ''}${m === 'events' && summaryFresh ? ' is-fresh' : ''}`}
            aria-pressed={mode === m}
            onAnimationEnd={m === 'events' ? onSummarySeen : undefined}
            onClick={() => onMode(m)}
          >
            {t(`viewer.${m}`)}
            <KeyTip text={t(`viewer.${m}Tip`)} rows={MODE_KEYS[m]} />
          </button>
        ))}
      </div>
      <button type="button" className="viewer-button viewer-has-tip" aria-pressed={paused} aria-label={paused ? t('viewer.play') : t('viewer.pause')} onClick={onPause}>
        <Icon>{paused ? <path d="M5 3l8 5-8 5z" fill="currentColor" /> : <path d="M5.5 3v10M10.5 3v10" />}</Icon>
        <KeyTip rows={[{ keys: ['P'], label: paused ? 'viewer.play' : 'viewer.pause' }]} />
      </button>
      <button type="button" className="viewer-button" aria-pressed={!muted} aria-label={t('viewer.sound')} data-tip={t('viewer.sound')} onClick={onMute}>
        <Icon>
          <path d="M2.5 6h2.5l3.5-3v10L5 10H2.5z" />
          {muted ? <path d="M11 6l3.5 4M14.5 6L11 10" /> : <path d="M11 5.5a3.5 3.5 0 0 1 0 5M12.5 3.5a6 6 0 0 1 0 9" />}
        </Icon>
      </button>
      {onMusic ? (
        <button type="button" className="viewer-button" aria-pressed={music} aria-label={t('viewer.music')} data-tip={t('viewer.music')} onClick={onMusic}>
          <Icon>
            <path d="M6 12V3.5l7-1.5V10.5" />
            <circle cx="4.5" cy="12" r="1.5" />
            <circle cx="11.5" cy="10.5" r="1.5" />
            {music ? null : <path d="M2.5 2.5l11 11" />}
          </Icon>
        </button>
      ) : null}
      {onPov && mode === 'auto' ? (
        povs.length > MOST_POV_BUTTONS ? <PovMenu pov={pov} povs={povs} onPov={onPov} /> : (
          <span className="viewer-povs" role="group">
            {[{ id: OBSERVER, name: t('viewer.observer') }, ...povs].map((p) => (
              <button
                key={p.id}
                type="button"
                className={`viewer-button viewer-pov${pov === p.id ? ' is-on' : ''}`}
                aria-pressed={pov === p.id}
                aria-label={p.name}
                data-tip={p.name}
                style={p.css ? { '--pov-color': p.css } : undefined}
                onClick={() => onPov(p.id)}
              >
                <Eye />
                {p.css ? null : <span className="viewer-pov-obs">{t('viewer.obs')}</span>}
              </button>
            ))}
          </span>
        )
      ) : null}
      {review}
    </div>
  );
}
