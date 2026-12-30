// Reads a game clip (internal/dashboard encodeClip): per frame, the images the game draws, back to front.

export const FRAME_MS = 42;
const DRAW_BYTES = 15;
// A frame starts with its count of images and where the action is.
const FRAME_HEAD_BYTES = 10;
// CLIP_VERSION tells the browser's cache a clip of the same frames is now recorded differently.
const CLIP_VERSION = '21';

// The X of a sound heard everywhere, and the advisors' "Nuclear launch detected" by race: the game's advisor is the
// listener's own, and a Terran one speaks to whoever watches no player in particular.
const NO_PLACE = -32768;
const LAUNCH_SOUNDS = { zerg: 127, terran: 128, protoss: 129 };
export const launchSound = (race) => LAUNCH_SOUNDS[String(race || '').toLowerCase()] ?? LAUNCH_SOUNDS.terran;

export const frameAt = (second) => Math.ceil((Math.max(0, second) * 1000) / FRAME_MS);
export const secondAt = (frame) => (frame * FRAME_MS) / 1000;

function clipUrl(replayId, { from, to, keep, view, focus, subject }) {
  const params = new URLSearchParams({
    from: String(from), to: String(to), keep: String(keep ?? to), v: CLIP_VERSION,
    x: String(Math.round(view.x)), y: String(Math.round(view.y)), w: String(Math.round(view.w)), h: String(Math.round(view.h)),
  });
  if (focus) ['x', 'y', 'w', 'h'].forEach((k) => params.set(`f${k}`, String(Math.round(focus[k]))));
  if (subject) params.set('subject', subject);
  return `/api/custom/games/${encodeURIComponent(replayId)}/clip?${params}`;
}

// prefetchClip leaves a clip in the browser's cache for fetchClip to find, and says whether it stays there. The server
// makes it behind the clips someone waits for, and not at all until it can make it for good.
export async function prefetchClip(replayId, what, signal) {
  const r = await fetch(clipUrl(replayId, what), { signal, headers: { 'X-Clip-Ahead': '1' } });
  if (!r.ok) return false;
  await r.arrayBuffer();
  return !String(r.headers.get('Cache-Control') || '').includes('no-store');
}

export async function fetchClip(replayId, what, signal) {
  const r = await fetch(clipUrl(replayId, what), { signal });
  if (!r.ok) throw new Error((await r.text()) || 'clip unavailable');
  return parseClip(await r.arrayBuffer());
}

// What is drawn is kept as the bytes it came in, a tenth of what it takes decoded, and only the frames last looked
// at stay decoded, across all clips.
const DECODED_FRAMES = 96;
const decoded = [];

class ClipFrames {
  constructor(view, offsets) {
    this.view = view;
    this.offsets = offsets;
    this.length = offsets.length;
    this.ready = new Map();
  }

  // at is what a frame draws, back to front, or undefined outside the clip.
  at(i) {
    if (!(i >= 0 && i < this.length)) return undefined;
    let draws = this.ready.get(i);
    if (draws) return draws;
    draws = decodeDraws(this.view, this.offsets[i]);
    this.ready.set(i, draws);
    decoded.push([this, i]);
    if (decoded.length > DECODED_FRAMES) {
      const [clip, oldest] = decoded.shift();
      clip.ready.delete(oldest);
    }
    return draws;
  }
}

function decodeDraws(v, at) {
  const draws = new Array(v.getUint16(at, true));
  let o = at + FRAME_HEAD_BYTES;
  for (let i = 0; i < draws.length; i += 1, o += DRAW_BYTES) {
    draws[i] = {
      image: v.getUint16(o, true),
      frame: v.getUint16(o + 2, true),
      x: v.getInt16(o + 4, true),
      y: v.getInt16(o + 6, true),
      flipped: (v.getUint8(o + 8) & 1) !== 0,
      modifier: v.getUint8(o + 9),
      modData: v.getUint8(o + 10),
      owner: v.getUint8(o + 11),
      unit: v.getUint16(o + 12, true),
      seen: v.getUint8(o + 14),
    };
  }
  return draws;
}

