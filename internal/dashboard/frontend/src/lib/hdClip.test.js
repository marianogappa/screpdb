import test from 'node:test';
import assert from 'node:assert/strict';
import { MODE, drawMode, parseClip } from './hdClip.js';
import { decodeDXT, parseAnim } from './hdArt.js';

function clipBytes() {
  const b = new ArrayBuffer(4 + 8 + 16 + 48 + 2 + 12);
  const v = new DataView(b);
  'CLP1'.split('').forEach((c, i) => v.setUint8(i, c.charCodeAt(0)));
  v.setUint32(4, 500, true);
  v.setUint16(8, 1, true);
  v.setInt32(12, 10, true);
  v.setUint32(28, 0xf40404, true);
  let o = 76;
  v.setUint16(o, 1, true);
  o += 2;
  v.setUint16(o, 239, true);
  v.setUint16(o + 2, 13, true);
  v.setInt16(o + 4, -5, true);
  v.setInt16(o + 6, 700, true);
  v.setUint8(o + 8, 1);
  v.setUint8(o + 9, 10);
  v.setUint8(o + 11, 0);
  return b;
}

test('parseClip reads frames, draws and slot colours', () => {
  const clip = parseClip(clipBytes());
  assert.equal(clip.from, 500);
  assert.deepEqual(clip.images, [239]);
  assert.deepEqual(clip.colors[0], [0xf4 / 255, 4 / 255, 4 / 255]);
  assert.deepEqual(clip.frames[0][0], { image: 239, frame: 13, x: -5, y: 700, flipped: true, modifier: 10, modData: 0, owner: 0 });
});

test('drawMode leaves out the interface and shades shadows', () => {
  assert.equal(drawMode(10), MODE.SHADOW);
  assert.equal(drawMode(13), MODE.SKIP);
  assert.equal(drawMode(0), MODE.NORMAL);
  assert.equal(drawMode(16), MODE.HALLUCINATION);
});

test('parseAnim reads the header, frames and layers', () => {
  const b = new ArrayBuffer(18 + 12 + 4 + 16 + 4);
  const v = new DataView(b);
  'HDA1'.split('').forEach((c, i) => v.setUint8(i, c.charCodeAt(0)));
  [96, 80, 4, 4, 1].forEach((x, i) => v.setUint16(4 + i * 2, x, true));
  v.setUint8(14, 5);
  v.setInt16(18 + 8, -3, true);
  v.setUint32(30, 16, true);
  v.setUint32(50, 0, true);
  const a = parseAnim(b);
  assert.equal(a.grpW, 96);
  assert.equal(a.frames[0].xOff, -3);
  assert.equal(a.diffuse.length, 16);
  assert.equal(a.team, null);
});

test('decodeDXT turns a DXT1 block of colour 0 into opaque pixels', () => {
  const block = new Uint8Array([0x00, 0xf8, 0x00, 0x00, 0, 0, 0, 0]);
  const px = decodeDXT(block, 4, 4, 1);
  assert.deepEqual([...px.slice(0, 4)], [255, 0, 0, 255]);
});

test('decodeDXT reads DXT5 alpha indices', () => {
  const block = new Uint8Array([200, 100, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 0, 0, 0, 0, 0, 0]);
  const px = decodeDXT(block, 4, 4, 5);
  assert.equal(px[3], 200);
});
