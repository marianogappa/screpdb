import React, { useCallback, useEffect, useState } from 'react';
import { api } from '../api';
import { useT } from '../lib/i18nContext';

const ALL_REPLAYS = -1;
const REPLAY_LIMITS = [500, 1000, 2000, 5000, ALL_REPLAYS];
const POLL_MS = 3000;

function SpicyRow({ title, body, cost, children }) {
  return (
    <div className="spicy-row">
      <div className="spicy-row-text">
        <div className="spicy-row-title">{title}</div>
        {body ? <div className="spicy-row-body">{body}</div> : null}
        <div className="spicy-row-cost"><span aria-hidden="true">🌶️</span>{cost}</div>
      </div>
      <div className="spicy-row-control">{children}</div>
    </div>
  );
}

function SpicySettingsPanel({ allCores, flagsSaving, onFeatureFlagToggle }) {
  const t = useT();
  const [status, setStatus] = useState(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const refresh = useCallback(async () => {
    try {
      setStatus(await api.getSpicySettings());
    } catch {
      // The panel keeps its last state; the next poll tries again.
    }
  }, []);

  useEffect(() => {
    void refresh();
    const timer = setInterval(refresh, POLL_MS);
    return () => clearInterval(timer);
  }, [refresh]);

  const act = async (call) => {
    setBusy(true);
    setError('');
    try {
      setStatus(await call());
    } catch {
      setError(t('spicy.error'));
    } finally {
      setBusy(false);
    }
  };

  const engine = status?.engine;
  const engineOn = engine?.state === 'running' || engine?.state === 'starting';
  const outdated = Number(engine?.outdated) || 0;
  const queued = Number(engine?.queued) || 0;
  const left = Math.max(queued, Number(engine?.updating) || 0);
  const folderReplays = Number(status?.folder_replays) || 0;
  const maxReplays = Number(status?.max_replays) || 0;
  const number = (n) => n.toLocaleString(t.locale);

  const checking = engine?.state === 'starting' || Boolean(engine?.checking);
  let updateBody = t('spicy.update.upToDate');
  if (!engineOn) updateBody = t('spicy.update.noEngine');
  else if (checking) updateBody = t('spicy.update.checking');
  else if (outdated > 0) updateBody = t.plural('spicy.update.body', outdated, { count: number(outdated) });
  const canUpdate = engineOn && !checking && outdated > 0;

  return (
    <div className="spicy-panel">
      <p className="spicy-intro">{t('spicy.intro')}</p>
      {error ? <div className="error-message">{error}</div> : null}

      <SpicyRow title={t('spicy.cores.title')} body={t('spicy.cores.body')} cost={t('spicy.cores.cost')}>
        <label className="spicy-switch">
          <input
            type="checkbox"
            checked={allCores}
            disabled={flagsSaving}
            onChange={(e) => onFeatureFlagToggle('engine_pass_all_cores', e.target.checked)}
            aria-label={t('spicy.cores.title')}
          />
        </label>
      </SpicyRow>

      <SpicyRow title={t('spicy.update.title')} body={updateBody} cost={t('spicy.update.cost')}>
        {left > 0 ? (
          <div className="spicy-progress">
            <span className="engine-notice engine-notice--running">{t.plural('spicy.update.left', left, { count: number(left) })}</span>
            {queued > 0 ? (
              <button type="button" className="btn-cancel spicy-stop" disabled={busy} onClick={() => act(() => api.setEngineRerun(false))}>
                {t('spicy.update.stop')}
              </button>
            ) : null}
          </div>
        ) : canUpdate ? (
          <button
            type="button"
            className="btn-save"
            disabled={busy}
            onClick={() => act(() => api.setEngineRerun(true))}
          >
            {t.plural('spicy.update.start', outdated, { count: number(outdated) })}
          </button>
        ) : null}
      </SpicyRow>

      <SpicyRow
        title={t('spicy.cap.title')}
        body={folderReplays > 0 ? t.plural('spicy.cap.folder', folderReplays, { count: number(folderReplays) }) : ''}
        cost={t('spicy.cap.cost')}
      >
        <div className="global-filter-option-list" role="radiogroup" aria-label={t('spicy.cap.title')}>
          {REPLAY_LIMITS.map((limit) => {
            const active = limit === maxReplays;
            return (
              <button
                key={limit}
                type="button"
                role="radio"
                aria-checked={active}
                className={`workflow-filter-pill${active ? ' workflow-filter-pill-active' : ''}`}
                disabled={busy || !status}
                onClick={() => !active && act(() => api.setMaxReplays(limit))}
              >
                {limit === ALL_REPLAYS ? t('spicy.cap.all') : number(limit)}
              </button>
            );
          })}
        </div>
      </SpicyRow>
    </div>
  );
}

export default SpicySettingsPanel;