export function parseClip(buf) {
  const v = new DataView(buf);
  const magic = String.fromCharCode(v.getUint8(0), v.getUint8(1), v.getUint8(2), v.getUint8(3));
  if (magic !== 'CLP3') throw new Error('not a clip');
  const from = v.getUint32(4, true);
  const count = v.getUint16(8, true);
  let o = 12 + 16;
  const colors = [];
  for (let i = 0; i < 12; i += 1, o += 4) {
    const c = v.getUint32(o, true);
    colors.push([((c >> 16) & 255) / 255, ((c >> 8) & 255) / 255, (c & 255) / 255]);
  }
  const offsets = new Uint32Array(count);
  const actions = [];
  const images = new Set();
  for (let f = 0; f < count; f += 1) {
    offsets[f] = o;
    const n = v.getUint16(o, true);
    const [x0, y0, x1, y1] = [2, 4, 6, 8].map((d) => v.getInt16(o + d, true));
    actions.push(x1 > x0 && y1 > y0 ? { x: x0, y: y0, w: x1 - x0, h: y1 - y0 } : null);
    o += FRAME_HEAD_BYTES;
    for (let i = 0; i < n; i += 1, o += DRAW_BYTES) {
      images.add(v.getUint16(o, true));
      if (v.getUint8(o + 9) === WARP_MODIFIER) images.add(WARP_TEXTURE);
    }
  }
  const sounds = [];
  const soundCount = o + 4 <= buf.byteLength ? v.getUint32(o, true) : 0;
  o += 4;
  for (let i = 0; i < soundCount && o + 8 <= buf.byteLength; i += 1, o += 8) {
    const sound = { frame: v.getUint16(o, true), id: v.getUint16(o + 2, true), x: v.getInt16(o + 4, true), y: v.getInt16(o + 6, true) };
    sounds.push(sound.x === NO_PLACE ? { ...sound, id: launchSound(), launch: true } : sound);
  }
  const cues = parseCameraCues(v, o);
  const { end, ...camera } = cues;
  return { from, bytes: buf.byteLength, frames: new ClipFrames(v, offsets), actions, colors, images: [...images], sounds, ...camera, ...parseUnitTracks(v, end) };
}

const DOT_BYTES = 5;
// cssOf is a player's colour in the clip, for the page.
export const cssOf = (rgb) => (rgb ? `rgb(${Math.round(rgb[0] * 255)}, ${Math.round(rgb[1] * 255)}, ${Math.round(rgb[2] * 255)})` : '#e2e8f0');

export const STAT_BYTES = 16;
export const FOG_BYTES = 4;
export const CARGO_BYTES = 8;
export const WORK_BYTES = 16;
const NO_WORK = 0xffff;
const WORK_KINDS = ['', 'resources', 'build', 'train', 'research', 'upgrade'];
const WORK_NAME_KINDS = ['unit', 'tech', 'upgrade'];

// parseUnitTracks reads what follows the camera cues (internal/dashboard appendUnitTracks): the unit types
// seen up close, and every few frames the whole map for the minimap, the stats of the units in view and how
// the fog of war changed, what the units are busy with and what each player has selected. The
// samples stay views into the clip's bytes: a big game has thousands of units a sample.
export const SELECTION_CIRCLE = 561;

export function parseUnitTracks(v, at) {
  const out = { unitTypes: new Map(), tracks: [], workNames: new Map(), fog: [], selections: [], typeUpgrades: new Map(), upgrades: [], creep: null };
  let o = at;
  const has = (n) => o + n <= v.byteLength;
  if (!has(2)) return out;
  const typeCount = v.getUint16(o, true);
  o += 2;
  for (let i = 0; i < typeCount && has(13); i += 1) {
    const type = v.getUint16(o, true);
    const hp = v.getUint16(o + 2, true);
    const shields = v.getUint16(o + 4, true);
    const circle = SELECTION_CIRCLE + v.getUint8(o + 6);
    const circleY = v.getUint8(o + 7);
    const mainImage = v.getUint16(o + 8, true);
    const flags = v.getUint8(o + 10);
    const noKills = (flags & 1) !== 0;
    const noHp = (flags & 2) !== 0;
    const resource = flags & 4 ? 'minerals' : flags & 8 ? 'gas' : '';
    const healthBar = v.getUint8(o + 11);
    const len = v.getUint8(o + 12);
    o += 13;
    if (!has(len)) return out;
    const name = new TextDecoder().decode(new Uint8Array(v.buffer, v.byteOffset + o, len));
    o += len;
    out.unitTypes.set(type, { name, hp, shields, circle, circleY, mainImage, noKills, noHp, resource, healthBar });
  }
  if (!has(4)) return out;
  const count = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < count && has(6); i += 1) {
    const frame = v.getUint16(o, true);
    const dots = v.getUint16(o + 2, true);
    const stats = v.getUint16(o + 4, true);
    o += 6;
    if (!has(dots * DOT_BYTES + stats * STAT_BYTES)) return out;
    out.tracks.push({ frame, dots: new Uint8Array(v.buffer, v.byteOffset + o, dots * DOT_BYTES), stats: new DataView(v.buffer, v.byteOffset + o + dots * DOT_BYTES, stats * STAT_BYTES), cargo: null, work: null });
    o += dots * DOT_BYTES + stats * STAT_BYTES;
  }
  if (!has(4)) return out;
  const steps = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < steps && has(6); i += 1) {
    const frame = v.getUint16(o, true);
    const n = v.getUint32(o + 2, true);
    o += 6;
    if (!has(n * FOG_BYTES)) return out;
    out.fog.push({ frame, fog: new Uint8Array(v.buffer, v.byteOffset + o, n * FOG_BYTES) });
    o += n * FOG_BYTES;
  }
  for (const track of out.tracks) {
    if (!has(2)) break;
    const n = v.getUint16(o, true);
    o += 2;
    if (!has(n * CARGO_BYTES)) break;
    track.cargo = new DataView(v.buffer, v.byteOffset + o, n * CARGO_BYTES);
    o += n * CARGO_BYTES;
  }
  if (!has(2)) return out;
  const nameCount = v.getUint16(o, true);
  o += 2;
  for (let i = 0; i < nameCount && has(4); i += 1) {
    const kind = WORK_NAME_KINDS[v.getUint8(o)] || 'unit';
    const id = v.getUint16(o + 1, true);
    const len = v.getUint8(o + 3);
    o += 4;
    if (!has(len)) return out;
    out.workNames.set(`${kind}:${id}`, new TextDecoder().decode(new Uint8Array(v.buffer, v.byteOffset + o, len)));
    o += len;
  }
  for (const track of out.tracks) {
    if (!has(2)) break;
    const n = v.getUint16(o, true);
    o += 2;
    if (!has(n * WORK_BYTES)) break;
    track.work = new DataView(v.buffer, v.byteOffset + o, n * WORK_BYTES);
    o += n * WORK_BYTES;
  }
  if (out.tracks.some((t) => !t.work) || !has(4)) return out;
  const changes = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < changes && has(4); i += 1) {
    const frame = v.getUint16(o, true);
    const owner = v.getUint8(o + 2);
    const n = v.getUint8(o + 3);
    o += 4;
    if (!has(n * 2)) break;
    const units = [];
    for (let k = 0; k < n; k += 1) units.push(v.getUint16(o + k * 2, true));
    o += n * 2;
    out.selections.push({ frame, owner, units });
  }
  parseUpgrades(v, o, out);
  return out;
}

