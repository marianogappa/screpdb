import test from 'node:test';
import assert from 'node:assert/strict';
import { createScrollGuard } from './scrollGuard.js';

const docked = { dx: 0, dy: 10, docked: true, pageUp: true, pageDown: false };
const above = { dx: 0, dy: 10, docked: false, pageUp: false, pageDown: true };

test('a scroll that brings the map into place never reaches the map, nor does the glide after it', () => {
  const guard = createScrollGuard();
  for (const manual of [false, true]) {
    const at = manual ? 10000 : 0;
    assert.equal(guard({ ...above, manual, at }), 'page');
    assert.equal(guard({ ...docked, manual, at: at + 100 }), 'page');
    assert.equal(guard({ ...docked, manual, at: at + 200 }), 'page');
  }
});

test('a second flick right after the map settled is still for the page', () => {
  const guard = createScrollGuard();
  guard({ ...above, at: 0 });
  assert.equal(guard({ ...docked, at: 500 }), 'page');
  assert.equal(guard({ ...docked, at: 2000 }), 'held');
});

test('leaving a watched view takes a second scroll, once the hint could be read', () => {
  const guard = createScrollGuard();
  assert.equal(guard({ ...docked, at: 5000 }), 'held');
  assert.equal(guard({ ...docked, at: 5150 }), 'held');
  assert.equal(guard({ ...docked, at: 5400 }), 'held');
  assert.equal(guard({ ...docked, at: 6000 }), 'map');
  assert.equal(guard({ ...docked, at: 6100 }), 'map');
  assert.equal(guard({ ...docked, at: 9000 }), 'held');
  assert.equal(guard({ ...docked, at: 13000 }), 'held');
});

test('scrolling up from a watched view goes back up the page, and sideways asks for the map', () => {
  const guard = createScrollGuard();
  assert.equal(guard({ ...docked, dy: -10, at: 0 }), 'page');
  assert.equal(guard({ ...docked, dx: 20, dy: -1, at: 5000 }), 'held');
});

test('the reader\'s own camera, a zoom in Auto-cam and a pinch act at once', () => {
  const guard = createScrollGuard();
  assert.equal(guard({ ...docked, dy: -10, manual: true, at: 0 }), 'map');
  assert.equal(guard({ ...docked, zooms: true, at: 5000 }), 'map');
  assert.equal(guard({ ...docked, pinch: true, at: 9000 }), 'map');
});
