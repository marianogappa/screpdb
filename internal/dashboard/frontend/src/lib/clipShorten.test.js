import { test } from 'node:test';
import assert from 'node:assert/strict';
import { FRAME_MS, framedActions } from './hdClip.js';
import { DIP_IN, heldView, shortJump, shortPlace, shortPlan, shortSecond, cutsShort, fallOf, fitPlan } from './clipShorten.js';

const at = (s) => Math.round((s * 1000) / FRAME_MS);
const clipOf = (seconds, deaths) => ({ from: at(1000), frames: new Array(at(seconds)).fill([]), slots: new Map([[7, 2], [8, 1]]), deaths });
const kill = (s, value = 100, type = 64) => ({ frame: at(s), owner: 1, killer: 2, value, type });
const drop = { type: 'reaver_drop', second: 1010, actor: { player_id: 7 } };

test('a drop keeps the unload, its burst of killing, and a last look at its final kill', () => {
  const plan = shortPlan(drop, clipOf(60, [kill(12), kill(13), kill(30), kill(31), kill(50, 50)]));
  assert.deepEqual(plan.segments, [[at(10) - at(2), at(13) + at(2) + 1], [at(50) - at(1), at(50) + at(1.5) + 1]]);
});

test('after its few seconds of killing, a drop jumps to its town hall falling', () => {
  const plan = shortPlan(drop, clipOf(60, [kill(12, 400), kill(13, 400), kill(45, 100, 154)]));
  assert.equal(plan.segments[plan.segments.length - 1][1], at(45) + at(1.5) + 1);
});

test('kinds whose whole length is the show, and plays that killed nothing, play in full', () => {
  assert.equal(shortPlan({ ...drop, type: 'elevator' }, clipOf(60, [kill(12)])), null);
  assert.equal(shortPlan(drop, clipOf(60, [{ ...kill(12), killer: 1, owner: 2 }])), null);
  assert.equal(shortPlan(drop, clipOf(4, [kill(2.5)])), null);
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
  const cargo = new DataView(new ArrayBuffer(8));
  cargo.setUint16(0, 5, true);
  clip.tracks = [{ frame: 0, stats, cargo }];
  const base = { polygon: [{ x: 500, y: 500 }, { x: 900, y: 500 }, { x: 900, y: 900 }, { x: 500, y: 900 }] };
  const plan = shortPlan({ ...drop, second: 1022, base }, clip);
  assert.equal(plan.segments[0][0], at(20) - at(0.5));
});

test('only the kinds with a cut are cut short', () => {
  assert.equal(cutsShort('reaver_drop'), true);
  assert.equal(cutsShort('maelstrom'), true);
  assert.equal(cutsShort('elevator'), false);
});

test('a recall keeps a few seconds after each recall, the second one included', () => {
  const clip = clipOf(60, [kill(14), kill(15), kill(40), kill(41)]);
  clip.looks = [{ frame: at(10), owner: 2, kind: 4 }, { frame: at(36), owner: 2, kind: 4 }, { frame: at(37), owner: 2, kind: 4 }];
  const plan = shortPlan({ type: 'recall', second: 1010, chained: true, actor: { player_id: 7 } }, clip);
  const kept = (s) => plan.segments.some(([a, b]) => at(s) >= a && at(s) < b);
  assert.ok(kept(13.9) && kept(36.5) && kept(43));
  assert.ok(!kept(20) && !kept(30));
});

test('a Maelstrom ends with the air units it caught, not the ground fight after', () => {
  const muta = (s) => ({ ...kill(s), type: 43 });
  const plan = shortPlan({ type: 'maelstrom', second: 1005, actor: { player_id: 7 } }, clipOf(40, [muta(7), muta(8), kill(20), kill(30)]));
  assert.equal(plan.segments[plan.segments.length - 1][1], at(8) + at(1.5) + 1);
});