// parseUpgrades reads what upgrades matter to each unit type (typeUpgrades: levelled upgrade ids, weapons first,
// then armour and shields, and perks { kind, id }), and the players' upgrades as they change (upgrades: { frame,
// owner, kind, id, level }, those on frame 0 being what they already had).
function parseUpgrades(v, at, out) {
  let o = at;
  const has = (n) => o + n <= v.byteLength;
  const kindAt = (i) => (v.getUint8(i) ? 'research' : 'upgrade');
  if (!has(2)) return;
  const types = v.getUint16(o, true);
  o += 2;
  for (let i = 0; i < types && has(3); i += 1) {
    const type = v.getUint16(o, true);
    const n = v.getUint8(o + 2);
    o += 3;
    if (!has(n + 1)) return;
    const levelled = Array.from({ length: n }, (_, k) => v.getUint8(o + k));
    const m = v.getUint8(o + n);
    o += n + 1;
    if (!has(m * 2)) return;
    const perks = Array.from({ length: m }, (_, k) => ({ kind: kindAt(o + k * 2), id: v.getUint8(o + k * 2 + 1) }));
    o += m * 2;
    out.typeUpgrades.set(type, { levelled, perks });
  }
  if (!has(4)) return;
  const changes = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < changes && has(6); i += 1, o += 6) {
    out.upgrades.push({ frame: v.getUint16(o, true), owner: v.getUint8(o + 2), kind: kindAt(o + 3), id: v.getUint8(o + 4), level: v.getUint8(o + 5) });
  }
  parseCreep(v, o, out);
}

const CREEP_BYTES = 3;
const CREEP_WHOLE = 255;

// parseCreep reads the creep as it is drawn (internal/dashboard appendCreep): creep, { tilesW, tileset, steps }, each
// step { frame, tiles } what changed on a frame.
function parseCreep(v, at, out) {
  let o = at;
  const has = (n) => o + n <= v.byteLength;
  if (!has(3)) return;
  const tilesW = v.getUint16(o, true);
  const len = v.getUint8(o + 2);
  o += 3;
  if (!has(len + 4)) return;
  const tileset = new TextDecoder().decode(new Uint8Array(v.buffer, v.byteOffset + o, len));
  const count = v.getUint32(o + len, true);
  o += len + 4;
  const steps = [];
  for (let i = 0; i < count && has(6); i += 1) {
    const n = v.getUint32(o + 2, true);
    const frame = v.getUint16(o, true);
    o += 6;
    if (!has(n * CREEP_BYTES)) return;
    steps.push({ frame, tiles: new Uint8Array(v.buffer, v.byteOffset + o, n * CREEP_BYTES) });
    o += n * CREEP_BYTES;
  }
  out.creep = { tilesW, tileset, steps };
}

