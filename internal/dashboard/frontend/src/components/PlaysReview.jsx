import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';

const VERDICTS = [['1', 'great'], ['2', 'fine'], ['3', 'not_a_highlight']];

const typing = (e) => e.target instanceof HTMLElement && (e.target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName));

// PlaysReview steps through a queue of ranked plays, each opened in the Replay Viewer, for a reviewer to judge
// in one key press each: how good a highlight it is, whether the camera framed it badly, and a note. Every
// verdict is kept with what the ranking knew of the play, to tune the ranking and the camera from.
export default function PlaysReview({ queue, index, onIndex, onVerdict, onClose }) {
  const t = useT();
  const item = queue[index];
  const [camera, setCamera] = useState(false);
  const [note, setNote] = useState('');
  const noteRef = useRef(null);
  useEffect(() => { setCamera(false); setNote(''); }, [index]);

  const judge = (verdict) => {
    if (!item) return;
    onVerdict(item, { verdict, camera_off: camera, note: note.trim() });
    if (index < queue.length - 1) onIndex(index + 1);
  };
  const step = (by) => onIndex(Math.max(0, Math.min(queue.length - 1, index + by)));

  useEffect(() => {
    const onKey = (e) => {
      if (e.metaKey || e.ctrlKey || e.altKey || typing(e)) return;
      const verdict = VERDICTS.find(([key]) => key === e.key);
      if (verdict) { e.preventDefault(); judge(verdict[1]); return; }
      if (e.key === 'c' || e.key === 'C') { e.preventDefault(); setCamera((c) => !c); return; }
      if (e.key === '.') { e.preventDefault(); step(1); return; }
      if (e.key === ',') { e.preventDefault(); step(-1); return; }
      if (e.key === '/') { e.preventDefault(); noteRef.current?.focus(); }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  if (!item) return null;
  const o = item.event.outcome;
  const done = queue.filter((q) => q.verdict).length;
  return (
    <div className="plays-review" role="region" aria-label={t('review.title')}>
      <div className="plays-review-head">
        <button type="button" className="plays-review-step" onClick={() => step(-1)} disabled={index === 0} aria-label={t('review.previous')} data-tip={t('review.previous')}>‹</button>
        <span className="plays-review-pos">{index + 1} / {queue.length}</span>
        <button type="button" className="plays-review-step" onClick={() => step(1)} disabled={index === queue.length - 1} aria-label={t('review.next')} data-tip={t('review.next')}>›</button>
        <span className="plays-review-facts">
          <b>{item.event.type}</b>
          <span>{t('review.rank', { rank: item.rank })}</span>
          <span>{t('review.score', { score: item.score })}</span>
          {o ? <span>{t('review.trade', { killed: o.killed, lost: o.lost })}</span> : null}
          {o?.workers ? <span>{t('review.workers', { count: o.workers })}</span> : null}
          {o?.town_hall ? <span>{t('review.townHall')}</span> : null}
          {item.verdict ? <span className="plays-review-was">{t('review.was', { verdict: t(`review.verdicts.${item.verdict}`) })}</span> : null}
        </span>
        <span className="plays-review-done">{t('review.done', { done, total: queue.length })}</span>
        <button type="button" className="plays-review-close" onClick={onClose} aria-label={t('review.close')} data-tip={t('review.close')}>×</button>
      </div>
      <div className="plays-review-row">
        {VERDICTS.map(([key, verdict]) => (
          <button key={verdict} type="button" className={`plays-review-verdict plays-review-verdict--${verdict}`} onClick={() => judge(verdict)}>
            <kbd>{key}</kbd> {t(`review.verdicts.${verdict}`)}
          </button>
        ))}
        <button type="button" className={`plays-review-verdict plays-review-camera${camera ? ' is-on' : ''}`} aria-pressed={camera} onClick={() => setCamera((c) => !c)}>
          <kbd>C</kbd> {t('review.cameraOff')}
        </button>
        <input
          ref={noteRef}
          className="plays-review-note"
          value={note}
          maxLength={500}
          placeholder={t('review.notePlaceholder')}
          onChange={(e) => setNote(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Escape') { e.preventDefault(); e.currentTarget.blur(); }
            if (e.key === 'Enter') { e.preventDefault(); e.currentTarget.blur(); }
          }}
        />
      </div>
    </div>
  );
}
