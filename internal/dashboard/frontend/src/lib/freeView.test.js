import test from 'node:test';
import assert from 'node:assert/strict';
import { baseView, clampView, focusView, freeDetailsWindow, freeWindow, isSeek, panDirection, panView, roomForTitle, stretchFrom, stretchTo, stretchesAround, wheelIntent, zoomView } from './freeView.js';

const W = 4096;
const H = 4096;

test('clampView keeps the view on the map, its shape, and no closer than a few screens', () => {
  assert.deepEqual(clampView({ x: -50, y: 4000, w: 800, h: 600 }, W, H), { x: 0, y: 3496, w: 800, h: 600 });
  assert.deepEqual(clampView({ x: 0, y: 0, w: 100, h: 75 }, W, H), { x: 0, y: 0, w: 640, h: 480 });
  assert.deepEqual(clampView({ x: 0, y: 0, w: 8000, h: 6000 }, W, H), { x: 0, y: 0, w: 4096, h: 3072 });
});

test('zoomView keeps the point under the cursor where it was', () => {
  const view = { x: 1000, y: 1000, w: 2000, h: 1500 };
  const z = zoomView(view, 0.5, 1500, 1600, W, H);
  assert.deepEqual(z, { x: 1250, y: 1300, w: 1000, h: 750 });
  assert.equal((1500 - view.x) / view.w, (1500 - z.x) / z.w);
});

test('panView moves the view and stops at the edge', () => {
  assert.deepEqual(panView({ x: 100, y: 100, w: 800, h: 600 }, -300, 50, W, H), { x: 0, y: 150, w: 800, h: 600 });
});

test('wheelIntent zooms on a pinch or a mouse wheel and pans on a trackpad scroll', () => {
  assert.ok(wheelIntent({ ctrlKey: true, deltaMode: 0, deltaX: 0, deltaY: -10 }).zoom < 1);
  assert.ok(wheelIntent({ ctrlKey: false, deltaMode: 0, deltaX: 0, deltaY: 100 }).zoom > 1);
  assert.ok(wheelIntent({ ctrlKey: false, deltaMode: 1, deltaX: 0, deltaY: 3 }).zoom > 1);
  assert.deepEqual(wheelIntent({ ctrlKey: false, deltaMode: 0, deltaX: 2.5, deltaY: 7.25 }), { pan: true });
});

test('freeWindow plays the next stretch, never past the end of the game', () => {
  assert.deepEqual(freeWindow(100, 1200), { from: 100, to: 130 });
  assert.deepEqual(freeWindow(1190, 1200), { from: 1190, to: 1200 });
  assert.deepEqual(freeWindow(1200, 1200), { from: 1200, to: 1201 });
});

test('focusView centres on the point, and closes in on it near an edge', () => {
  assert.deepEqual(focusView({ x: 2000, y: 2000 }, W, H), { x: 1360, y: 1520, w: 1280, h: 960 });
  const corner = focusView({ x: 100, y: 100 }, W, H);
  assert.equal(corner.x, 0);
  assert.equal(corner.y, 0);
  assert.equal(corner.w, 900);
});

test('freeDetailsWindow reads the stretch playing and the next one', () => {
  assert.deepEqual(freeDetailsWindow(100, 100, 1200), { from: 100, to: 160 });
  assert.deepEqual(freeDetailsWindow(100, 145, 1200), { from: 130, to: 190 });
  assert.deepEqual(freeDetailsWindow(100, null, 1200), { from: 100, to: 160 });
  assert.deepEqual(freeDetailsWindow(1150, 1185, 1200), { from: 1180, to: 1200 });
});

test('baseView shows a base from far out, slid inside the map', () => {
  assert.deepEqual(baseView({ x: 124, y: 3836 }, 4096, 4096), { x: 0, y: 2896, w: 1600, h: 1200 });
  assert.deepEqual(baseView({ x: 2048, y: 2048 }, 4096, 4096), { x: 1248, y: 1448, w: 1600, h: 1200 });
});

test('isSeek tells going elsewhere from playing on', () => {
  assert.equal(isSeek(100, 100.9), false);
  assert.equal(isSeek(101, 100.5), false);
  assert.equal(isSeek(90, 100), true, 'a short way back is a seek too');
  assert.equal(isSeek(103, 100), true);
  assert.equal(isSeek(100, NaN), true);
});

test('roomForTitle keeps the whole region in view, down to the bottom edge of the map', () => {
  const bottom = roomForTitle({ x: 0, y: 2896, w: 1600, h: 1200 }, 4096, 4096);
  assert.equal(bottom.y + bottom.h, 4096);
  const middle = roomForTitle({ x: 1000, y: 1000, w: 1600, h: 1200 }, 4096, 4096);
  assert.ok(middle.y < 1000 - 120 && middle.y + middle.h >= 2200);
  assert.equal(roomForTitle({ x: 0, y: 0, w: 1600, h: 1200 }, 4096, 4096).y, 0);
});

test('a streamed game always loads the same stretches', () => {
  assert.equal(stretchFrom(750, 700), 700);
  assert.equal(stretchTo(700, 700), 1400);
  assert.equal(stretchTo(900, 700), 1400);
  assert.equal(stretchTo(1390, 700), 2100);
  assert.deepEqual(stretchesAround(2, 5, 40), [3, 4, 2, 1, 0]);
  assert.deepEqual(stretchesAround(0, 100, 3), [1, 2, 3]);
});

test('the details follow a jump back before where the view opened', () => {
  assert.deepEqual(freeDetailsWindow(300, 100, 700), { from: 90, to: 150 });
  assert.deepEqual(freeDetailsWindow(20, 5, 700), { from: 0, to: 60 });
});

test('the arrows move the map, two together move it diagonally, and opposite keys cancel out', () => {
  assert.deepEqual(panDirection(new Set(['ArrowUp'])), { dx: 0, dy: -1 });
  assert.deepEqual(panDirection(new Set(['ArrowDown', 'ArrowRight'])), { dx: 1, dy: 1 });
  assert.deepEqual(panDirection(new Set(['ArrowLeft', 'ArrowRight'])), { dx: 0, dy: 0 });
});