// creepAt is the creep on a clip's map at frame: rows, the runs of whole tiles { tx, ty, n }, and edges, the tiles
// around them { tx, ty, look }, look being the edge frame counted from 1.
export function creepAt(creep, frame) {
  if (!creep?.steps.length) return null;
  const on = creep.on && creep.on.frame <= frame ? creep.on : { looks: new Map(), step: 0, shown: null };
  creep.on = on;
  on.frame = frame;
  const from = on.step;
  for (; on.step < creep.steps.length && creep.steps[on.step].frame <= frame; on.step += 1) {
    const { tiles } = creep.steps[on.step];
    for (let i = 0; i < tiles.length; i += CREEP_BYTES) {
      const tile = tiles[i] | (tiles[i + 1] << 8);
      if (tiles[i + 2]) on.looks.set(tile, tiles[i + 2]);
      else on.looks.delete(tile);
    }
  }
  if (on.shown && on.step === from) return on.shown;
  const rows = [];
  const edges = [];
  for (const [tile, look] of [...on.looks].sort((a, b) => a[0] - b[0])) {
    const tx = tile % creep.tilesW;
    const ty = Math.floor(tile / creep.tilesW);
    const last = rows[rows.length - 1];
    if (look !== CREEP_WHOLE) edges.push({ tx, ty, look });
    else if (last && last.ty === ty && last.tx + last.n === tx) last.n += 1;
    else rows.push({ tx, ty, n: 1 });
  }
  on.shown = { rows, edges };
  return on.shown;
}

// upgradesOf is what the player in slot has at frame for a unit of type, as its panel shows it: levels
// ({ name, level }, level 0 included) and perks, the names of the ones they have.
export function upgradesOf(clip, type, slot, frame) {
  const wants = clip?.typeUpgrades?.get(type);
  if (!wants || slot >= 8) return { levels: [], perks: [] };
  const have = new Map();
  for (const u of clip.upgrades) {
    if (u.frame > frame) break;
    if (u.owner === slot) have.set(`${u.kind}:${u.id}`, u.level);
  }
  return {
    levels: wants.levelled.map((id) => ({ name: workName(clip.workNames, 'upgrade', id), level: have.get(`upgrade:${id}`) || 0 })),
    perks: wants.perks.filter((p) => have.get(`${p.kind}:${p.id}`)).map((p) => workName(clip.workNames, p.kind, p.id)),
  };
}

// selectedAt is what the player in slot has selected at frame (counted from the clip's first).
export function selectedAt(selections, slot, frame) {
  let units = [];
  for (const s of selections || []) {
    if (s.frame > frame) break;
    if (s.owner === slot) units = s.units;
  }
  return units;
}

// workOf is what a sample saw a unit busy with, or null: { kind, what, level, done, queue }. kind is resources
// (done is the amount left), build, train (queue holds the unit types after what), research or upgrade (what
// is a tech or an upgrade; level is the one being reached); done is otherwise how far along, 0 to 1.
export function workOf(track, unit) {
  const v = track?.work;
  if (!v || !unit) return null;
  for (let o = 0; o < v.byteLength; o += WORK_BYTES) {
    if (v.getUint16(o, true) !== unit) continue;
    const kind = WORK_KINDS[v.getUint8(o + 2)] || '';
    if (!kind) return null;
    const done = v.getUint16(o + 6, true);
    const queue = [];
    for (let q = 0; q < 4; q += 1) {
      const type = v.getUint16(o + 8 + q * 2, true);
      if (type !== NO_WORK) queue.push(type);
    }
    return { kind, level: v.getUint8(o + 3), what: v.getUint16(o + 4, true), done: kind === 'resources' ? done : done / 1000, queue };
  }
  return null;
}

// worksIn lists what each unit in a sample is busy with: { unit, kind, what, done } (done 0 to 1, or the amount left
// to gather for resources).
export function worksIn(track) {
  const v = track?.work;
  const out = [];
  for (let o = 0; v && o + WORK_BYTES <= v.byteLength; o += WORK_BYTES) {
    const kind = WORK_KINDS[v.getUint8(o + 2)] || '';
    if (!kind) continue;
    const done = v.getUint16(o + 6, true);
    out.push({ unit: v.getUint16(o, true), kind, what: v.getUint16(o + 4, true), done: kind === 'resources' ? done : done / 1000 });
  }
  return out;
}

// workName is the name the clip gives what a unit is busy with: a unit type, a tech or an upgrade by its kind.
export function workName(names, kind, id) {
  const space = kind === 'research' ? 'tech' : kind === 'upgrade' ? 'upgrade' : 'unit';
  return names?.get(`${space}:${id}`) || '';
}

// trackAt is the last sample at or before frame (counted from the clip's first).
export function trackAt(tracks, frame) {
  let lo = 0;
  let hi = (tracks?.length || 0) - 1;
  if (hi < 0 || tracks[0].frame > frame) return null;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (tracks[mid].frame <= frame) lo = mid;
    else hi = mid - 1;
  }
  return tracks[lo];
}

// forEachDot calls fn(tileX, tileY, width, height, owner) for each unit on a sample's minimap.
export function forEachDot(track, fn) {
  const d = track.dots;
  for (let o = 0; o < d.length; o += DOT_BYTES) fn(d[o], d[o + 1], d[o + 2], d[o + 3], d[o + 4]);
}

