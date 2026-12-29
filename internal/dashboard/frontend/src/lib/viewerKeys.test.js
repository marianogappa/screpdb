import test from 'node:test';
import assert from 'node:assert/strict';
import { isLetterKey, isMac, timeStep } from './viewerKeys.js';

test('in Manual the arrows are left to the map, and move time with Command on a Mac or Ctrl elsewhere', () => {
  assert.equal(timeStep({ key: 'ArrowLeft' }, true, true), 0);
  assert.equal(timeStep({ key: 'ArrowLeft', metaKey: true }, true, true), -1);
  assert.equal(timeStep({ key: 'ArrowRight', ctrlKey: true }, true, false), 1);
  assert.equal(timeStep({ key: 'ArrowRight', ctrlKey: true }, true, true), 0);
  assert.equal(timeStep({ key: 'ArrowLeft', altKey: true }, false, false), 0);
});

test('in the other views the arrows move time with or without it', () => {
  assert.equal(timeStep({ key: 'ArrowRight' }, false, true), 1);
  assert.equal(timeStep({ key: 'ArrowRight', metaKey: true }, false, true), 1);
  assert.equal(timeStep({ key: 'ArrowUp' }, false, true), 0);
});

test('a letter key answers to its letter, or to its place when the keyboard types Korean', () => {
  assert.ok(isLetterKey({ key: 'u', code: 'KeyU' }, 'U'));
  assert.ok(isLetterKey({ key: 'ㅕ', code: 'KeyU' }, 'U'));
  assert.ok(!isLetterKey({ key: 'g', code: 'KeyU' }, 'U'));
  assert.ok(!isLetterKey({ key: 'd', code: 'KeyD', metaKey: true }, 'D'));
});

test('a Mac is told from its platform', () => {
  assert.ok(isMac({ platform: 'MacIntel' }));
  assert.ok(!isMac({ platform: 'Win32' }));
});
