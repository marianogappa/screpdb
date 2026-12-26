import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';

// ClipDownloadMenu is the stage's download button: a video of the clip on screen, or of the whole game's summary.
// fresh points the button out as it arrives, until onSeen.
export default function ClipDownloadMenu({ onClip, onSummary, fresh = false, onSeen }) {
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
  const pick = (fn) => () => {
    setOpen(false);
    fn();
  };
  return (
    <div className="clip-download" ref={ref}>
      <button
        type="button"
        className={`stage-clip-btn${open ? ' is-on' : ''}${fresh ? ' is-fresh' : ''}`}
        onAnimationEnd={onSeen}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={t('video.downloadTip')}
        data-tip={open ? undefined : t('video.downloadTip')}
        onClick={() => setOpen((v) => !v)}
      >
        <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 4v11M7 10l5 5 5-5M5 19h14" /></svg>
      </button>
      {open ? (
        <div className="clip-download-menu" role="menu">
          <button type="button" role="menuitem" disabled={!onClip} onClick={onClip ? pick(onClip) : undefined}>{t('video.thisClip')}</button>
          <button type="button" role="menuitem" disabled={!onSummary} onClick={onSummary ? pick(onSummary) : undefined}>{t('video.gameSummary')}</button>
        </div>
      ) : null}
    </div>
  );
}