// statOf is what a sample knows of a unit (Draw unit, index + 1), or null when it was not in view.
export function statOf(track, unit) {
  const v = track?.stats;
  if (!v || !unit) return null;
  for (let o = 0; o < v.byteLength; o += STAT_BYTES) {
    if (v.getUint16(o, true) !== unit) continue;
    return {
      unit,
      type: v.getUint16(o + 2, true),
      owner: v.getUint8(o + 4),
      hp: v.getUint16(o + 6, true),
      shields: v.getUint16(o + 8, true),
      energy: v.getUint16(o + 10, true),
      maxEnergy: v.getUint16(o + 12, true),
      kills: v.getUint16(o + 14, true),
    };
  }
  return null;
}

// cargoOf is what a sample saw a unit carry (index + 1), in the order it was loaded: { type, hp, shields }.
export function cargoOf(track, unit) {
  const v = track?.cargo;
  const out = [];
  if (!v || !unit) return out;
  for (let o = 0; o < v.byteLength; o += CARGO_BYTES) {
    if (v.getUint16(o, true) === unit) out.push({ type: v.getUint16(o + 2, true), hp: v.getUint16(o + 4, true), shields: v.getUint16(o + 6, true) });
  }
  return out;
}

// parseCameraCues reads what follows a clip's sounds (internal/dashboard appendCameraCues): the players'
// commands and where they happened (looks), the shots per patch and second (heat), what died, and which
// player is in which slot. A clip without them has none.
export function parseCameraCues(v, at) {
  const out = { looks: [], heat: [], deaths: [], slots: new Map(), end: v.byteLength };
  let o = at;
  const has = (n) => o + n <= v.byteLength;
  if (!has(4)) return out;
  const lookCount = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < lookCount && has(14); i += 1, o += 14) {
    out.looks.push({
      frame: v.getUint16(o, true), owner: v.getUint8(o + 2), kind: v.getUint8(o + 3), group: v.getUint8(o + 4),
      x: v.getInt16(o + 6, true), y: v.getInt16(o + 8, true), sx: v.getInt16(o + 10, true), sy: v.getInt16(o + 12, true),
    });
  }
  if (!has(4)) return out;
  const heatCount = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < heatCount && has(8); i += 1, o += 8) {
    out.heat.push({ frame: v.getUint16(o, true), x: v.getInt16(o + 2, true), y: v.getInt16(o + 4, true), shots: v.getUint16(o + 6, true) });
  }
  if (!has(4)) return out;
  const deathCount = v.getUint32(o, true);
  o += 4;
  for (let i = 0; i < deathCount && has(14); i += 1, o += 14) {
    out.deaths.push({ frame: v.getUint16(o, true), owner: v.getUint8(o + 2), killer: v.getInt8(o + 3), x: v.getInt16(o + 4, true), y: v.getInt16(o + 6, true), value: v.getUint16(o + 8, true), type: v.getUint16(o + 10, true), killerType: v.getUint16(o + 12, true) });
  }
  if (!has(1)) return out;
  const players = v.getUint8(o);
  o += 1;
  for (let i = 0; i < players && has(9); i += 1, o += 9) {
    out.slots.set(Number(v.getBigInt64(o + 1, true)), v.getUint8(o));
  }
  out.end = o;
  return out;
}

// The image whose frames fill a Protoss building's outline while it finishes warping in.
export const WARP_TEXTURE = 210;
const WARP_MODIFIER = 12;

// How much white the game lays over a building that just warped in, at each step of the flash's fade (from
// FLASH_FROM): what the game's own table for it (ofire.pcx) adds over black.
const FLASH_FROM = 48;
const FLASH = [0.96, 0.81, 0.65, 0.56, 0.48, 0.42, 0.37, 0.33, 0.29, 0.25, 0.21, 0.17, 0.13, 0.08, 0.04, 0.01];
export const flashAt = (step) => FLASH[Math.max(0, step - FLASH_FROM)] ?? 0;

// Modes the clip shader knows; see drawMode.
export const MODE = { NORMAL: 0, SHADOW: 1, CLOAK: 2, HALLUCINATION: 3, FLASH: 4, WARP: 5, SELECTION: 6, FOG: 7, SOLID: 8, SKIP: -1 };

// drawMode maps images.dat's draw functions to the shader's modes. Selection circles and health bars are
// the interface's, not the game's. A remapped image (fire, Dark Swarm, Irradiate, Glave Wurm hits) has its
// colours painted into its HD art, so it is drawn as it is.
export function drawMode(modifier) {
  switch (modifier) {
    case 2: case 3: case 4: case 5: case 6: case 7: return MODE.CLOAK;
    case 17: return MODE.FLASH;
    case 10: return MODE.SHADOW;
    case 11: case 13: return MODE.SKIP;
    case WARP_MODIFIER: return MODE.WARP;
    case 16: return MODE.HALLUCINATION;
    default: return MODE.NORMAL;
  }
}

