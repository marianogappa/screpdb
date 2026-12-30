import test from 'node:test';
import assert from 'node:assert/strict';
import { FIGHT_MIN, LOOK, OBSERVER, DOUBLE_TAP, MIN_DWELL, PLAYER_DWELL, attackLooks, autoViews, createAutoCam, marchesIn, scoutsIn, engagements, fightSeconds, glide, observerShots, povJumps, scrollTrack } from './autoCam.js';

const look = (frame, kind, x, y, extra = {}) => ({ frame, owner: 1, kind, group: 0, x, y, sx: -1, sy: -1, ...extra });

test('povJumps moves the screen only where the player must have looked', () => {
  const { jumps } = povJumps([
    look(0, LOOK.SELECT, 1000, 1000),
    look(5, LOOK.SELECT, 1100, 1050),
    look(10, LOOK.ORDER, 3000, 3000),
    look(12, LOOK.RECALL, 3000, 3000, { group: 4 }),
    look(20, LOOK.TARGET, 3000, 200, { sx: 1050, sy: 1000 }),
    look(30, LOOK.RECALL, 2500, 2500, { group: 2 }),
    look(30 + DOUBLE_TAP, LOOK.RECALL, 2500, 2500, { group: 2 }),
    look(80, LOOK.TARGET, 200, 200, { sx: 3000, sy: 3000 }),
    look(90, LOOK.BUILD, 210, 260),
    look(95, LOOK.SELECT, 500, 500, { owner: 2 }),
  ], 1);
  assert.deepEqual(jumps.map((j) => [j.frame, j.why]), [[0, 'select'], [30 + DOUBLE_TAP, 'double_tap'], [80, 'target']]);
});

test('povJumps goes on from where the last stretch left the screen', () => {
  const first = povJumps([look(0, LOOK.SELECT, 1000, 1000), look(9, LOOK.RECALL, 0, 0, { group: 3 })], 1);
  const { jumps } = povJumps([look(2, LOOK.SELECT, 1100, 1000), look(4, LOOK.RECALL, 50, 50, { group: 3 })], 1, { ...first.end, recall: { group: 3, frame: -5 } });
  assert.deepEqual(jumps.map((j) => j.why), ['double_tap']);
});

test('glide cuts long moves and eases short ones', () => {
  const track = glide([{ frame: 0, x: 0, y: 0, w: 800 }, { frame: 2, x: 100, y: 0, w: 800 }, { frame: 4, x: 5000, y: 0, w: 800 }], 6, null, 0.08, 960);
  assert.equal(track[0].x, 0);
  assert.ok(track[2].x > 0 && track[2].x < 100);
  assert.equal(track[4].x, 5000);
});

const heatAt = (second, x, y, shots) => ({ frame: second * 24, x, y, shots });

test('fightSeconds joins nearby patches and scores what died', () => {
  const [s0] = fightSeconds([heatAt(0, 1000, 1000, 240), heatAt(0, 1128, 1000, 120), heatAt(0, 3000, 3000, 24)], [{ frame: 3, x: 1050, y: 1000, value: 200, type: 41 }], 24);
  assert.equal(s0.length, 2);
  const big = s0.find((f) => f.shots === 360);
  assert.ok(big.x > 1000 && big.x < 1128);
  assert.equal(big.value, 200);
  assert.equal(big.workers, 1);
  assert.ok(big.score > s0.find((f) => f.shots === 24).score);
});

test('engagements follow one fight as it walks', () => {
  const secs = fightSeconds([heatAt(0, 1000, 1000, 240), heatAt(1, 1200, 1000, 240), heatAt(2, 3500, 3500, 240)], [], 72);
  const { list } = engagements(secs);
  assert.equal(list.length, 2);
  assert.equal(list[0].seconds.length, 2);
});

const still = (x, y, count) => Array.from({ length: count }, () => ({ x, y, w: 800 }));

