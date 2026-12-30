import test from 'node:test';
import assert from 'node:assert/strict';
import { creepAt, launchSound, MODE, cameraTrack, cargoOf, workName, workOf, forEachDot, parseUnitTracks, selectedAt, statOf, trackAt, captureView, clipKey, clipSubject, clipWindow, drawMode, frameAt, isFightEvent, parseClip, clipFraming, framedActions, fightFocus, frameLinks, lerpView, upgradesOf } from './hdClip.js';
import { decodeDXT, parseAnim } from './hdArt.js';

function clipBytes() {
  const b = new ArrayBuffer(4 + 8 + 16 + 48 + 10 + 15 + 4 + 8);
  const v = new DataView(b);
  'CLP3'.split('').forEach((c, i) => v.setUint8(i, c.charCodeAt(0)));
  v.setUint32(4, 500, true);
  v.setUint16(8, 1, true);
  v.setInt32(12, 10, true);
  v.setUint32(28, 0xf40404, true);
  let o = 76;
  v.setUint16(o, 1, true);
  [10, 20, 30, 50].forEach((n, i) => v.setInt16(o + 2 + 2 * i, n, true));
  o += 10;
  v.setUint16(o, 239, true);
  v.setUint16(o + 2, 13, true);
  v.setInt16(o + 4, -5, true);
  v.setInt16(o + 6, 700, true);
  v.setUint8(o + 8, 1);
  v.setUint8(o + 9, 10);
  v.setUint8(o + 11, 0);
  v.setUint16(o + 12, 42, true);
  v.setUint8(o + 14, 3);
  o += 15;
  v.setUint32(o, 1, true);
  v.setUint16(o + 4, 3, true);
  v.setUint16(o + 6, 300, true);
  v.setInt16(o + 8, -2, true);
  v.setInt16(o + 10, 9, true);
  return b;
}

test('parseClip reads frames, draws and slot colours', () => {
  const clip = parseClip(clipBytes());
  assert.equal(clip.from, 500);
  assert.deepEqual(clip.images, [239]);
  assert.deepEqual(clip.colors[0], [0xf4 / 255, 4 / 255, 4 / 255]);
  assert.deepEqual(clip.actions, [{ x: 10, y: 20, w: 20, h: 30 }]);
  assert.deepEqual(clip.frames.at(0)[0], { image: 239, frame: 13, x: -5, y: 700, flipped: true, modifier: 10, modData: 0, owner: 0, unit: 42, seen: 3 });
  assert.deepEqual(clip.sounds, [{ frame: 3, id: 300, x: -2, y: 9 }]);
});

test('a nuclear launch is heard everywhere, from the advisor of whoever listens', () => {
  const b = clipBytes();
  const v = new DataView(b);
  const o = b.byteLength - 8;
  v.setUint16(o + 2, 127, true);
  v.setInt16(o + 4, -32768, true);
  v.setInt16(o + 6, -32768, true);
  assert.deepEqual(parseClip(b).sounds, [{ frame: 3, id: 128, x: -32768, y: -32768, launch: true }]);
  assert.deepEqual(['Zerg', 'Terran', 'Protoss', undefined].map(launchSound), [127, 128, 129, 128]);
});