// Events that are something happening: fights, drops, runbys, building rushes, the insights. A base going up, a max out, an
// upgrade or a marker in time reads as well from one still picture.
const CLIP_TYPES = new Set([
  'attack', 'worker_kills', 'zergling_rush', 'drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop',
  'recall', 'nuke', 'nydus_attack', 'muta_arrival', 'hydra_bust', 'vulture_runby', 'zergling_runby', 'hold_lurkers',
  'undetected_cloak', 'undefended_air_harass', 'overlord_hunt', 'elevator', 'eraser', 'defilers_irradiated',
  'nydus_denied', 'lurker_contain', 'maelstrom', 'overrun',
  'worker_stolen', 'muta_flock', 'scourged_corsairs', 'scourged_vessels', 'irradiates',
  'broodlings', 'mine_blast', 'muta_faceoff', 'cannon_rush', 'bunker_rush',
]);

const DROP_TYPES = new Set(['drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop']);

// isFightEvent is an event where armies clash or a base is hit: the ones worth a clip.
export const isFightEvent = (event) => CLIP_TYPES.has(event?.type);

const LEAD_SECONDS = 2;
// A drop's event starts at its first unload; its transports fly in for a few seconds before.
const DROP_LEAD_SECONDS = 6;
const UNLOAD_SECONDS = 4;
const UNLOAD_BOX = 320;
const FOCUS_BOX = 768;
const LONGEST_LEAD_SECONDS = 12;
const AFTER_SECONDS = 3;
const RUN_ON_SECONDS = 15;
const LONGEST_SECONDS = 60;

// A moment with no length of its own (a base going up, a unit coming out, a player leaving) plays this long
// around it, as seconds before and after. An expansion's show is its building going up: its second is rounded
// down, so three leave it at least two on screen, one of them clear of a reel's transition.
const MOMENT_AROUND = { expansion: [1, 3], leave_game: [6, 2], player_dropped: [6, 2], mass_disconnect: [6, 2], player_stopped_playing: [6, 2] };
const MOMENT_DEFAULT = [4, 4];

// How some kinds open and close where the defaults do not suit them. lead is the seconds before the event
// the clip opens; atStart opens on the event's own first second rather than near its peak, for an event whose
// start is the show (a runby slipping past, a Shuttle's first trip); endAfter closes the clip that many
// seconds after the event's own end (endBy 'end') or after its killing stops (endBy 'action'), for an event
// that runs on into something else.
const CLIP_TIMING = {
  zergling_runby: { lead: 8, atStart: true },
  elevator: { lead: 4, atStart: true },
  hold_lurkers: { lead: 5 },
  muta_arrival: { least: 5, endAfter: 2, endBy: 'action' },
  muta_flock: { lead: 6, least: 5, endAfter: 3, endBy: 'action' },
  undetected_cloak: { lead: 15, endAfter: 4, endBy: 'action' },
  broodlings: { endAfter: 3, endBy: 'end' },
};

// clipWindow is the frames an event's clip covers, or null for an event with no place on the map: a fight from
// a little before it starts to as long as it lasts, keep being where the clip may stop once the fighting does;
// any other event a few seconds around its moment, or engine.clip_seconds when it says.
export function clipWindow(event) {
  const engine = event?.engine;
  if (!engine?.region) return null;
  if (Array.isArray(engine.clip_seconds)) {
    const [from, to] = engine.clip_seconds;
    return { from: frameAt(from), to: frameAt(to), keep: frameAt(to) };
  }
  if (!CLIP_TYPES.has(event.type)) {
    const [before, after] = MOMENT_AROUND[event.type] || MOMENT_DEFAULT;
    const at = Number(event.second) || 0;
    const from = Math.max(0, at - before);
    return { from: frameAt(from), to: frameAt(at + after), keep: frameAt(at + after) };
  }
  const timing = CLIP_TIMING[event.type] || {};
  const second = Number(event.second) || 0;
  const moment = Number(engine.snapshot_second ?? event.second) || 0;
  const start = timing.atStart ? Math.min(second, moment) : Math.max(moment - LONGEST_LEAD_SECONDS, Math.min(second, moment));
  const lead = timing.lead ?? (DROP_TYPES.has(event.type) ? DROP_LEAD_SECONDS : LEAD_SECONDS);
  const leadUp = Number(engine.start_second) || Infinity;
  let from = Math.max(0, Math.min(leadUp, start - lead));
  // An event whose start is the show still plays to its peak (an elevator's last hop) when a minute allows,
  // giving up some of its lead for it.
  if (timing.atStart) from = Math.max(from, Math.min(start, moment + AFTER_SECONDS - LONGEST_SECONDS));
  if (timing.endAfter != null) {
    const end = timing.endBy === 'action'
      ? Math.max(moment + (timing.least || 0), Number(engine.action_end_second) || 0)
      : Math.max(moment, Number(engine.end_second) || 0, second + (Number(event.duration_seconds) || 0));
    const to = Math.min(from + LONGEST_SECONDS, end + timing.endAfter);
    return { from: frameAt(from), to: frameAt(to), keep: frameAt(to) };
  }
  const spanEnd = Math.max(moment + AFTER_SECONDS, Number(engine.end_second) || 0, Number(engine.action_end_second) || 0, second + (Number(event.duration_seconds) || 0));
  const to = Math.min(from + LONGEST_SECONDS, spanEnd + RUN_ON_SECONDS);
  return { from: frameAt(from), to: frameAt(to), keep: frameAt(Math.min(spanEnd, to)) };
}