test('the Observer goes to a fight, stays at least MIN_DWELL, and shows players when it is quiet', () => {
  const count = 24 * 20;
  const heat = [];
  for (let s = 4; s < 8; s += 1) heat.push(heatAt(s, 2000, 2000, 600));
  const fights = engagements(fightSeconds(heat, [], count));
  const povs = new Map([[1, still(100, 100, count)], [2, still(3800, 3800, count)]]);
  const { shots } = observerShots({ count, fights, povs, players: [1, 2] });
  const cuts = shots.filter((x) => !x.follow);
  assert.equal(cuts[0].kind, 'player');
  const fight = cuts.find((x) => x.kind === 'fight');
  assert.ok(fight.frame <= 4 * 24, 'arrives before the fight starts');
  const next = cuts[cuts.indexOf(fight) + 1];
  assert.ok(next.frame - fight.frame >= MIN_DWELL);
  for (let i = 1; i < cuts.length; i += 1) assert.ok(cuts[i].frame - cuts[i - 1].frame >= Math.min(MIN_DWELL, 36) || cuts[i].kind === 'fight');
  const quiet = cuts.filter((x) => x.kind === 'player');
  assert.ok(quiet.length >= 2 && new Set(quiet.map((x) => x.slot)).size === 2);
  assert.ok(quiet.every((x, i) => i === 0 || x.frame - quiet[i - 1].frame >= Math.min(PLAYER_DWELL, MIN_DWELL)));
});

test('the Observer leaves a fight that is over for one that is on, sooner than MIN_DWELL', () => {
  const count = 24 * 14;
  const heat = [heatAt(4, 2000, 2000, 300), ...[7, 8, 9, 10].map((s) => heatAt(s, 2500, 1200, 300))];
  const { shots } = observerShots({ count, fights: engagements(fightSeconds(heat, [], count)), povs: new Map([[1, still(100, 100, count)]]), players: [1] });
  const [first, next] = shots.filter((x) => !x.follow && x.kind === 'fight');
  assert.equal(first.x, 2000);
  assert.equal(next.x, 2500);
  assert.ok(next.frame <= 7.5 * 24 && next.frame - first.frame < MIN_DWELL);
});

test('createAutoCam follows a player across stretches and restarts after a jump', () => {
  const cam = createAutoCam({ pov: 16, playerIds: [16, 17] });
  const clip = (from, looks) => ({ from, frames: new Array(48), looks, heat: [], deaths: [], slots: new Map([[16, 1], [17, 2]]) });
  const a = cam.centres(clip(0, [look(0, LOOK.SELECT, 1000, 1000)]));
  assert.equal(a[47].x, 1000);
  const b = cam.centres(clip(47, []));
  assert.equal(b[0].x, 1000);
  const c = cam.centres(clip(5000, [look(10, LOOK.SELECT, 300, 300)]));
  assert.equal(c[0].x, 300);
  const obs = createAutoCam({ pov: OBSERVER, playerIds: [16] });
  const o = obs.centres(clip(0, [look(0, LOOK.SELECT, 700, 700)]));
  assert.equal(o[10].x, 700);
  assert.equal(obs.shotAt(10).kind, 'player');
});

test('scrollTrack scrolls ahead of a near move and cuts just before a far one', () => {
  const track = scrollTrack([{ frame: 0, x: 0, y: 0, w: 800 }, { frame: 60, x: 300, y: 0, w: 800 }, { frame: 100, x: 1200, y: 0, w: 800 }, { frame: 110, x: 1300, y: 0, w: 800, why: 'double_tap' }], 120, null);
  assert.equal(track[50].x, 0, 'it waits until scrolling there takes the time left');
  assert.ok(track[57].x > 0 && track[57].x < 300, 'and is on its way before the command');
  assert.equal(track[60].x, 300, 'arriving as the command lands');
  assert.equal(track[93].x, 300);
  assert.equal(track[95].x, 1200, 'a move of more than half a screen cuts a moment early');
  assert.equal(track[105].x, 1300, 'and so does a double tap, however near');
});

