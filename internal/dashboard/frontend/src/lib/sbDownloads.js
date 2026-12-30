// Download state of ShieldBattery games, kept for the whole page so a game's
// button and the cooldown survive switching profiles. The server enforces the
// cooldown too; this copy only drives the buttons.

export const SB_DOWNLOAD_COOLDOWN_MS = 30000;
const INGEST_POLL_MS = 2000;
const INGEST_POLL_LIMIT = 30;
// A library still loading may take minutes to reach the game: past the limit it is asked about less often, and in the
// end the button offers the download again.
const INGEST_SLOW_POLL_MS = 10000;
const INGEST_SLOW_POLL_LIMIT = 60;

export const createSBDownloadStore = ({ now = () => Date.now() } = {}) => {
  const games = new Map();
  const listeners = new Set();
  let cooldownUntil = 0;
  let version = 0;

  const emit = () => {
    version += 1;
    listeners.forEach((fn) => fn());
  };

  const setGame = (id, entry) => {
    games.set(id, entry);
    emit();
  };

  const setCooldown = (ms) => {
    cooldownUntil = Math.max(cooldownUntil, now() + Math.max(0, Number(ms) || 0));
  };

  const apply = (id, httpStatus, body) => {
    const b = body || {};
    if (typeof b.cooldown_ms === 'number') setCooldown(b.cooldown_ms);
    if (httpStatus === 429 || b.state === 'cooldown') {
      const prev = games.get(id);
      setGame(id, prev && prev.state === 'failed' ? prev : { state: 'idle' });
      return;
    }
    switch (b.state) {
      case 'done':
        setGame(id, { state: 'done', replayId: b.replay_id });
        return;
      case 'ingesting':
        setGame(id, { state: 'ingesting' });
        return;
      case 'failed':
        setGame(id, { state: 'failed', error: b.error || 'network', permanent: !!b.permanent });
        return;
      case 'idle':
        setGame(id, { state: 'idle' });
        return;
      default:
        setGame(id, { state: 'failed', error: 'network', permanent: false });
    }
  };

  const view = (id, row = {}) => {
    const entry = games.get(id);
    if (entry) return entry;
    if (row.replay_id) return { state: 'done', replayId: row.replay_id };
    if (row.download_error) return { state: 'failed', error: row.download_error, permanent: true };
    return { state: 'idle' };
  };

  const cooldownMs = () => Math.max(0, cooldownUntil - now());

  const pollIngest = async (id, client, wait) => {
    for (let i = 0; i < INGEST_POLL_LIMIT + INGEST_SLOW_POLL_LIMIT && games.get(id)?.state === 'ingesting'; i += 1) {
      await wait(i < INGEST_POLL_LIMIT ? INGEST_POLL_MS : INGEST_SLOW_POLL_MS);
      try {
        const { status, body } = await client.sbGameDownloadStatus(id);
        if (body?.state !== 'idle') apply(id, status, body);
      } catch {
        // A missed poll is retried on the next tick.
      }
    }
    if (games.get(id)?.state === 'ingesting') setGame(id, { state: 'idle' });
  };

  const start = async (id, client, wait = (ms) => new Promise((r) => setTimeout(r, ms))) => {
    if (cooldownMs() > 0) return;
    setCooldown(SB_DOWNLOAD_COOLDOWN_MS);
    setGame(id, { state: 'downloading' });
    try {
      const { status, body } = await client.downloadSBGame(id);
      apply(id, status, body);
    } catch {
      setCooldown(SB_DOWNLOAD_COOLDOWN_MS);
      setGame(id, { state: 'failed', error: 'network', permanent: false });
    }
    if (games.get(id)?.state === 'ingesting') await pollIngest(id, client, wait);
  };

  // Asks again before opening: the replay may have left the library, or the global replay filter may
  // hide it, since the page last looked.
  const open = async (id, replayId, client, onOpen) => {
    try {
      const { status, body } = await client.sbGameDownloadStatus(id);
      if (body?.state === 'done' && body.replay_id) {
        apply(id, status, body);
        onOpen(body.replay_id);
        return;
      }
      apply(id, status, body);
    } catch {
      onOpen(replayId);
    }
  };

  return {
    open,
    subscribe: (fn) => { listeners.add(fn); return () => listeners.delete(fn); },
    version: () => version,
    view,
    cooldownMs,
    start,
    apply,
  };
};

export const sbDownloads = createSBDownloadStore();
