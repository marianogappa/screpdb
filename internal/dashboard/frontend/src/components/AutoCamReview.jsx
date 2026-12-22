import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { frameAt } from '../lib/hdClip';
import { OBSERVER } from '../lib/autoCam';

const STORAGE_KEY = 'screpdb.autocamReview';

const isTyping = (target) => {
  const tag = String(target?.tagName || '').toLowerCase();
  return target?.isContentEditable || tag === 'input' || tag === 'textarea' || tag === 'select';
};

// AutoCamReview is the reviewer's view of the Auto-cam, off until R turns it on: what the camera is showing
// and why, and N to write a note on it, which pauses the game until it is saved (Enter) or dropped (Esc).
// Notes go to autocam-notes.jsonl in the app's data folder, with the moment and the camera's recent choices.
export default function AutoCamReview({ autoCam, replayId, fileName, second, zoom, players, paused, setPaused }) {
  const t = useT();
  const [on, setOn] = useState(() => {
    try { return window.localStorage.getItem(STORAGE_KEY) === '1'; } catch { return false; }
  });
  const [draft, setDraft] = useState(null);
  const [saved, setSaved] = useState(false);
  const wasPaused = useRef(false);
  const nameOf = (slotOrId) => players.find((p) => p.id === slotOrId)?.name || '';
  const frame = frameAt(Number(second) || 0);
  const shot = autoCam?.shotAt(frame) || null;

  useEffect(() => {
    const onKey = (e) => {
      if (isTyping(e.target) || e.metaKey || e.ctrlKey || e.altKey) return;
      if (e.key === 'r' || e.key === 'R') {
        e.preventDefault();
        setOn((v) => {
          try { window.localStorage.setItem(STORAGE_KEY, v ? '0' : '1'); } catch { /* private mode */ }
          return !v;
        });
        return;
      }
      if ((e.key === 'n' || e.key === 'N') && on && draft == null) {
        e.preventDefault();
        wasPaused.current = paused;
        setPaused(true);
        setSaved(false);
        setDraft({ text: '', second: Number(second) || 0, shot, recent: autoCam?.recentShots(frame) || [] });
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  if (!on) return null;
  const close = () => {
    setDraft(null);
    setPaused(wasPaused.current);
  };
  const save = async () => {
    const text = draft.text.trim();
    if (text) {
      const describe = (s) => (s ? { kind: s.kind, second: Math.round((s.frame * 42) / 100) / 10, score: s.score, value: s.value, player: nameOf(s.player) || undefined, x: Math.round(s.x), y: Math.round(s.y), w: Math.round(s.w) } : null);
      await fetch('/api/custom/autocam-notes', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          replay_id: replayId,
          file_name: fileName,
          second: draft.second,
          pov: autoCam?.pov === OBSERVER ? OBSERVER : nameOf(autoCam?.pov),
          zoom,
          shot: describe(draft.shot),
          recent_shots: draft.recent.map(describe),
          note: text,
        }),
      }).then((r) => setSaved(r.ok)).catch(() => setSaved(false));
    }
    close();
  };
  const label = !shot ? '' : shot.kind === 'fight' ? `⚔ ${shot.score} · ${shot.value}` : `👁 ${nameOf(shot.player)}`;
  return (
    <div className="autocam-review">
      <div className="autocam-review-shot">
        <span>{label}</span>
        <kbd>N</kbd>
        {saved ? <span className="autocam-review-saved" aria-live="polite">✓</span> : null}
      </div>
      {draft ? (
        <textarea
          className="autocam-review-note"
          autoFocus
          value={draft.text}
          placeholder={t('viewer.notePlaceholder')}
          onChange={(e) => setDraft({ ...draft, text: e.target.value })}
          onKeyDown={(e) => {
            if (e.key === 'Escape') { e.preventDefault(); close(); }
            if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); save(); }
          }}
        />
      ) : null}
    </div>
  );
}