test('attackLooks watches a quiet player\'s fight from their side', () => {
  const dots = new Uint8Array([10, 10, 1, 1, 0, 20, 10, 1, 1, 1]);
  const tracks = [{ frame: 0, dots }];
  const fight = { x: 480, y: 336, r: 64, score: 100 };
  const fightsPerSecond = [[], [], [fight]];
  const looks = attackLooks({ looks: [{ owner: 0, frame: 0 }], slot: 0, fightsPerSecond, tracks, count: 200 });
  assert.equal(looks.length, 1);
  assert.equal(looks[0].frame, 48);
  assert.equal(Math.round(looks[0].x), Math.round(336 + (656 - 336) * 0.35));
  const busy = attackLooks({ looks: [{ owner: 0, frame: 40 }], slot: 0, fightsPerSecond, tracks, count: 200 });
  assert.equal(busy.length, 0, 'a player still giving commands was looking where they gave them');
});

test('the Observer holds its shot while a fight stays inside it, and reframes once it spills out', () => {
  const count = 24 * 16;
  const heat = [];
  for (let s = 2; s < 12; s += 1) heat.push(heatAt(s, s < 8 ? 2000 + s * 10 : 2450, 2000, 600));
  const fights = engagements(fightSeconds(heat, [], count));
  const povs = new Map([[1, still(100, 100, count)]]);
  const { shots } = observerShots({ count, fights, povs, players: [1] });
  const follows = shots.filter((x) => x.kind === 'fight' && x.follow);
  assert.equal(follows.length, 1, 'one reframe when the fight moves away, none while it shuffles in place');
  assert.ok(follows[0].frame >= 7.5 * 24, "not before the fight moves");
});

test('povJumps leaves the screen where it is for an order into ground the player never saw', () => {
  const looks = [look(0, LOOK.SELECT, 1000, 1000), look(10, LOOK.TARGET, 3000, 3000), look(20, LOOK.TARGET, 200, 200)];
  const explored = (frame, x) => x < 2000;
  const { jumps } = povJumps(looks, 1, null, explored);
  assert.deepEqual(jumps.map((j) => [j.frame, j.why]), [[0, 'select'], [20, 'target']]);
});

test('the Observer tours the players\' busy buildings when nothing fights, clicking each', () => {
  const count = 24 * 12;
  const povs = new Map([[1, still(100, 100, count)], [2, still(3800, 3800, count)]]);
  const spots = (slot, frame) => ({ x: slot * 1000, y: frame, unit: slot * 10 });
  const { shots } = observerShots({ count, fights: engagements([]), povs, players: [1, 2], spots });
  const cuts = shots.filter((x) => !x.follow);
  assert.ok(cuts.length >= 3, 'a spot every few seconds');
  assert.deepEqual(cuts.slice(0, 3).map((x) => [x.slot, x.pick]), [[1, 10], [2, 20], [1, 10]]);
  assert.ok(cuts.every((x, i) => i === 0 || x.frame - cuts[i - 1].frame >= PLAYER_DWELL));
});

test('marchesIn follows an army sent at the enemy until it gets there, and ignores workers and short moves', () => {
  const stats = (rows) => {
    const v = new DataView(new ArrayBuffer(rows.length * 16));
    rows.forEach(([unit, type, owner], i) => {
      v.setUint16(i * 16, unit, true);
      v.setUint16(i * 16 + 2, type, true);
      v.setUint8(i * 16 + 4, owner);
    });
    return v;
  };
  const enemyBase = new Uint8Array([100, 14, 4, 3, 2]);
  const tracks = [{ frame: 0, dots: enemyBase, stats: stats([[1, 43, 1], [2, 43, 1], [3, 41, 1]]) }];
  const at = (x) => [{ unit: 1, x, y: 500 }, { unit: 2, x: x + 40, y: 500 }, { unit: 3, x: 300, y: 300 }];
  const frames = Array.from({ length: 200 }, (_, f) => at(500 + f * 15));
  const clip = {
    from: 0, frames, tracks,
    selections: [{ frame: 0, owner: 1, units: [1, 2] }, { frame: 50, owner: 1, units: [3] }],
    looks: [look(10, LOOK.TARGET, 3264, 500, { owner: 1 }), look(60, LOOK.TARGET, 3264, 500, { owner: 1 })],
  };
  const marchAt = marchesIn(clip, [1, 2], 200);
  assert.equal(marchAt(5), null, 'not before the order');
  const m = marchAt(20);
  assert.ok(m && m.slot === 1 && m.pick === 1);
  assert.ok(m.x > 820 && m.x < 820 + m.w / 2, 'framed around the army and a little of the way ahead');
  assert.ok(m.w >= 960);
  assert.equal(marchAt(185), null, 'the worker sent alone is not a march, and the army has arrived');
});