test('kills away from the event focus are not the play kills', () => {
  const far = { ...kill(12), x: 3000, y: 3000 };
  const near = { ...kill(13), x: 100, y: 100 };
  const event = { ...drop, engine: { focus: { x: 0, y: 0, w: 640, h: 640 } } };
  const plan = shortPlan(event, clipOf(40, [far, near]));
  assert.equal(plan.segments[0][1], at(13) + at(2) + 1);
});

test('a raid that kills on ends on a jump to its last kill, even a short way on', () => {
  const plan = shortPlan(drop, clipOf(40, [kill(12), kill(13), kill(14), kill(16), kill(17.5), kill(22)]));
  assert.equal(plan.segments.length, 2);
  assert.equal(plan.segments[1][0], at(22) - at(1));
});

test('a last look holds the camera on the last kills', () => {
  const plan = shortPlan(drop, clipOf(40, [kill(12), kill(13), kill(14), kill(16), kill(17.5), { ...kill(22), x: 900, y: 700 }]));
  const cam = { x: 0, y: 0, w: 400, h: 300 };
  assert.deepEqual(heldView(plan, plan.segments[1][0] + 5, cam), { x: 700, y: 550, w: 400, h: 300 });
  assert.equal(heldView(plan, plan.segments[0][0], cam), cam);
  assert.deepEqual(heldView(plan, plan.segments[1][0] + 5, cam, { x: 0, y: 0, w: 1000, h: 800 }), { x: 600, y: 500, w: 400, h: 300 });
  assert.deepEqual(heldView(plan, plan.segments[1][0] + 5, cam, { x: 0, y: 0, w: 200, h: 800 }), { x: 0, y: 625, w: 200, h: 150 });
});

test('the fight that broke a ZvZ plays from the armies meeting to its last death, whoever died, less its lulls', () => {
  const attack = { type: 'attack', second: 1005, actor: { player_id: 7 }, why_breaks: 'actor', engine: { focus: { x: 0, y: 0, w: 10, h: 10 } } };
  const lost = (s) => ({ ...kill(s), owner: 2, killer: 1, x: 5000, y: 5000 });
  const plan = shortPlan(attack, clipOf(50, [lost(5), kill(9), lost(13), lost(17), lost(40), lost(43)]));
  assert.deepEqual(plan.segments, [[0, at(17) + at(1.5)], [at(40) - at(2.5), at(43) + at(1.5)]]);
  assert.equal(shortPlan(attack, clipOf(10, [lost(5), lost(9)])), null, 'a fight without a lull plays in full');
});

test('an attack that went wrong ends on its last losses, however short its cut', () => {
  const lost = (s) => ({ ...kill(s), owner: 2, killer: 1 });
  const clip = clipOf(60, [kill(5), kill(9), ...[20, 24, 28, 32, 36, 38, 40].map(lost)]);
  const attack = (outcome) => ({ type: 'attack', second: 1005, actor: { player_id: 7 }, outcome });
  const failed = attack({ killed: 200, lost: 700 });
  const plan = shortPlan(failed, clip);
  assert.ok(plays(plan, 5) && plays(plan, 36) && plays(plan, 40) && !plays(plan, 25));
  const tight = fitPlan(failed, clip, plan, 6);
  assert.equal(lasts(tight), 6);
  assert.ok(plays(tight, 40));
  assert.ok(!plays(shortPlan(attack({ killed: 700, lost: 200 }), clip), 40), 'one that went well does not');
});

test('a failed attack that razed a base shows the base falling and how it ended, in no more time', () => {
  const lost = (s) => ({ ...kill(s), owner: 2, killer: 1 });
  const hall = (s) => ({ ...kill(s), type: 131 });
  const failed = { type: 'attack', second: 1005, actor: { player_id: 7 }, outcome: { killed: 200, lost: 2000, town_hall: true } };
  for (const falls of [8, 15, 24, 27, 31]) {
    const clip = clipOf(70, [kill(5), kill(9), hall(falls), ...[20, 24, 28, 32, 36, 38, 40].map(lost)]);
    const plan = shortPlan(failed, clip);
    for (const seconds of [6, 8, 10, 15]) {
      const fit = fitPlan(failed, clip, plan, seconds);
      if (!fit) continue;
      assert.ok(plays(fit, falls) && plays(fit, falls + 1), `falls at ${falls}, ${seconds} s`);
      assert.ok(plays(fit, 40), `ends, falls at ${falls}, ${seconds} s`);
      assert.ok(fit.seconds <= seconds + 1, `${fit.seconds} s for ${seconds}`);
      fit.segments.forEach(([a], i) => assert.ok(i === 0 || a - fit.segments[i - 1][1] >= at(1), 'a dip that skips nothing'));
    }
  }
});