// clipKey tells one event's clip from another's: its frames, then where it looks, as players' starts and other
// events at one moment share their frames.
export function clipKey(event) {
  const w = clipWindow(event);
  if (!w) return '';
  const { x, y } = event.engine.region;
  return [w.from, w.to, w.keep, x, y].join(',');
}

// clipSubject is the units an event's camera follows, as the clip request spells them: the actor's slot, the
// unit types it follows of theirs, and the unit IDs it follows whoever owns them. '' follows the fighting.
export function clipSubject(event) {
  const s = event?.engine?.subject;
  if (!s) return '';
  return `${s.slot}:${(s.types || []).join('.')}:${(s.units || []).join('.')}`;
}

// fightFocus is where the camera looks for the event's fight: around its point when it has one, as its region
// is a whole screen that can hold another fight nearby, and around its path too (an elevator's unloads, an
// Eraser's kills across a base), so its units count wherever along it they are.
export function fightFocus(event) {
  const engine = event?.engine;
  const point = engine?.point;
  if (!point) return engine?.region || null;
  let [x0, y0, x1, y1] = [point.x, point.y, point.x, point.y];
  for (const p of event.path || []) {
    x0 = Math.min(x0, p.x); y0 = Math.min(y0, p.y); x1 = Math.max(x1, p.x); y1 = Math.max(y1, p.y);
  }
  const x = Math.max(0, x0 - FOCUS_BOX / 2);
  const y = Math.max(0, y0 - FOCUS_BOX / 2);
  return { x, y, w: x1 + FOCUS_BOX / 2 - x, h: y1 + FOCUS_BOX / 2 - y };
}

// How the camera frames some kinds beyond following their units. spread frames, on each frame, where the
// units were over that many seconds either side, so a Shuttle's trips show both ends and the next one;
// closest is how near the camera comes, wider where the ground around the units matters (the mineral line an
// irradiated Vessel flies over, where Broodlings run).
const FRAMING = {
  elevator: { spread: 3, closest: 1280 },
  broodlings: { spread: 2, closest: 1280 },
  eraser: { closest: 1400 },
};

// The box around an expansion's building, in pixels: its minerals and workers fit in with it.
const SITE_BOX = 320;

// Events that are two armies fighting: the camera frames both, as the Auto-cam does (eventCamera.js), where the rest
// are about what one player's units do.
const BATTLES = new Set(['attack']);

// clipFraming is how the camera frames an event beyond following its units, or null: battle is both sides of a
// fight; hold is a box it keeps in
// view until a frame while a drop's transports or a recall arrive, around the drop point (only that box: an
// earlier fight elsewhere is not the drop) or the recall's landing (with the Arbiter flying in), or all along
// around the site of an expansion.
export function clipFraming(event) {
  const point = event?.engine?.point;
  const framing = { ...FRAMING[event?.type] };
  if (BATTLES.has(event?.type)) framing.battle = true;
  if (point && (DROP_TYPES.has(event.type) || event.type === 'recall')) {
    const half = UNLOAD_BOX / 2;
    framing.hold = {
      until: frameAt((Number(event.second) || 0) + UNLOAD_SECONDS),
      box: { x: point.x - half, y: point.y - half, w: UNLOAD_BOX, h: UNLOAD_BOX },
      only: DROP_TYPES.has(event.type),
    };
  }
  if (point && event.type === 'expansion') {
    const half = SITE_BOX / 2;
    framing.hold = { until: Infinity, box: { x: point.x - half, y: point.y - half, w: SITE_BOX, h: SITE_BOX }, only: true };
  }
  return Object.keys(framing).length ? framing : null;
}

const union = (a, b) => {
  if (!a) return b;
  if (!b) return a;
  const x = Math.min(a.x, b.x);
  const y = Math.min(a.y, b.y);
  return { x, y, w: Math.max(a.x + a.w, b.x + b.w) - x, h: Math.max(a.y + a.h, b.y + b.h) - y };
};

// framedActions is what the camera frames on each frame of a clip that starts at frame from: its actions
// spread and held as framing says. fall ({ from, to, box }, clip frames) is a town hall going down (clipShorten's
// fallOf): the camera is on it then, wherever the units it follows are.
export function framedActions(actions, from, framing, fall = null) {
  if (fall) return framedActions(actions, from, framing).map((a, i) => (i >= fall.from && i <= fall.to ? fall.box : a));
  if (!framing) return actions;
  let out = actions;
  const reach = Math.round(((framing.spread || 0) * 1000) / FRAME_MS);
  if (reach > 0) {
    out = actions.map((a, i) => {
      let box = a;
      for (let j = Math.max(0, i - reach); j <= Math.min(actions.length - 1, i + reach); j += 1) box = union(box, actions[j]);
      return box;
    });
  }
  const hold = framing.hold;
  if (hold) out = out.map((a, i) => (from + i > hold.until ? a : hold.only ? hold.box : union(a, hold.box)));
  return out;
}