test('the Observer glances at a big fight from far out, then watches it from close', () => {
  const count = 24 * 10;
  const heat = [];
  for (let s = 1; s < 9; s += 1) heat.push(heatAt(s, 2000, 2000, 600));
  const fights = engagements(fightSeconds(heat, [], count));
  const povs = new Map([[1, still(100, 100, count)]]);
  const widen = (f) => ({ ...f, x0: f.x0 - 900, x1: f.x1 + 900 });
  const { shots } = observerShots({ count, fights, povs, players: [1], widen });
  const fight = shots.filter((x) => x.kind === 'fight');
  assert.ok(fight[0].w > 1800, 'a glance at the whole thing');
  assert.equal(fight[1].w, 1150, 'then close');
  assert.ok(fight[1].frame - fight[0].frame <= 30);
  assert.ok(fight.slice(1).every((x) => x.w <= 1150));
});

test('the Observer stays on a fight that goes on into the next stretch', () => {
  const count = 24 * 10;
  const povs = new Map([[1, still(100, 100, count)]]);
  const watch = (from, to, state, nextId) => {
    const heat = [];
    for (let s = from; s < to; s += 1) heat.push(heatAt(s, 2000, 2000, 600));
    const fights = engagements(fightSeconds(heat, [], count), nextId);
    return { nextId: fights.nextId, ...observerShots({ count, fights, povs, players: [1], state }) };
  };
  const first = watch(1, 10, null, 1);
  const second = watch(1, 6, first.end, first.nextId);
  const cuts = second.shots.filter((x) => !x.follow);
  assert.ok(cuts[0].frame >= 6.5 * 24, 'no new shot until the fight is over');
  const ends = watch(9, 9, first.end, first.nextId);
  assert.ok(ends.shots.filter((x) => !x.follow)[0].frame >= 24, 'a fight that stops at the end of a stretch keeps its aftermath');
});

test('the Observer does not reframe a wide fight until its glance is over', () => {
  const count = 24 * 10;
  const seconds = Array.from({ length: 10 }, (_, second) => ({ second, x: second > 1 ? 2500 : 2000, y: 2000, x0: 1000, x1: 3000, y0: 1900, y1: 2100, score: 200, value: 0 }));
  const fights = { list: [{ id: 1, seconds, peak: 200 }], nextId: 2 };
  const { shots } = observerShots({ count, fights, povs: new Map([[1, still(100, 100, count)]]), players: [1] });
  const fight = shots.filter((x) => x.kind === 'fight');
  assert.ok(fight[0].w > 1800);
  assert.ok(fight[1].frame - fight[0].frame >= 28, 'the whole glance is held');
});

test('marchesIn puts a loaded Dropship ahead of a bigger army, however it flies, until it unloads', () => {
  const stats = (rows) => {
    const v = new DataView(new ArrayBuffer(rows.length * 16));
    rows.forEach(([unit, type, owner], i) => {
      v.setUint16(i * 16, unit, true);
      v.setUint16(i * 16 + 2, type, true);
      v.setUint8(i * 16 + 4, owner);
    });
    return v;
  };
  const cargo = (ship, n) => {
    const v = new DataView(new ArrayBuffer(n * 8));
    for (let i = 0; i < n; i += 1) v.setUint16(i * 8, ship, true);
    return v;
  };
  const units = stats([[1, 11, 0], [2, 32, 1], [3, 32, 1], [4, 32, 1], [9, 106, 1]]);
  const base = new Uint8Array([108, 92, 4, 3, 0]);
  const tracks = [{ frame: 0, dots: base, stats: units, cargo: cargo(1, 4) }, { frame: 150, dots: base, stats: units, cargo: cargo(1, 0) }];
  const frames = Array.from({ length: 300 }, (_, f) => [{ unit: 1, x: 3000 - f * 5, y: 3000 }, { unit: 2, x: 500, y: 500 + f }, { unit: 3, x: 540, y: 500 + f }, { unit: 4, x: 580, y: 500 + f }, { unit: 9, x: 3500, y: 300 }]);
  const clip = {
    from: 0, frames, tracks,
    selections: [{ frame: 0, owner: 0, units: [1] }, { frame: 5, owner: 1, units: [2, 3, 4] }],
    looks: [look(2, LOOK.TARGET, 4000, 4000, { owner: 0 }), look(8, LOOK.TARGET, 3500, 3000, { owner: 1 })],
  };
  const marchAt = marchesIn(clip, [0, 1], 300);
  assert.equal(marchAt(20)?.drop, true, 'the drop, though it flies to a corner far from the enemy');
  assert.equal(marchAt(160)?.drop, true, 'still on it just after the unload');
  assert.equal(marchAt(260)?.drop, false, 'then back to the army');
});