test('drawMode leaves out the interface and shades shadows', () => {
  assert.equal(drawMode(10), MODE.SHADOW);
  assert.equal(drawMode(13), MODE.SKIP);
  assert.equal(drawMode(0), MODE.NORMAL);
  assert.equal(drawMode(16), MODE.HALLUCINATION);
  assert.equal(drawMode(9), MODE.NORMAL);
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

const region = { x: 0, y: 0, w: 640, h: 480 };

test('clipWindow plays fights for as long as they last and other moments a few seconds around', () => {
  assert.deepEqual(clipWindow({ type: 'scout', second: 600, engine: { snapshot_second: 600, region } }), { from: frameAt(596), to: frameAt(604), keep: frameAt(604) });
  assert.deepEqual(clipWindow({ type: 'expansion', second: 1, engine: { snapshot_second: 13, region } }), { from: 0, to: frameAt(4), keep: frameAt(4) });
  assert.deepEqual(clipWindow({ type: 'bo_openers', second: 0, engine: { clip_seconds: [0, 7], region } }), { from: 0, to: frameAt(7), keep: frameAt(7) });
  assert.equal(clipWindow({ type: 'attack', second: 600, engine: { snapshot_second: 600 } }), null);
  const attack = clipWindow({ type: 'attack', second: 590, engine: { snapshot_second: 600, end_second: 590, region } });
  assert.deepEqual(attack, { from: frameAt(588), to: frameAt(618), keep: frameAt(603) });
  const insight = clipWindow({ type: 'eraser', second: 100, engine: { snapshot_second: 130, end_second: 160, region } });
  assert.equal(insight.from, frameAt(116));
  assert.equal(insight.to, frameAt(175));
  assert.equal(insight.keep, frameAt(160));
});

test('captureView grows the view inside the map', () => {
  assert.deepEqual(captureView({ x: 0, y: 0, w: 400, h: 300 }, 1000, 500), { x: 0, y: 0, w: 800, h: 500 });
});

test('cameraTrack eases towards the fighting and keeps the view shape inside the capture', () => {
  const view = { x: 400, y: 400, w: 400, h: 300 };
  const capture = { x: 0, y: 0, w: 1600, h: 1200 };
  const actions = [...Array(60).fill({ x: 580, y: 530, w: 40, h: 40 }), ...Array(60).fill({ x: 1100, y: 800, w: 40, h: 40 })];
  const track = cameraTrack(actions, view, capture);
  assert.equal(track.length, 120);
  const centre = (r) => [r.x + r.w / 2, r.y + r.h / 2];
  assert.ok(centre(track[0])[0] < 620);
  assert.ok(centre(track[119])[0] > 1080);
  for (const r of track) {
    assert.ok(Math.abs(r.w / r.h - 4 / 3) < 1e-9);
    assert.ok(r.x >= 0 && r.y >= 0 && r.x + r.w <= 1600 + 1e-9 && r.y + r.h <= 1200 + 1e-9);
    assert.ok(r.w >= 340 - 1e-9 && r.w <= 640 + 1e-9);
  }
});

test('clipWindow keeps playing while the killing an event started goes on', () => {
  const drop = clipWindow({ type: 'drop', second: 1116, engine: { snapshot_second: 1120, end_second: 1116, action_end_second: 1150, region: { x: 0, y: 0, w: 10, h: 10 } } });
  assert.equal(drop.keep, frameAt(1150));
  assert.ok(drop.to > frameAt(1150));
});

test('a drop clip watches only the drop point while the transports unload, not an earlier fight elsewhere', () => {
  const drop = { type: 'drop', second: 100, engine: { point: { x: 1000, y: 2000 } } };
  assert.deepEqual(clipFraming({ ...drop, type: 'attack' }), { battle: true });
  const { hold } = clipFraming(drop);
  const from = hold.until - 2;
  const fight = { x: 0, y: 0, w: 100, h: 100 };
  const held = framedActions([null, fight, fight, fight], from, clipFraming(drop));
  assert.deepEqual(held[0], hold.box);
  assert.deepEqual(held[1], hold.box);
  assert.deepEqual(held[3], fight);
});

test('a recall clip frames the Arbiter flying in together with where the recall lands', () => {
  const recall = { type: 'recall', second: 100, engine: { point: { x: 1000, y: 2000 } } };
  const framing = clipFraming(recall);
  const arbiter = { x: 0, y: 0, w: 10, h: 10 };
  const [held] = framedActions([arbiter], framing.hold.until - 1, framing);
  assert.deepEqual(held, { x: 0, y: 0, w: framing.hold.box.x + framing.hold.box.w, h: framing.hold.box.y + framing.hold.box.h });
});

test('an elevator clip frames both ends of a trip and stays wider than a fight', () => {
  const framing = clipFraming({ type: 'elevator', second: 100, engine: { point: { x: 0, y: 0 } } });
  const step = (frame) => ({ x: frame * 10, y: 0, w: 1, h: 1 });
  const spread = framedActions([step(0), step(1), step(100)], 0, framing);
  assert.deepEqual(spread[0], { x: 0, y: 0, w: 1001, h: 1 });
  assert.ok(framing.closest > 960);
  const track = cameraTrack([{ x: 1000, y: 1000, w: 10, h: 10 }], { x: 0, y: 0, w: 2048, h: 1536 }, { x: 0, y: 0, w: 4096, h: 4096 }, 0, framing.closest);
  assert.equal(track[0].w, framing.closest);
});

test('cameraTrack opens where the fighting starts, not on the whole event region', () => {
  const view = { x: 0, y: 0, w: 2048, h: 1536 };
  const capture = { x: 0, y: 0, w: 4096, h: 4096 };
  const nydus = { x: 700, y: 3000, w: 100, h: 60 };
  const [first] = cameraTrack([null, null, nydus], view, capture);
  assert.ok(Math.abs(first.x + first.w / 2 - 750) < 1 && Math.abs(first.y + first.h / 2 - 3030) < 1);
  assert.equal(first.w, 960);
});

test('cameraTrack leaves room above the fighting for a title', () => {
  const view = { x: 1000, y: 1000, w: 1000, h: 750 };
  const capture = { x: 0, y: 0, w: 4000, h: 4000 };
  const [plain] = cameraTrack([null], view, capture);
  const [roomy] = cameraTrack([null], view, capture, 0.1);
  assert.equal(Math.round(plain.y - roomy.y), Math.round(roomy.h * 0.1));
});

test('fightFocus takes in the whole path of an event that has one', () => {
  const focus = fightFocus({ engine: { region, point: { x: 1000, y: 1000 } }, path: [{ x: 1000, y: 1000 }, { x: 3000, y: 600 }] });
  assert.deepEqual(focus, { x: 616, y: 216, w: 2768, h: 1168 });
});

test('fightFocus looks around the event point, not across its whole region', () => {
  const region = { x: 0, y: 1324, w: 2048, h: 1536 };
  assert.deepEqual(fightFocus({ engine: { region } }), region);
  assert.deepEqual(fightFocus({ engine: { region, point: { x: 699, y: 2105 } } }), { x: 315, y: 1721, w: 768, h: 768 });
  assert.deepEqual(fightFocus({ engine: { region, point: { x: 100, y: 100 } } }).x, 0);
});

test('frameLinks pairs each sprite with the same image of the same owner nearest to it next frame', () => {
  const d = (image, owner, x, y) => ({ image, owner, x, y });
  const a = [d(1, 0, 100, 100), d(1, 0, 110, 100), d(2, 0, 100, 100), d(1, 1, 300, 300), d(1, 0, 500, 500)];
  const b = [d(1, 0, 112, 101), d(1, 0, 103, 100), d(1, 1, 302, 300), d(2, 1, 100, 100), d(1, 0, 900, 900)];
  assert.deepEqual([...frameLinks(a, b)], [1, 0, -1, 2, -1]);
});

test('lerpView glides a camera part of the way to the next', () => {
  const a = { x: 0, y: 0, w: 100, h: 75 };
  assert.deepEqual(lerpView(a, { x: 10, y: 20, w: 200, h: 150 }, 0.5), { x: 5, y: 10, w: 150, h: 112.5 });
  assert.equal(lerpView(a, null, 0.5), a);
});

test('clipSubject spells the units the camera follows, or nothing', () => {
  assert.equal(clipSubject({ engine: { subject: { slot: 1, types: [61, 72], units: [9001] } } }), '1:61.72:9001');
  assert.equal(clipSubject({ engine: { subject: { slot: 0, types: [43] } } }), '0:43:');
  assert.equal(clipSubject({ engine: {} }), '');
});

test('clipWindow opens some kinds earlier and closes some sooner, as they play best', () => {
  const at = (type, engine, extra = {}) => clipWindow({ type, second: 300, ...extra, engine: { region, snapshot_second: 300, ...engine } });
  assert.equal(at('hold_lurkers', {}).from, frameAt(295));
  assert.equal(at('muta_flock', {}).from, frameAt(294));
  assert.equal(at('zergling_runby', { snapshot_second: 340 }).from, frameAt(292));
  assert.equal(at('elevator', { snapshot_second: 340 }).from, frameAt(296));
  assert.equal(at('elevator', { snapshot_second: 360 }).from, frameAt(300), 'gives up its lead to reach the last hop');
  const fiveWaves = clipWindow({ type: 'elevator', second: 837, engine: { region, snapshot_second: 888, end_second: 837 } });
  assert.deepEqual([fiveWaves.from, fiveWaves.keep], [frameAt(833), frameAt(891)]);
  const cloak = at('undetected_cloak', { end_second: 508, action_end_second: 310 }, { duration_seconds: 208 });
  assert.deepEqual(cloak, { from: frameAt(285), to: frameAt(314), keep: frameAt(314) });
  const broodlings = at('broodlings', { end_second: 306, action_end_second: 316 }, { duration_seconds: 6 });
  assert.deepEqual(broodlings, { from: frameAt(298), to: frameAt(309), keep: frameAt(309) });
});

test('a cannon rush plays as a fight, over the span its event sets', () => {
  const rush = { type: 'cannon_rush', second: 180, engine: { region, snapshot_second: 182, clip_seconds: [224, 283] } };
  assert.ok(isFightEvent(rush));
  assert.deepEqual(clipWindow(rush), { from: frameAt(224), to: frameAt(283), keep: frameAt(283) });
});

test('clipWindow opens at the start second of an event with a lead up', () => {
  const event = { type: 'recall', second: 300, engine: { region: { x: 0, y: 0, w: 1, h: 1 }, snapshot_second: 300, start_second: 290 } };
  assert.equal(clipWindow(event).from, frameAt(290));
  delete event.engine.start_second;
  assert.equal(clipWindow(event).from, frameAt(298));
});

test('parseUnitTracks reads types, minimap dots, unit stats, cargo and work', () => {
  const name = 'Marine';
  const b = new ArrayBuffer(2 + 13 + name.length + 4 + 6 + 5 + 16 + 4 + 2 + 16 + 2 + 4 + name.length + 2 + 16);
  const v = new DataView(b);
  let o = 0;
  v.setUint16(o, 1, true);
  v.setUint16(o + 2, 0, true);
  v.setUint16(o + 4, 40, true);
  v.setUint8(o + 8, 1);
  v.setUint8(o + 9, 7);
  v.setUint16(o + 10, 239, true);
  v.setUint8(o + 12, 1);
  v.setUint8(o + 13, 19);
  v.setUint8(o + 14, name.length);
  name.split('').forEach((c, i) => v.setUint8(o + 15 + i, c.charCodeAt(0)));
  o += 15 + name.length;
  v.setUint32(o, 1, true);
  v.setUint16(o + 4, 8, true);
  v.setUint16(o + 6, 1, true);
  v.setUint16(o + 8, 1, true);
  o += 10;
  [3, 4, 1, 1, 2].forEach((n, i) => v.setUint8(o + i, n));
  o += 5;
  v.setUint16(o, 7, true);
  v.setUint8(o + 4, 2);
  v.setUint16(o + 6, 33, true);
  v.setUint16(o + 14, 5, true);
  o += 16 + 4;
  v.setUint16(o, 2, true);
  [[7, 0, 20, 0], [7, 65, 40, 60]].forEach((row, i) => row.forEach((n, j) => v.setUint16(o + 2 + i * 8 + j * 2, n, true)));
  o += 2 + 16;
  v.setUint16(o, 1, true);
  v.setUint8(o + 2, 0);
  v.setUint16(o + 3, 0, true);
  v.setUint8(o + 5, name.length);
  name.split('').forEach((c, i) => v.setUint8(o + 6 + i, c.charCodeAt(0)));
  o += 6 + name.length;
  v.setUint16(o, 1, true);
  [7, 0x0003, 0, 250, 0, 0xffff, 0xffff, 0xffff].forEach((n, i) => v.setUint16(o + 2 + i * 2, n, true));
  const got = parseUnitTracks(v, 0);
  assert.deepEqual(got.unitTypes.get(0), { name: 'Marine', hp: 40, shields: 0, circle: 562, circleY: 7, mainImage: 239, noKills: true, noHp: false, resource: '', healthBar: 19 });
  assert.equal(trackAt(got.tracks, 7), null);
  const track = trackAt(got.tracks, 20);
  const dots = [];
  forEachDot(track, (...d) => dots.push(d));
  assert.deepEqual(dots, [[3, 4, 1, 1, 2]]);
  assert.deepEqual(statOf(track, 7), { unit: 7, type: 0, owner: 2, hp: 33, shields: 0, energy: 0, maxEnergy: 0, kills: 5 });
  assert.equal(statOf(track, 8), null);
  assert.deepEqual(cargoOf(track, 7), [{ type: 0, hp: 20, shields: 0 }, { type: 65, hp: 40, shields: 60 }]);
  assert.deepEqual(cargoOf(track, 8), []);
  assert.deepEqual(workOf(track, 7), { kind: 'train', level: 0, what: 0, done: 0.25, queue: [0] });
  assert.equal(workOf(track, 8), null);
  assert.equal(workName(got.workNames, 'train', 0), 'Marine');
});

test('selectedAt is what a player has selected at a frame', () => {
  const selections = [{ frame: 0, owner: 1, units: [3] }, { frame: 5, owner: 2, units: [9] }, { frame: 8, owner: 1, units: [4, 6] }];
  assert.deepEqual(selectedAt(selections, 1, 7), [3]);
  assert.deepEqual(selectedAt(selections, 1, 8), [4, 6]);
  assert.deepEqual(selectedAt(selections, 2, 4), []);
});

test('parseUnitTracks reads upgrades, and upgradesOf what a player has by a frame', () => {
  const name = [...'Leg'].map((c) => c.charCodeAt(0));
  const bytes = new Uint8Array([
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    1, 0, 2, 34, 0, 3, ...name,
    0, 0, 0, 0,
    1, 0, 65, 0, 2, 13, 5, 1, 0, 34,
    3, 0, 0, 0, 0, 0, 1, 0, 13, 1, 50, 0, 1, 0, 13, 2, 60, 0, 1, 0, 34, 1,
  ]);
  const clip = parseUnitTracks(new DataView(bytes.buffer), 0);
  assert.deepEqual(upgradesOf(clip, 65, 1, 10), { levels: [{ name: '', level: 1 }, { name: '', level: 0 }], perks: [] });
  assert.deepEqual(upgradesOf(clip, 65, 1, 70), { levels: [{ name: '', level: 2 }, { name: '', level: 0 }], perks: ['Leg'] });
  assert.deepEqual(upgradesOf(clip, 65, 0, 70).levels.map((l) => l.level), [0, 0], 'the other player has none');
  assert.deepEqual(upgradesOf(clip, 7, 1, 70), { levels: [], perks: [] });
});

test('clipKey tells apart events that share their frames', () => {
  const start = (x, y) => ({ type: 'player_start', second: 0, engine: { region: { x, y, w: 768, h: 576 } } });
  assert.equal(clipKey(start(0, 0)), clipKey(start(0, 0)));
  assert.notEqual(clipKey(start(0, 0)), clipKey(start(3000, 0)));
  assert.equal(clipKey({ type: 'player_start', second: 0 }), '');
});

test('creepAt grows and recedes frame by frame, and goes back when the reader does', () => {
  const name = [...'jungle'].map((c) => c.charCodeAt(0));
  const bytes = new Uint8Array([
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    4, 0, 6, ...name, 2, 0, 0, 0,
    0, 0, 4, 0, 0, 0, 4, 0, 7, 5, 0, 255, 6, 0, 255, 7, 0, 9,
    16, 0, 2, 0, 0, 0, 7, 0, 255, 4, 0, 0,
  ]);
  const { creep } = parseUnitTracks(new DataView(bytes.buffer), 0);
  assert.equal(creep.tileset, 'jungle');
  const first = { rows: [{ tx: 1, ty: 1, n: 2 }], edges: [{ tx: 0, ty: 1, look: 7 }, { tx: 3, ty: 1, look: 9 }] };
  assert.deepEqual(creepAt(creep, 0), first);
  const kept = creepAt(creep, 3);
  assert.equal(creepAt(creep, 15), kept, 'the same until it changes');
  assert.deepEqual(creepAt(creep, 16), { rows: [{ tx: 1, ty: 1, n: 3 }], edges: [] });
  assert.deepEqual(creepAt(creep, 2), first);
  assert.equal(creepAt(null, 2), null);
});

test('an expansion holds the camera on its site all along', () => {
  const framing = clipFraming({ type: 'expansion', second: 93, engine: { point: { x: 1000, y: 800 } } });
  assert.deepEqual(framedActions([null, { x: 0, y: 0, w: 10, h: 10 }], 5000, framing), [framing.hold.box, framing.hold.box]);
  assert.equal(framing.hold.box.x + framing.hold.box.w / 2, 1000);
});
