import React, { useEffect, useMemo, useState } from 'react';
import { api } from '../api';
import { useT } from '../lib/i18nContext';
import { formatDuration } from '../lib/formatters';
import { eventHighlightKey } from '../lib/reel';
import { clipSource, savedShort } from '../lib/highlights';

// HighlightVideo lists the player's best plays from their recent games, best first, to tick into the highlight
// reel and make a video of. A tick is a star: the same play is starred in the Replay Viewer, and stays.
export default function HighlightVideo({ playerKey, highlights, titleOf, onWatch, onMakeVideo, onReview }) {
  const t = useT();
  const [plays, setPlays] = useState(null);
  const [error, setError] = useState('');
  useEffect(() => {
    let cancelled = false;
    setPlays(null);
    setError('');
    api.getPlayerPlays(playerKey)
      .then((list) => { if (!cancelled) setPlays(list); })
      .catch((err) => { if (!cancelled) setError(err.message || String(err)); });
    return () => { cancelled = true; };
  }, [playerKey]);

  const ticked = useMemo(() => (plays || []).filter((p) => highlights.isStarred(p.game.replay_id, p.event)), [plays, highlights]);
  const makeVideo = () => {
    const order = new Map(highlights.list.map((h, i) => [h.id, i]));
    const sources = ticked.map((p) => {
      const h = highlights.byKey.get(eventHighlightKey(p.game.replay_id, p.event));
      return clipSource({ key: h?.id || eventHighlightKey(p.game.replay_id, p.event), highlightId: h?.id, replayId: p.game.replay_id, event: p.event, game: p.game, title: h?.title || titleOf(p.event), trimIn: h?.trim_in, trimOut: h?.trim_out, short: h ? savedShort(h) : true });
    });
    sources.sort((a, b) => (order.get(a.highlightId) ?? 0) - (order.get(b.highlightId) ?? 0));
    onMakeVideo(sources);
  };

  if (error) return <div className="workflow-card plays-card"><p className="plays-note">{error}</p></div>;
  if (!plays) return <div className="workflow-card plays-card"><p className="plays-note">{t('plays.finding')}</p></div>;
  return (
    <div className="workflow-card plays-card">
      <div className="plays-head">
        <p className="plays-note">{plays.length ? t('plays.intro') : t('plays.empty')}</p>
        {onReview ? (
          <span className="plays-review-start">
            <button type="button" className="video-secondary" onClick={() => onReview('top')}>{t('review.startTop')}</button>
            <button type="button" className="video-secondary" onClick={() => onReview('random')}>{t('review.startRandom')}</button>
            <button type="button" className="video-secondary" onClick={() => onReview('kinds')}>{t('review.startKinds')}</button>
          </span>
        ) : null}
        {plays.length ? (
          <button type="button" className="video-primary plays-make" disabled={!ticked.length} onClick={makeVideo}>
            {t('plays.make', { count: ticked.length })}
          </button>
        ) : null}
      </div>
      <ol className="plays-list">
        {plays.map((p) => {
          const on = highlights.isStarred(p.game.replay_id, p.event);
          const others = p.game.players.filter((x) => x.player_id !== p.event.actor?.player_id).map((x) => x.name).join(', ');
          return (
            <li key={eventHighlightKey(p.game.replay_id, p.event)} className={`plays-row${on ? ' is-on' : ''}`}>
              <label className="plays-tick">
                <input type="checkbox" checked={on} onChange={() => highlights.star(p.game.replay_id, p.event, !on).catch(() => {})} aria-label={t('plays.tick')} />
              </label>
              <div className="plays-body">
                <span className="plays-title">{titleOf(p.event)}</span>
                <span className="plays-meta">
                  {[p.game.replay_date ? String(p.game.replay_date).slice(0, 10) : '', p.game.map_name, others ? t('plays.versus', { players: others }) : '', formatDuration(p.event.second)].filter(Boolean).join(' · ')}
                </span>
              </div>
              <button type="button" className="video-secondary plays-watch" onClick={() => onWatch(p)}>{t('plays.watch')}</button>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