const lasts = (plan) => Math.round(plan.seconds);
const plays = (plan, s) => shortSecond(plan, at(s)) != null;

test('a cut grows into the fight that ran on, and is the whole clip when that fits', () => {
  const clip = clipOf(60, [kill(12), kill(13), kill(20), kill(22)]);
  const plan = shortPlan(drop, clip);
  const grown = fitPlan(drop, clip, plan, plan.seconds + 8);
  assert.equal(lasts(grown), Math.round(plan.seconds + 8));
  assert.ok(plays(grown, 12) && plays(grown, 20) && plays(grown, 22));
  assert.equal(fitPlan(drop, clip, plan, 59.5), null);
});

test('a cut that must be shorter keeps its killing', () => {
  const clip = clipOf(60, [kill(12), kill(13)]);
  const less = fitPlan(drop, clip, { segments: [[at(2), at(20)]], held: null }, 6);
  assert.equal(lasts(less), 6);
  assert.ok(plays(less, 12) && plays(less, 13));
});

test('a long clip with no cut of its own opens on its start and goes to its deadliest part', () => {
  const flock = { type: 'muta_flock', second: 1002, actor: { player_id: 7 } };
  const cut = fitPlan(flock, clipOf(60, [kill(10), kill(40), kill(42), kill(45)]), null, 15);
  assert.equal(lasts(cut), 15);
  assert.ok(plays(cut, 0) && plays(cut, 40) && plays(cut, 45));
  const quiet = fitPlan({ ...flock, second: 1030 }, clipOf(60, []), null, 15);
  assert.ok(plays(quiet, 30) && lasts(quiet) === 15);
});

test('a last look keeps its camera while it is a part of its own', () => {
  const clip = clipOf(60, [kill(12), kill(13), kill(50)]);
  const segments = [[at(8), at(15)], [at(49), at(51)]];
  const plan = { segments, held: { from: at(49), x: 1, y: 1 } };
  const fit = fitPlan(drop, clip, plan, 12);
  assert.ok(fit.held && fit.segments.some(([a]) => a === fit.held.from));
  assert.equal(fitPlan(drop, clip, plan, 55).held, null);
});

test('the camera is on a town hall as it falls, wherever the army it follows is', () => {
  const event = { type: 'attack', second: 1010, actor: { player_id: 7 }, outcome: { town_hall: true } };
  const fall = fallOf(event, clipOf(60, [kill(12), { ...kill(30, 300, 131), x: 288, y: 272 }]));
  assert.ok(fall.from <= at(30) - at(2.5) && fall.to >= at(30) + at(1));
  const army = { x: 1200, y: 1200, w: 100, h: 100 };
  const framed = framedActions(new Array(at(60)).fill(army), 0, null, fall);
  assert.deepEqual(framed[at(30)], { x: 128, y: 112, w: 320, h: 320 });
  assert.equal(framed[at(10)], army);
  assert.equal(fallOf({ ...event, outcome: {} }, clipOf(60, [kill(30, 300, 131)])), null);
});

test('a big battle is shown for longer than a skirmish', () => {
  const clip = clipOf(60, Array.from({ length: 30 }, (_, i) => kill(12 + i)));
  const cut = (killed) => shortPlan({ type: 'attack', second: 1010, actor: { player_id: 7 }, outcome: { killed, lost: 0 } }, clip).seconds;
  assert.ok(cut(4500) - cut(0) > 13);
  assert.equal(cut(90000), cut(9000));
});