test('scoutsIn follows a worker that left home as it nears the enemy, early in the game only', () => {
  const v = new DataView(new ArrayBuffer(3 * 16));
  [[1, 106, 0], [2, 7, 0], [3, 7, 0]].forEach(([unit, type, owner], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint16(i * 16 + 2, type, true);
    v.setUint8(i * 16 + 4, owner);
  });
  const enemyHall = new Uint8Array([100, 100, 4, 3, 1]);
  const frames = Array.from({ length: 100 }, (_, f) => [{ unit: 1, x: 300, y: 300 }, { unit: 2, x: 340, y: 300 }, { unit: 3, x: 1500 + f * 15, y: 3200 }]);
  const clip = { from: 0, frames, tracks: [{ frame: 0, dots: enemyHall, stats: v }] };
  const scoutAt = scoutsIn(clip, [0, 1]);
  assert.equal(scoutAt(0), null, 'still far from the enemy');
  const s = scoutAt(99);
  assert.ok(s && s.pick === 3 && s.slot === 0, 'the worker away from home, not the one mining');
  assert.equal(scoutsIn({ ...clip, from: 24 * 400 }, [0, 1])(99), null, 'not late in the game');
});

const statRows = (rows) => {
  const v = new DataView(new ArrayBuffer(rows.length * 16));
  rows.forEach(([unit, type, owner, hp = 100], i) => {
    v.setUint16(i * 16, unit, true);
    v.setUint16(i * 16 + 2, type, true);
    v.setUint8(i * 16 + 4, owner);
    v.setUint16(i * 16 + 6, hp, true);
  });
  return v;
};

const spottingClip = () => ({
  from: 2400,
  frames: Array.from({ length: 480 }, () => [{ unit: 1, x: 3000, y: 3000, seen: 0b11 }, { unit: 2, x: 2700, y: 3000, seen: 0b11 }, { unit: 3, x: 500, y: 500, seen: 0b10 }]),
  tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, 72, 1], [2, 3, 0], [3, 154, 1]]) }],
  selections: [], looks: [look(0, LOOK.SELECT, 500, 500)], heat: [], deaths: [], slots: new Map([[10, 0], [11, 1]]),
});

test('the Observer goes to a sighting, clicks what was seen, calls it out, then moves on', () => {
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [10, 11], sightings: () => [{ second: 105, player: 10, types: [169, 72], label: 'Carriers spotted' }] });
  cam.centres(spottingClip());
  const at = Math.round(105 * (1000 / 42));
  assert.equal(cam.sightingAt(at - 1), null, 'not called out before it is seen');
  assert.deepEqual(cam.sightingAt(at + 1), { unit: 1, label: 'Carriers spotted' });
  assert.equal(cam.shotAt(at + 24).kind, 'sighting');
  assert.equal(cam.pickAt(at + 24), 1);
  assert.equal(cam.sightingAt(at + 24 * 6), null);
  assert.equal(cam.shotAt(at + 24 * 8).kind, 'player');
});

