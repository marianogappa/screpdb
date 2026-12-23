import { test } from 'node:test';
import assert from 'node:assert/strict';
import { FRAME_MS } from './hdClip.js';
import { DIP_IN, shortJump, shortPlace, shortPlan, shortReviewQueue, shortSecond } from './clipShorten.js';

const at = (s) => Math.round((s * 1000) / FRAME_MS);
const clipOf = (seconds, deaths) => ({ from: at(1000), frames: new Array(at(seconds)).fill([]), slots: new Map([[7, 2], [8, 1]]), deaths });
const kill = (s, value = 100, type = 64) => ({ frame: at(s), owner: 1, killer: 2, value, type });
const drop = { type: 'reaver_drop', second: 1010, actor: { player_id: 7 } };

test('a drop keeps its arrival, the unload and the killing, and cuts the trip and the mopping up', () => {
  const plan = shortPlan(drop, clipOf(60, [kill(12), kill(13), kill(30), kill(31), kill(50, 50)]));
  assert.equal(plan.segments.length, 3);
  assert.deepEqual(plan.segments[0], [0, at(2.5)]);
  assert.equal(plan.segments[1][0], at(10) - at(2.5));
  assert.ok(plan.segments[1][1] >= at(13.6) && plan.segments[1][1] < at(28));
  assert.equal(plan.segments[2][1], at(31) + at(1.5) + 1);
  assert.ok(plan.seconds < 20);
});

test('a destroyed town hall is always shown, however late', () => {
  const plan = shortPlan(drop, clipOf(60, [kill(12, 400), kill(13, 400), kill(45, 100, 154)]));
  assert.equal(plan.segments[plan.segments.length - 1][1], at(45) + at(1.5) + 1);
});

test('kinds whose whole length is the show, and plays that killed nothing, play in full', () => {
  assert.equal(shortPlan({ ...drop, type: 'elevator' }, clipOf(60, [kill(12)])), null);
  assert.equal(shortPlan(drop, clipOf(60, [{ ...kill(12), killer: 1, owner: 2 }])), null);
  assert.equal(shortPlan(drop, clipOf(6, [kill(4)])), null);
});

test('a short clip maps its seconds onto the clip and dips to black at each join', () => {
  const plan = { segments: [[0, 100], [300, 400]], seconds: (200 * FRAME_MS) / 1000 };
  const join = (100 * FRAME_MS) / 1000;
  assert.equal(shortPlace(plan, 0).frame, 0);
  assert.equal(shortPlace(plan, join).frame, 300);
  assert.equal(shortPlace(plan, join).black, 1);
  assert.ok(shortPlace(plan, join + DIP_IN).black < 1e-9);
  assert.equal(shortSecond(plan, 150), null);
  assert.equal(shortSecond(plan, 300), join);
  assert.equal(shortJump(plan, 150), 300);
  assert.equal(shortJump(plan, 50), 50);
  assert.equal(shortJump(plan, 400), -1);
});

test('a drop opens on its Shuttle crossing into the base, not on the flight there', () => {
  const stats = new DataView(new ArrayBuffer(16));
  stats.setUint16(0, 5, true);
  stats.setUint16(2, 69, true);
  stats.setUint8(4, 2);
  const clip = clipOf(40, [kill(25), kill(26)]);
  clip.frames = clip.frames.map((_, f) => [{ unit: 5, x: f < at(20) ? 100 : 600, y: 600 }]);
  clip.tracks = [{ frame: 0, stats }];
  const base = { polygon: [{ x: 500, y: 500 }, { x: 900, y: 500 }, { x: 900, y: 900 }, { x: 500, y: 900 }] };
  const plan = shortPlan({ ...drop, second: 1024, base }, clip);
  assert.equal(plan.segments[0][0], at(20) - at(1.5));
});

test('the short review takes turns between kinds that have a cut', () => {
  const play = (type, n) => ({ key: `${type}${n}`, event: { type }, verdict: 'great' });
  const queue = shortReviewQueue([play('reaver_drop', 1), play('reaver_drop', 2), play('elevator', 1), play('maelstrom', 1)]);
  assert.deepEqual(queue.map((q) => q.key), ['short:reaver_drop1', 'short:maelstrom1', 'short:reaver_drop2']);
  assert.equal(queue[0].verdict, undefined);
});
