import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { releaseNotesUrl } from '../lib/releaseNotes';

const ICONS = {
  available: <path d="M8 13V3.5M4 7.5l4-4 4 4" />,
  applying: <path d="M8 2.5a5.5 5.5 0 1 1-5.5 5.5" />,
  applied: <path d="M3 8.5l3.2 3.2L13 5" />,
  failed: <path d="M8 3v6M8 12.4v.2" />,
};

const Icon = ({ state }) => (
  <svg className={`update-icon${state === 'applying' ? ' is-spinning' : ''}`} viewBox="0 0 16 16" aria-hidden="true">{ICONS[state]}</svg>
);

function CopyCommand({ command }) {
  const t = useT();
  const [copied, setCopied] = useState(false);
  const timer = useRef(null);
  useEffect(() => () => window.clearTimeout(timer.current), []);
  const copy = () => {
    navigator.clipboard?.writeText(command).then(() => {
      setCopied(true);
      window.clearTimeout(timer.current);
      timer.current = window.setTimeout(() => setCopied(false), 2000);
    }).catch(() => {});
  };
  return (
    <>
      <p>{t('update.runInTerminal')}</p>
      <code>{command}</code>
      <button type="button" className="update-action" onClick={copy}>{copied ? t('update.copied') : t('update.copy')}</button>
    </>
  );
}

function Action({ update }) {
  const t = useT();
  const download = (text, href) => (
    <>
      {text ? <p>{text}</p> : null}
      <a className="update-action" href={href} target="_blank" rel="noopener noreferrer">{t('update.download')}</a>
    </>
  );
  if (update.state === 'applying') return null;
  if (update.state === 'applied') {
    return (
      <>
        <p>{t('update.installedTip')}</p>
        <button type="button" className="update-action" onClick={() => window.location.reload()}>{t('update.refresh')}</button>
      </>
    );
  }
  if (update.state === 'failed') return download(t('update.failedDownloadTip'), update.downloadUrl);
  if (update.canApply) return <button type="button" className="update-action" onClick={update.onApply}>{t('update.now')}</button>;
  if (update.command) return <CopyCommand command={update.command} />;
  return download(update.manualReason, update.releaseUrl);
}

// UpdateNotice is the update in a small pill, with what to do about it in a panel that opens on hover, focus or
// click. The footer shows the same one, plainer, once it is dismissed from the top bar.
export default function UpdateNotice({ update, quiet, onDismiss }) {
  const t = useT();
  const [pinned, setPinned] = useState(false);
  const ref = useRef(null);
  useEffect(() => {
    if (!pinned) return undefined;
    const close = (e) => { if (e.type === 'keydown' ? e.key === 'Escape' : !ref.current?.contains(e.target)) setPinned(false); };
    document.addEventListener('pointerdown', close);
    document.addEventListener('keydown', close);
    return () => {
      document.removeEventListener('pointerdown', close);
      document.removeEventListener('keydown', close);
    };
  }, [pinned]);
  const { state, from, to } = update;
  const title = state === 'applying' ? t('update.updating') : state === 'failed' ? t('update.failed') : state === 'applied' ? t('update.updatedTo', { version: to }) : t('update.fromTo', { from, to });
  const label = quiet ? t('update.versionAvailable', { version: to }) : to;
  return (
    <span ref={ref} className={`update-notice is-${state}${quiet ? ' is-quiet' : ''}${pinned ? ' is-open' : ''}`}>
      <button type="button" className="update-pill" aria-expanded={pinned} aria-label={title} onClick={() => setPinned(!pinned)}>
        <Icon state={state} />
        {label}
      </button>
      <span className="update-panel">
        <span className="update-panel-card">
          <b>{title}</b>
          <Action update={update} />
          <span className="update-links">
            <a href={releaseNotesUrl(to)} target="_blank" rel="noopener noreferrer">{t('update.changelog')}</a>
            {onDismiss && (state === 'available' || state === 'failed') ? <button type="button" onClick={onDismiss}>{t('common.dismiss')}</button> : null}
          </span>
        </span>
      </span>
    </span>
  );
}
