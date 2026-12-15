import test from 'node:test';
import assert from 'node:assert/strict';
import { footerSiteUrl, releaseNotesUrl } from './releaseNotes.js';

test('links to the release on the website', () => {
  assert.equal(releaseNotesUrl('2.6.0'), 'https://marianogappa.github.io/screpdb/?utm_source=app&utm_medium=release_notes#v2.6.0');
  assert.equal(releaseNotesUrl('v2.6.0'), 'https://marianogappa.github.io/screpdb/?utm_source=app&utm_medium=release_notes#v2.6.0');
});

test('falls back to the news section without a version', () => {
  assert.equal(releaseNotesUrl(''), 'https://marianogappa.github.io/screpdb/?utm_source=app&utm_medium=release_notes#news');
});

test('tags the footer link apart from the release notes link', () => {
  assert.equal(footerSiteUrl, 'https://marianogappa.github.io/screpdb/?utm_source=app&utm_medium=footer');
});