// camerasBySecond is where a camera track looks at each whole second of a clip that starts at frame from.
export function camerasBySecond(cameras, from) {
  const out = new Map();
  for (let second = Math.ceil(secondAt(from)); ; second += 1) {
    const frame = frameAt(second) - from;
    if (frame >= cameras.length) return out;
    out.set(second, cameras[frame]);
  }
}

// captureView is the part of the map a clip records around the event's view: room for the camera to follow
// the fighting out of it.
export function captureView(view, width, height, factor = 2) {
  const w = Math.min(width, view.w * factor);
  const h = Math.min(height, view.h * factor);
  return {
    x: Math.max(0, Math.min(width - w, view.x + view.w / 2 - w / 2)),
    y: Math.max(0, Math.min(height - h, view.y + view.h / 2 - h / 2)),
    w,
    h,
  };
}

const CAMERA_PAD = 96;
const CAMERA_SECONDS = 0.8;
// The camera comes in on a fight up to about one and a half screens across, never closer than view allows.
const CLOSEST_CAMERA_W = 960;

// cameraTrack is where the camera looks on each frame: at the fighting (actions), framed with some room, and
// before it starts where it starts, never much further than view, which also sets its shape, never closer
// than closest wide, and inside capture, leaving titleRoom of the screen's height free above the fighting for
// a title. It eases there forwards and backwards in time so it neither lags behind nor jumps ahead.
export function cameraTrack(actions, view, capture, titleRoom = 0, closest = CLOSEST_CAMERA_W) {
  const aspect = view.w / view.h;
  const maxW = Math.min(view.w * 1.6, capture.w, capture.h * aspect);
  const minW = Math.min(maxW, view.w * 0.85, Math.max(closest, view.w * 0.4));
  const framing = (a) => {
    const w = Math.max(a.w + 2 * CAMERA_PAD, (a.h + 2 * CAMERA_PAD) * aspect);
    return { cx: a.x + a.w / 2, cy: a.y + a.h / 2, w: Math.min(maxW, Math.max(minW, w)) };
  };
  const first = actions.find(Boolean);
  let target = first ? framing(first) : { cx: view.x + view.w / 2, cy: view.y + view.h / 2, w: Math.min(Math.max(view.w, minW), maxW) };
  const raw = actions.map((a) => {
    if (a) target = framing(a);
    return { ...target };
  });
  const k = 1 - Math.exp(-FRAME_MS / 1000 / CAMERA_SECONDS);
  const ease = (from, to) => ({ cx: from.cx + (to.cx - from.cx) * k, cy: from.cy + (to.cy - from.cy) * k, w: from.w + (to.w - from.w) * k });
  for (let i = 1; i < raw.length; i += 1) raw[i] = ease(raw[i - 1], raw[i]);
  for (let i = raw.length - 2; i >= 0; i -= 1) raw[i] = ease(raw[i + 1], raw[i]);
  return raw.map(({ cx, cy, w }) => {
    const h = w / aspect;
    return {
      x: Math.max(capture.x, Math.min(capture.x + capture.w - w, cx - w / 2)),
      y: Math.max(capture.y, Math.min(capture.y + capture.h - h, cy - h / 2 - h * titleRoom)),
      w,
      h,
    };
  });
}

// The fastest units move a few map pixels a game frame; farther than this the same image is another sprite.
const MOST_STEP = 12;

// frameLinks pairs each draw of one frame with the same image of the same owner nearest to it in the next
// frame, so a sprite can glide between the two at the screen's own rate. -1 is a draw with no pair.
export function frameLinks(a, b) {
  const links = new Int32Array(a.length).fill(-1);
  const byKind = new Map();
  b.forEach((d, j) => {
    const kind = d.image * 256 + d.owner;
    if (!byKind.has(kind)) byKind.set(kind, []);
    byKind.get(kind).push(j);
  });
  const taken = new Uint8Array(b.length);
  a.forEach((d, i) => {
    const candidates = byKind.get(d.image * 256 + d.owner);
    if (!candidates) return;
    let best = -1;
    let bestGap = MOST_STEP * MOST_STEP + 1;
    for (const j of candidates) {
      if (taken[j]) continue;
      const gap = (b[j].x - d.x) ** 2 + (b[j].y - d.y) ** 2;
      if (gap < bestGap) {
        best = j;
        bestGap = gap;
      }
    }
    if (best >= 0) {
      taken[best] = 1;
      links[i] = best;
    }
  });
  return links;
}

export const lerpView = (a, b, k) => (b && k > 0 ? { x: a.x + (b.x - a.x) * k, y: a.y + (b.y - a.y) * k, w: a.w + (b.w - a.w) * k, h: a.h + (b.h - a.h) * k } : a);
