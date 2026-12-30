import test from 'node:test';
import assert from 'node:assert/strict';
import { eventActions } from './eventCamera.js';
import { clipFraming } from './hdClip.js';

const tile = (x, y, owner) => [x / 32, y / 32, 1, 1, owner];
const battle = () => ({
  from: 0,
  frames: Array.from({ length: 96 }, () => []),
  actions: Array.from({ length: 96 }, () => ({ x: 500, y: 500, w: 100, h: 100 })),
  heat: Array.from({ length: 96 }, (_, frame) => ({ frame, x: 1000, y: 600, shots: 8 })),
  deaths: [],
  tracks: [{ frame: 0, dots: Uint8Array.from([...tile(608, 608, 0), ...tile(1408, 608, 1)]) }],
});
const focus = { x: 800, y: 400, w: 400, h: 400 };

test('an attack is framed around both armies, not only the attacker', () => {
  const [box] = eventActions(battle(), clipFraming({ type: 'attack' }), focus);
  assert.ok(box.x <= 640 && box.x + box.w >= 1408, JSON.stringify(box));
});

test('a battle wider than the camera should go is framed from its middle', () => {
  const clip = battle();
  clip.heat.push(...clip.heat.map((h) => ({ ...h, x: 1000 + 300 })), ...clip.heat.map((h) => ({ ...h, x: 1000 + 600 })), ...clip.heat.map((h) => ({ ...h, x: 1000 + 900 })));
  clip.tracks[0].dots = Uint8Array.from([...tile(480, 608, 0), ...tile(2368, 608, 1)]);
  const [box] = eventActions(clip, { battle: true }, focus);
  assert.equal(box.w, 1500);
});

test('other events, and attacks with no fighting near them, keep following their units', () => {
  const clip = battle();
  assert.equal(eventActions(clip, clipFraming({ type: 'eraser' }), focus), clip.actions);
  assert.equal(eventActions(clip, { battle: true }, { x: 5000, y: 5000, w: 100, h: 100 }), clip.actions);
});
