import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { frameAt } from '../lib/hdClip';
import { mmss } from '../lib/boStory';
import { OBSERVER } from '../lib/autoCam';
import { bySecond, newNoteId, sceneOf } from '../lib/viewerNotes';

const STORAGE_KEY = 'screpdb.viewerNotes';
const URL = '/api/custom/viewer-notes';

const isTyping = (target) => {
  const tag = String(target?.tagName || '').toLowerCase();
  return target?.isContentEditable || tag === 'input' || tag === 'textarea' || tag === 'select';
};

const send = (note) => fetch(URL, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(note) })
  .then((r) => { if (!r.ok) throw new Error(`note ${r.status}`); });

// ViewerNotes is the reviewer's view of the Replay Viewer, off until R turns it on: N holds the game to write a note
// on what it shows until it is saved (Enter) or dropped (Esc), and the game's notes are listed, each opening the
// viewer where it was taken. Notes go to viewer-notes.jsonl in the app's data folder, with the view, the camera,
// the units selected and, in Auto-cam, the camera's recent choices.
export default function ViewerNotes({ stage, mode, event, selected, fogIds, onOpen, autoCam, replayId, fileName, second, zoom, players, paused, setPaused }) {
  const t = useT();
  const [on, setOn] = useState(() => {
    try { return window.localStorage.getItem(STORAGE_KEY) === '1'; } catch { return false; }
  });
  const [draft, setDraft] = useState(null);
  const [notes, setNotes] = useState([]);
  const [failed, setFailed] = useState(false);
  const wasPaused = useRef(false);
  const nameOf = (slotOrId) => players.find((p) => p.id === slotOrId)?.name || '';
  const frame = frameAt(Number(second) || 0);
  const shot = mode === 'auto' ? autoCam?.shotAt(frame) || null : null;

  const load = useCallback(() => fetch(`${URL}?replay=${replayId}`)
    .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`notes ${r.status}`))))
    .then((data) => setNotes(bySecond(data.notes || [])))
    .catch(() => setFailed(true)), [replayId]);
  useEffect(() => { if (on) load(); }, [on, load]);

  const describe = (s) => (s ? { kind: s.kind, second: Math.round((s.frame * 42) / 100) / 10, score: s.score, value: s.value, player: nameOf(s.player) || undefined, x: Math.round(s.x), y: Math.round(s.y), w: Math.round(s.w) } : null);

  const startDraft = (note) => {
    wasPaused.current = paused;
    setPaused(true);
    setFailed(false);
    setDraft(note);
  };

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
        startDraft({
          id: newNoteId(),
          replay_id: replayId,
          file_name: fileName,
          second: Number(second) || 0,
          ...sceneOf(stage?.current, selected),
          mode,
          event: event ? { type: event.type, second: event.second } : undefined,
          pov: mode === 'auto' ? (autoCam?.pov === OBSERVER ? OBSERVER : nameOf(autoCam?.pov)) : undefined,
          zoom: mode === 'auto' ? zoom : undefined,
          fog: (fogIds || []).map(nameOf).filter(Boolean),
          shot: describe(shot) || undefined,
          recent_shots: mode === 'auto' ? (autoCam?.recentShots(frame) || []).map(describe) : undefined,
          note: '',
        });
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
  const keep = (note) => send(note).then(load).catch(() => setFailed(true));
  // A note that could not be saved stays open, so what was written is not lost.
  const save = () => {
    const note = { ...draft, note: draft.note.trim() };
    if (!note.note) {
      close();
      return;
    }
    send(note).then(() => { close(); load(); }).catch(() => setFailed(true));
  };
  const label = !shot ? '' : shot.kind === 'fight' ? `⚔ ${shot.score} · ${shot.value}` : `👁 ${nameOf(shot.player)}`;
  return (
    <div className="viewer-notes">
      <div className="viewer-notes-shot">
        <kbd>N</kbd>
        <span>{label}</span>
        {failed ? <span role="alert">⚠</span> : null}
      </div>
      {draft ? (
        <textarea
          className="viewer-notes-draft"
          autoFocus
          value={draft.note}
          placeholder={t('viewer.notePlaceholder')}
          onChange={(e) => setDraft({ ...draft, note: e.target.value })}
          onKeyDown={(e) => {
            if (e.key === 'Escape') { e.preventDefault(); close(); }
            if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); save(); }
          }}
        />
      ) : null}
      {notes.length ? (
        <ul className="viewer-notes-list">
          {notes.map((n) => (
            <li key={n.id}>
              <button type="button" className="viewer-notes-open" onClick={() => onOpen(n)}><strong>{mmss(Math.floor(n.second || 0))}</strong>{n.note}</button>
              <button type="button" onClick={() => startDraft(n)}>✎</button>
              <button type="button" onClick={() => keep({ id: n.id, replay_id: n.replay_id, deleted: true })}>✕</button>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}
