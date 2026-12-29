import test from 'node:test';
import assert from 'node:assert/strict';
import { createDepletions, launchesIn, noticeText } from './viewerNotices.js';

const BUILD = 2;
const RESOURCES = 1;
const HATCHERY = 131;
const EXTRACTOR = 149;
const FIELD = 176;

// clipOf is a clip whose samples, 8 frames apart, are rows of [unit, type, owner, x, y, amount or 'build'].
const clipOf = (from, samples, count = samples.length * 8) => {
  const tracks = samples.map((rows, i) => {
    const stats = new DataView(new ArrayBuffer(rows.length * 16));
    const busy = rows.filter((r) => r[5] != null);
    const work = new DataView(new ArrayBuffer(busy.length * 16));
    rows.forEach(([unit, type, owner], k) => {
      stats.setUint16(k * 16, unit, true);
      stats.setUint16(k * 16 + 2, type, true);
      stats.setUint8(k * 16 + 4, owner);
    });
    busy.forEach(([unit, , , , , amount], k) => {
      work.setUint16(k * 16, unit, true);
      work.setUint8(k * 16 + 2, amount === 'build' ? BUILD : RESOURCES);
      work.setUint16(k * 16 + 6, amount === 'build' ? 500 : amount, true);
    });
    return { frame: i * 8, stats, work };
  });
  const frames = Array.from({ length: count }, (_, f) => samples[Math.min(samples.length - 1, Math.floor(f / 8))].map(([unit, , , x, y]) => ({ unit, x, y })));
  return { from, tracks, frames, sounds: [] };
};
const said = (list) => list.map((n) => [n.kind, n.owner, n.at, n.left]);

test('a geyser running dry counts the ones its player still mines', () => {
  const rows = (dry, mined) => [[1, EXTRACTOR, 0, 0, 0, dry], [2, EXTRACTOR, 0, 900, 0, mined], [3, EXTRACTOR, 0, 1800, 0, 4000], [4, EXTRACTOR, 1, 2700, 0, mined]];
  const d = createDepletions();
  const clip = clipOf(100, [rows(16, 800), rows(8, 792), rows(0, 784), rows(0, 776)]);
  assert.deepEqual(said(d.in(clip)), [['gas', 0, 116, 1]]);
  assert.equal(d.in(clip), d.in(clip));
});

test('a gas building that dies is not a dry geyser', () => {
  assert.deepEqual(createDepletions().in(clipOf(0, [[[1, EXTRACTOR, 0, 0, 0, 500]], [[2, HATCHERY, 0, 0, 0]]])), []);
});

test('a base is mined out with its last mineral field, however many town halls it has', () => {
  const rows = (a, b, other) => [
    [1, HATCHERY, 0, 1000, 1000], [2, HATCHERY, 0, 1000, 1200], [3, HATCHERY, 0, 3000, 1000],
    ...(a ? [[4, FIELD, 11, 800, 1000, a]] : []), ...(b ? [[5, FIELD, 11, 800, 1200, b]] : []), [6, FIELD, 11, 3200, 1000, other],
  ];
  const clip = clipOf(0, [rows(8, 16, 400), rows(0, 8, 392), rows(0, 0, 384)]);
  assert.deepEqual(said(createDepletions().in(clip)), [['minerals', 0, 16, 1]]);
});

test('minerals beside a town hall still going up are not its base', () => {
  const rows = (a) => [[1, HATCHERY, 0, 1000, 1000, 'build'], ...(a ? [[4, FIELD, 11, 800, 1000, a]] : [])];
  assert.deepEqual(createDepletions().in(clipOf(0, [rows(8), rows(0)])), []);
});

test('the next stretch goes on from the last, and a jump starts over', () => {
  const rows = (dry, mined) => [[1, EXTRACTOR, 0, 0, 0, dry], [2, EXTRACTOR, 0, 900, 0, mined]];
  const first = clipOf(0, [rows(16, 800), rows(8, 792)]);
  const next = clipOf(15, [rows(0, 792), rows(0, 792)]);
  const d = createDepletions();
  assert.deepEqual(d.in(first), []);
  assert.deepEqual(said(d.in(next)), [['gas', 0, 15, 1]]);
  assert.deepEqual(d.in(clipOf(9000, [rows(0, 792)])), []);
});

test('notices say what happened to whom', () => {
  const t = (key, params) => `${key} ${params?.name ?? ''} ${params?.count ?? ''}`.trim();
  assert.deepEqual(launchesIn({ from: 50, sounds: [{ frame: 2, id: 9 }, { frame: 3, id: 128, launch: true }] }), [{ kind: 'nuke', key: 'nuke:53', at: 53 }]);
  assert.equal(noticeText(t, { kind: 'nuke' }), 'viewer.nukeDetected');
  assert.equal(noticeText(t, { kind: 'gas', left: 2 }, 'Soma'), 'viewer.gasOut Soma 2');
  assert.equal(noticeText(t, { kind: 'minerals', left: 0 }, 'Soma'), 'viewer.mineralsOutLast Soma 0');
});
