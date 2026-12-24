import React, { useEffect, useState, useSyncExternalStore } from 'react';
import { api } from '../api';
import { useT } from '../lib/i18nContext';
import { sbDownloads } from '../lib/sbDownloads';

const useCooldownSeconds = () => {
  const [, tick] = useState(0);
  const ms = sbDownloads.cooldownMs();
  useEffect(() => {
    if (ms <= 0) return undefined;
    const timer = setTimeout(() => tick((n) => n + 1), Math.min(ms, 250));
    return () => clearTimeout(timer);
  });
  return Math.ceil(ms / 1000);
};

export default function SBDownloadButton({ game, onOpen }) {
  const t = useT();
  useSyncExternalStore(sbDownloads.subscribe, sbDownloads.version);
  const calm = useCooldownSeconds();
  const view = sbDownloads.view(game.id, game);
  const errorText = view.error ? t(`player.sb.download.error.${view.error}`) : '';

  if (view.state === 'done') {
    return (
      <button type="button" className="btn-switch wbg-dl-button" onClick={() => sbDownloads.open(game.id, view.replayId, api, onOpen)}>
        {t('player.sb.download.open')}
      </button>
    );
  }
  if (game.no_replay && view.state === 'idle') return null;
  if (view.state === 'downloading' || view.state === 'ingesting') {
    return (
      <button type="button" className="btn-switch wbg-dl-button" disabled aria-label={t('player.sb.download.downloading')} title={t('player.sb.download.downloading')}>
        <span className="wbg-dl-spinner" />
      </button>
    );
  }
  if (view.state === 'failed' && view.permanent) {
    return (
      <span className="wbg-dl-error" title={errorText}>{errorText}</span>
    );
  }
  const retry = view.state === 'failed';
  return (
    <button
      type="button"
      className="btn-switch wbg-dl-button"
      disabled={calm > 0}
      title={retry ? errorText : undefined}
      onClick={() => sbDownloads.start(game.id, api)}
    >
      {calm > 0 ? t('player.sb.download.calm', { seconds: calm })
        : t(retry ? 'player.sb.download.retry' : 'player.sb.download.download')}
    </button>
  );
}