test('the Observer keeps a unit clicked in a fight nobody is hurt in, and replaces one that dies', () => {
  const draw = (unit, x) => ({ unit, x, y: 1000, seen: 3 });
  const clip = {
    from: 0,
    frames: Array.from({ length: 480 }, () => [draw(1, 1000), draw(2, 1100)]),
    tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, 65, 0], [2, 65, 1]]) }, { frame: 200, dots: new Uint8Array(), stats: statRows([[2, 65, 1]]) }],
    heat: Array.from({ length: 480 }, (_, frame) => ({ frame, x: 1000, y: 1000, shots: 10 })),
    selections: [], looks: [look(0, LOOK.SELECT, 1000, 1000)], deaths: [], slots: new Map([[10, 0], [11, 1]]),
  };
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [10, 11] });
  cam.centres(clip);
  assert.equal(cam.shotAt(100).kind, 'fight');
  assert.equal(cam.pickAt(100), 1);
  assert.equal(cam.pickAt(230), 2, 'the first died');
  cam.centres({ ...clip, from: 480 });
  assert.equal(cam.pickAt(500), 2, 'a fight that goes on into the next clip keeps its clicks');
});

test('marchesIn follows a loaded Shuttle, and not a loaded Carrier', () => {
  const cargo = new DataView(new ArrayBuffer(8));
  cargo.setUint16(0, 1, true);
  const drop = (type) => marchesIn({
    from: 0,
    frames: Array.from({ length: 100 }, () => [{ unit: 1, x: 500, y: 500 }]),
    tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, type, 0]]), cargo }],
    selections: [{ frame: 0, owner: 0, units: [1] }],
    looks: [look(2, LOOK.TARGET, 3000, 3000, { owner: 0 })],
  }, [0, 1], 100)(20);
  assert.equal(drop(69)?.drop, true);
  assert.equal(drop(72), null);
});

test('a first unit is labelled from when it is in view, and an upgrade waits for its units', () => {
  const news = [
    { second: 10, player: 1, type: 60, kind: 'unit', name: 'Corsair', label: '1st Corsair 0:10' },
    { second: 10, player: 1, type: 65, kind: 'upgrade', name: 'Zealot Speed' },
  ];
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [1, 2], mapWidth: 4096, mapHeight: 4096, news: () => news });
  const count = 500;
  const stats = new DataView(new ArrayBuffer(32));
  [[7, 60], [8, 65]].forEach(([unit, type], i) => {
    stats.setUint16(i * 16, unit, true);
    stats.setUint16(i * 16 + 2, type, true);
    stats.setUint8(i * 16 + 4, 0);
  });
  const clip = {
    from: 0, looks: [], heat: [], deaths: [], selections: [], fog: [], slots: new Map([[1, 0], [2, 1]]),
    frames: Array.from({ length: count }, () => [{ unit: 7, x: 1000, y: 1000, seen: 3 }, { unit: 8, x: 3000, y: 3000, seen: 3 }]),
    tracks: [{ frame: 0, stats, dots: [] }],
  };
  cam.centres(clip);
  const away = { x: 0, y: 0, w: 500, h: 500 };
  const onCorsair = { x: 800, y: 800, w: 500, h: 500 };
  const onZealot = { x: 2800, y: 2800, w: 500, h: 500 };
  assert.deepEqual(cam.firstsAt(250, clip, away), []);
  assert.equal(cam.firstsAt(300, clip, onCorsair)[0].label, '1st Corsair 0:10');
  assert.equal(cam.firstsAt(355, clip, onCorsair).length, 1);
  assert.equal(cam.firstsAt(365, clip, onCorsair).length, 0);
  assert.deepEqual(cam.newsAt(250, clip, away), []);
  assert.equal(cam.newsAt(260, clip, onZealot)[0].name, 'Zealot Speed');
  assert.deepEqual(cam.newsAt(320, clip, onZealot), []);
});

test('the camera always stands somewhere, even through the eyes of a player who gives no commands', () => {
  const silent = { ...spottingClip(), looks: [] };
  const camera = (pov, clip, playerIds = [10, 11]) => {
    const centres = createAutoCam({ pov, playerIds, mapWidth: 4096, mapHeight: 4096 }).centres(clip);
    assert.equal(centres.length, clip.frames.length);
    assert.ok(autoViews(centres, 4 / 3, 1, 4096, 4096).every(Boolean));
    return centres[0];
  };
  assert.deepEqual([camera(11, silent).x, camera(11, silent).y], [500, 500], 'at their base');
  assert.deepEqual([camera(10, silent).x, camera(10, silent).y], [2700, 3000], 'without a base, at their units');
  assert.equal(camera(99, silent).x, 500, 'a player the stretch does not know: at a base');
  const left = { ...silent, tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, 154, 0], [3, 131, 11]]) }] };
  assert.equal(camera(11, left).x, 500, 'once they left the game: at the base they left, not the opponent\'s');
  const empty = { ...silent, frames: Array.from({ length: 48 }, () => []), tracks: [] };
  assert.equal(camera(11, empty).x, 2048, 'with no units at all: the middle of the map');
  camera(OBSERVER, empty);
});

