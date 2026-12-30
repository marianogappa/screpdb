import test from 'node:test';
import assert from 'node:assert/strict';

import { createSBDownloadStore, SB_DOWNLOAD_COOLDOWN_MS } from './sbDownloads.js';

const clockAt = (ms) => {
  const clock = { now: ms };
  return { clock, now: () => clock.now };
};

const noWait = () => Promise.resolve();

test('a download goes straight to Open and starts the cooldown for every game', async () => {
  const { clock, now } = clockAt(1000);
  const store = createSBDownloadStore({ now });
  const client = { downloadSBGame: async () => ({ status: 200, body: { state: 'done', replay_id: 42, cooldown_ms: SB_DOWNLOAD_COOLDOWN_MS } }) };
  await store.start('a', client, noWait);
  assert.deepEqual(store.view('a'), { state: 'done', replayId: 42 });
  assert.equal(store.cooldownMs(), SB_DOWNLOAD_COOLDOWN_MS);
  let asked = false;
  await store.start('b', { downloadSBGame: async () => { asked = true; return { status: 200, body: {} }; } }, noWait);
  assert.equal(asked, false);
  clock.now += SB_DOWNLOAD_COOLDOWN_MS;
  assert.equal(store.cooldownMs(), 0);
});

test('a slow ingest polls until the replay is in the library', async () => {
  const store = createSBDownloadStore({ now: () => 0 });
  const answers = [{ state: 'ingesting' }, { state: 'done', replay_id: 7 }];
  const client = {
    downloadSBGame: async () => ({ status: 200, body: { state: 'ingesting', cooldown_ms: 10000 } }),
    sbGameDownloadStatus: async () => ({ status: 200, body: answers.shift() }),
  };
  await store.start('a', client, noWait);
  assert.deepEqual(store.view('a'), { state: 'done', replayId: 7 });
});

test('failures: permanent ones stick, retryable ones offer a retry, the server cooldown is honoured', async () => {
  const store = createSBDownloadStore({ now: () => 0 });
  store.apply('gone', 410, { state: 'failed', error: 'gone', permanent: true, cooldown_ms: 10000 });
  assert.deepEqual(store.view('gone'), { state: 'failed', error: 'gone', permanent: true });
  store.apply('busy', 502, { state: 'failed', error: 'rate_limited', permanent: false });
  assert.equal(store.view('busy').permanent, false);
  store.apply('calm', 429, { state: 'cooldown', cooldown_ms: 7000 });
  assert.deepEqual(store.view('calm'), { state: 'idle' });
  assert.equal(store.cooldownMs(), 10000);
  store.apply('odd', 500, null);
  assert.deepEqual(store.view('odd'), { state: 'failed', error: 'network', permanent: false });
});

test('a thrown request is a retryable network failure', async () => {
  const store = createSBDownloadStore({ now: () => 0 });
  await store.start('a', { downloadSBGame: async () => { throw new Error('offline'); } }, noWait);
  assert.deepEqual(store.view('a'), { state: 'failed', error: 'network', permanent: false });
});

test('rows from the server seed the view until the page learns more', () => {
  const store = createSBDownloadStore({ now: () => 0 });
  assert.deepEqual(store.view('a', { replay_id: 3 }), { state: 'done', replayId: 3 });
  assert.deepEqual(store.view('b', { download_error: 'no_replay' }), { state: 'failed', error: 'no_replay', permanent: true });
  assert.deepEqual(store.view('c', {}), { state: 'idle' });
});

test('Open asks the server first and never opens a replay the library cannot show', async () => {
  const store = createSBDownloadStore({ now: () => 0 });
  const opened = [];
  const filtered = { sbGameDownloadStatus: async () => ({ status: 200, body: { state: 'failed', error: 'filtered', permanent: true } }) };
  await store.open('a', 5, filtered, (id) => opened.push(id));
  assert.deepEqual(opened, []);
  assert.deepEqual(store.view('a', { replay_id: 5 }), { state: 'failed', error: 'filtered', permanent: true });

  const fine = { sbGameDownloadStatus: async () => ({ status: 200, body: { state: 'done', replay_id: 9 } }) };
  await store.open('b', 9, fine, (id) => opened.push(id));
  await store.open('c', 4, { sbGameDownloadStatus: async () => { throw new Error('offline'); } }, (id) => opened.push(id));
  assert.deepEqual(opened, [9, 4]);

  await store.open('d', 6, { sbGameDownloadStatus: async () => ({ status: 200, body: { state: 'idle' } }) }, (id) => opened.push(id));
  assert.deepEqual(store.view('d', { replay_id: 6 }), { state: 'idle' });
});

test('a download the library never takes in gives its button back', async () => {
  const store = createSBDownloadStore({ now: () => 0 });
  let waited = 0;
  let polls = 0;
  const client = { downloadSBGame: async () => ({ status: 200, body: { state: 'ingesting' } }), sbGameDownloadStatus: async () => { polls += 1; return { status: 200, body: { state: 'idle' } }; } };
  await store.start('a', client, async (ms) => { waited += ms; });
  assert.deepEqual(store.view('a'), { state: 'idle' });
  assert.ok(waited > 5 * 60000 && polls < 100, `${waited} ms in ${polls} polls`);
});
