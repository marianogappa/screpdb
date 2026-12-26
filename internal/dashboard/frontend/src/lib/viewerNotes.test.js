import test from 'node:test';
import assert from 'node:assert/strict';
import { bySecond, newNoteId, sceneOf } from './viewerNotes.js';

test('sceneOf is the moment, the camera and the units selected', () => {
  const v = new DataView(new ArrayBuffer(16));
  v.setUint16(0, 5, true);
  v.setUint16(2, 43, true);
  v.setUint8(4, 1);
  const stage = {
    clip: { from: 1000, tracks: [{ frame: 0, stats: v }], unitTypes: new Map([[43, { name: 'Mutalisk' }]]) },
    frame: 0,
    camera: { x: 1.4, y: 2.6, w: 640, h: 480 },
    autoPicks: [5],
  };
  const want = { second: 42, camera: { x: 1, y: 3, w: 640, h: 480 }, units: [{ unit: 5, type: 'Mutalisk', slot: 1 }] };
  assert.deepEqual(sceneOf(stage, [5, 99]), want);
  assert.deepEqual(sceneOf(stage, []), want);
  assert.equal(sceneOf({}, []), null);
});

test('notes list in game order and have their own ids', () => {
  assert.deepEqual(bySecond([{ second: 9 }, { second: 2 }]).map((n) => n.second), [2, 9]);
  assert.notEqual(newNoteId(), newNoteId());
});