test('fightSeconds sees a fight where Zerglings bite and nothing shoots', () => {
  const bite = (second, x, extra = {}) => ({ frame: Math.ceil((second * 1000) / 42) + 1, owner: 0, killer: 1, killerType: 37, type: 37, x, y: 1000, value: 25, ...extra });
  const secs = fightSeconds([], [0, 1, 1, 2, 3].map((s, i) => bite(s, 1000 + i * 20)), 24 * 6);
  assert.ok([0, 1, 2, 3].every((s) => secs[s].length === 1 && secs[s][0].score >= FIGHT_MIN));
  assert.equal(engagements(secs).list.length, 1, 'one fight all along');
  assert.deepEqual(fightSeconds([], [bite(1, 1000)], 72).flat(), [], 'one death is no fight');
  assert.deepEqual(fightSeconds([], [bite(1, 1000), bite(1, 3000)], 72).flat(), [], 'nor are two far apart');
  assert.deepEqual(fightSeconds([], [bite(1, 1000, { killer: 0 }), bite(1, 1000, { killer: 0 })], 72).flat(), [], 'nor units killed by their own');
});

test('the Observer stays on a nuke from the laser dot to its aftermath, whatever fights elsewhere', () => {
  const at = (from) => {
    const frames = Array.from({ length: 480 }, (_, f) => {
      const now = from + f;
      const draws = [{ unit: 1, image: 1, owner: 0, x: 1000, y: 1300, seen: 3 }, { unit: 2, image: 2, owner: 1, x: 3000, y: 3000, seen: 3 }];
      if (now >= 120 && now < 460) draws.push({ unit: 0, image: 233, owner: 0, x: 1000, y: 1000, seen: 3 });
      if (now >= 460 && now < 530) draws.push({ unit: 3, image: 316, owner: 0, x: 1000, y: 680 + (now - 460) * 4, seen: 3 });
      if (now >= 530 && now < 580) draws.push({ unit: 0, image: 318, owner: 0, x: 1000, y: 958, seen: 3 });
      return draws;
    });
    return {
      from, frames, images: [1, 2, 233, 316, 318],
      tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, 1, 0], [2, 65, 1]]) }],
      heat: Array.from({ length: 480 }, (_, frame) => ({ frame, x: 3000, y: 3000, shots: 60 })),
      selections: [], looks: [look(0, LOOK.SELECT, 1000, 1000)], deaths: [], slots: new Map([[10, 0], [11, 1]]),
    };
  };
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [10, 11] });
  const first = cam.centres(at(0));
  const next = cam.centres(at(479));
  assert.equal(cam.shotAt(60).kind, 'fight');
  for (const f of [150, 300, 470, 525, 575, 620]) assert.equal(cam.shotAt(f).kind, 'nuke', `at ${f}`);
  assert.equal(cam.shotAt(700).kind, 'fight');
  assert.equal(cam.pickAt(300), 1, 'the Ghost is clicked');
  for (const c of [first[300], next[60]]) {
    assert.equal(Math.round(c.x), 1000);
    assert.equal(Math.round(c.y), 1090);
  }
});

