import test from 'node:test';
import assert from 'node:assert/strict';
import { TITLE_MAX, clampTrim, clipPlace, clipSeconds, fileName, layersAt, moveItem, musicFor, shapedView, shortTitle, timeline, titleAlpha, videoSize, bitrate } from './reel.js';

test('videoSize never exceeds the source and stays even', () => {
  assert.deepEqual(videoSize('high', 'landscape', 2000), { width: 1920, height: 1080 });
  assert.deepEqual(videoSize('small', 'landscape', 2000), { width: 1280, height: 720 });
  const capped = videoSize('high', 'landscape', 640);
  assert.equal(capped.width, 1280);
  assert.equal(capped.width % 2, 0);
  assert.equal(capped.height % 2, 0);
  assert.deepEqual(videoSize('high', 'portrait', 540), { width: 1080, height: 1920 });
  assert.deepEqual(videoSize('high', 'portrait', 360), { width: 720, height: 1280 });
  assert.ok(bitrate('high', capped) > bitrate('small', capped));
});

test('cut places clips end to end', () => {
  const line = timeline([5, 3], 'cut');
  assert.deepEqual(line.starts, [0, 5]);
  assert.equal(line.total, 8);
  assert.deepEqual(layersAt(line, 4.9).map((l) => l.index), [0]);
  assert.deepEqual(layersAt(line, 5).map((l) => l.index), [1]);
  assert.deepEqual(layersAt(line, 9), []);
});

test('crossfade overlaps and fades the next clip in', () => {
  const line = timeline([5, 5], 'crossfade');
  assert.equal(line.total, 9.2);
  const mid = layersAt(line, 4.6);
  assert.equal(mid.length, 2);
  assert.equal(mid[1].alpha.toFixed(2), '0.50');
  assert.equal(mid[0].gain.toFixed(2), '0.50');
});

test('dip shows one clip at a time through black', () => {
  const line = timeline([5, 5], 'dip');
  const early = layersAt(line, 4.2);
  assert.deepEqual(early.map((l) => l.index), [0]);
  assert.ok(early[0].black > 0.3);
  const late = layersAt(line, 4.8);
  assert.deepEqual(late.map((l) => l.index), [1]);
  assert.ok(late[0].black > 0.3);
});

test('whip slides both clips', () => {
  const line = timeline([5, 5], 'whip');
  const both = layersAt(line, 5 - 0.45 / 2);
  assert.equal(both.length, 2);
  assert.ok(both[0].dx < 0 && both[1].dx > 0);
});

test('an overlap never takes more than half a short clip', () => {
  const line = timeline([1, 5], 'dip');
  assert.equal(line.overlaps[0], 0.5);
});

test('trims keep a playable clip', () => {
  assert.deepEqual(clampTrim(10, 3, 9), [3, 6]);
  assert.deepEqual(clampTrim(10, -2, 1), [0, 1]);
  assert.equal(clipSeconds(10, 9, 9), 1);
});

test('clipPlace finds the frame of a trimmed second', () => {
  assert.deepEqual(clipPlace(0, 0, 100, 42), { frame: 0, along: 0 });
  const p = clipPlace(1, 0.5, 100, 42);
  assert.equal(p.frame, 35);
  assert.ok(p.along > 0 && p.along < 1);
  assert.equal(clipPlace(99, 0, 100, 42).frame, 99);
});

test('framing helpers', () => {
  const v = shapedView({ x: 100, y: 100, w: 300, h: 300 }, 16 / 9, 4096, 4096, 1);
  assert.equal((v.w / v.h).toFixed(3), (16 / 9).toFixed(3));
  assert.equal(shortTitle('short'), 'short');
  const long = shortTitle('Zerg player attacks the natural of the Terran player with many units and wins');
  assert.ok(long.length <= TITLE_MAX && long.endsWith('…') && !long.includes(' …'));
  assert.equal(titleAlpha(0, 5), 0);
  assert.equal(titleAlpha(2, 5), 1);
});

test('reel helpers', () => {
  assert.deepEqual(moveItem(['a', 'b', 'c'], 0, 2), ['b', 'c', 'a']);
  assert.deepEqual(moveItem(['a'], 0, 3), ['a']);
  assert.equal(musicFor('Zerg'), 'zerg1');
  assert.equal(musicFor(''), 'terran1');
  assert.equal(fileName('Big Eraser: 12 kills!'), 'Big_Eraser_12_kills.mp4');
  assert.equal(fileName(''), 'highlight.mp4');
});

test('highlight keys match the server and the reel picks its race', async () => {
  const { eventHighlightKey, highlightKey, reelTrack } = await import('./reel.js');
  assert.equal(eventHighlightKey(5, { type: 'attack', second: 30, actor: { player_id: 81 } }), highlightKey(5, 'attack', 30, 81));
  assert.equal(eventHighlightKey(5, { type: 'attack', second: 30 }), '5:attack:30:0');
  assert.equal(reelTrack([{ race: 'Zerg' }, { race: 'Zerg' }, { race: 'Protoss' }]), 'zerg1');
  assert.equal(reelTrack([]), 'terran1');
});
