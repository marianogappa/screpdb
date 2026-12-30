import test from 'node:test';
import assert from 'node:assert/strict';
import { keysTaken } from './pageKeys.js';

const page = (overlay) => ({ querySelector: (s) => (s === '.modal-overlay' ? overlay : null) });

test('the page leaves its keys to a field being typed in and to a window open over it', () => {
  assert.equal(keysTaken({ tagName: 'DIV' }, page(null)), false);
  assert.equal(keysTaken(null, page(null)), false);
  assert.equal(keysTaken({ tagName: 'TEXTAREA' }, page(null)), true);
  assert.equal(keysTaken({ tagName: 'DIV', isContentEditable: true }, page(null)), true);
  assert.equal(keysTaken({ tagName: 'BODY' }, page({})), true);
});