const overlordClip = (dx, fromSecond) => ({
  from: Math.round(fromSecond * 1000 / 42),
  frames: Array.from({ length: 714 }, (_, f) => [{ unit: 1, x: 500, y: 500 }, { unit: 2, x: 3500, y: 3500 }, { unit: 3, x: 3000 + f * dx, y: 3300 }]),
  tracks: [{ frame: 0, dots: new Uint8Array([14, 14, 4, 3, 0, 108, 108, 4, 3, 1]), stats: statRows([[1, 131, 0], [2, 106, 1], [3, 42, 0]]) }],
  selections: [], looks: [look(0, LOOK.SELECT, 500, 500, { owner: 0 }), look(0, LOOK.SELECT, 3500, 3500)], heat: [], deaths: [], slots: new Map([[10, 0], [11, 1]]),
});
const secondsOnScout = (clip) => {
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [10, 11] });
  cam.centres(clip);
  return Array.from({ length: 29 }, (_, s) => cam.shotAt(clip.from + s * 24)).filter((x) => String(x?.id).startsWith('scout')).length;
};

test('the Observer glances at an Overlord flying in once, and never at a parked one', () => {
  assert.equal(secondsOnScout(overlordClip(0, 100)), 0);
  const seen = secondsOnScout(overlordClip(0.8, 100));
  assert.ok(seen >= 3 && seen <= 7, `${seen}s`);
});

// A loaded Shuttle of player 0's flies from x on, 5 map pixels a frame in direction way, ordered to goal; both
// players look at their own bases, 0's on the left and 1's on the right.
const shuttleSeconds = (x, way, goal) => {
  const cargo = new DataView(new ArrayBuffer(8));
  cargo.setUint16(0, 3, true);
  const clip = {
    from: 24 * 500,
    frames: Array.from({ length: 480 }, (_, f) => [{ unit: 1, x: 500, y: 500 }, { unit: 2, x: 6000, y: 500 }, { unit: 3, x: x + f * 5 * way, y: 500 }]),
    tracks: [{ frame: 0, dots: new Uint8Array(), stats: statRows([[1, 154, 0], [2, 106, 1], [3, 69, 0]]), cargo }],
    selections: [{ frame: 0, owner: 0, units: [3] }],
    looks: [look(0, LOOK.SELECT, 500, 500, { owner: 0 }), look(0, LOOK.SELECT, 6000, 500), look(2, LOOK.TARGET, goal, 500, { owner: 0 })],
    heat: [], deaths: [], slots: new Map([[10, 0], [11, 1]]),
  };
  const cam = createAutoCam({ pov: OBSERVER, playerIds: [10, 11] });
  cam.centres(clip);
  return Array.from({ length: 20 }, (_, s) => s).filter((s) => cam.shotAt(clip.from + s * 24)?.kind === 'march');
};

test('a drop setting off gets a glance, and is followed again as it nears the enemy', () => {
  const setsOff = shuttleSeconds(1200, 1, 6000);
  assert.ok(setsOff.length >= 4 && setsOff.length <= 7, `${setsOff}`);
  assert.ok(setsOff.every((s) => s < 8));
  assert.ok(shuttleSeconds(3500, 1, 6000).includes(19), 'near the enemy it is on screen');
});

test('a transport flying home from the enemy is not followed', () => {
  assert.deepEqual(shuttleSeconds(5500, -1, 700), []);
});

test('the Observer leaves shooting nobody answers for a fight with two sides, and stays when there is none', () => {
  const count = 24 * 30;
  const steady = (from, x, y, shots) => Array.from({ length: 30 - from }, (_, i) => Array.from({ length: 24 }, (_, k) => ({ ...heatAt(from + i, x, y, shots), frame: (from + i) * 24 + k }))).flat();
  const shotsOf = (heat, uncontested) => observerShots({ count, fights: engagements(fightSeconds(heat, [], count)), povs: new Map([[1, still(100, 100, count)]]), players: [1], uncontested }).shots.filter((x) => x.kind === 'fight' && !x.follow);
  const siege = steady(0, 1000, 3000, 4);
  const battle = steady(10, 3000, 1000, 6);
  const oneSided = (f) => f.x < 2000;
  assert.deepEqual(shotsOf([...siege, ...battle], oneSided).map((x) => Math.round(x.x / 1000)), [1, 3]);
  assert.deepEqual(shotsOf([...siege, ...battle], () => false).map((x) => Math.round(x.x / 1000)), [1], 'two real fights: no cutting for a slightly bigger one');
  assert.deepEqual(shotsOf(siege, oneSided).map((x) => Math.round(x.x / 1000)), [1]);
});
