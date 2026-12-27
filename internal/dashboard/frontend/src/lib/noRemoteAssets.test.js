import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../..', import.meta.url));

const REMOTE_ASSET = [
  /<(script|link|img|iframe|source|video|audio)\b[^>]*\b(src|href)\s*=\s*["'{`]*\s*(https?:)?\/\//i,
  /\burl\(\s*["']?(https?:)?\/\//i,
  /@import\s+(url\()?["']?(https?:)?\/\//i,
  /\b(import|importScripts|fetch|Worker|WebSocket|EventSource)\s*\(\s*["'`](https?|wss?):\/\//,
  /\bfrom\s+["']https?:\/\//,
];

test('the dashboard loads nothing from the internet, so it works offline and runs only code we ship', () => {
  const sources = readdirSync(`${root}src`, { recursive: true })
    .filter((f) => /\.(jsx?|css)$/.test(f) && !f.includes('.test.'))
    .map((f) => `src/${f}`);
  const offenders = ['index.html', ...sources].filter((f) => {
    const text = readFileSync(`${root}${f}`, 'utf8');
    return REMOTE_ASSET.some((pattern) => pattern.test(text));
  });
  assert.deepEqual(offenders, []);
});

test('the remote asset patterns catch a CDN script', () => {
  assert.ok(REMOTE_ASSET.some((p) => p.test('<script src="https://d3js.org/d3.v7.min.js"></script>')));
});
