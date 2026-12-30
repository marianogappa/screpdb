import { MODE, STAT_BYTES, WARP_TEXTURE, creepAt, drawMode, flashAt, frameLinks, trackAt } from './hdClip.js';

const VERTEX = `#version 300 es
in vec2 a_pos;
in vec2 a_uv;
in vec3 a_tint;
in float a_mode;
uniform vec4 u_view;
out vec2 v_uv;
out vec3 v_tint;
flat out int v_mode;
void main() {
  vec2 p = (a_pos - u_view.xy) / u_view.zw;
  gl_Position = vec4(p.x * 2.0 - 1.0, 1.0 - p.y * 2.0, 0.0, 1.0);
  v_uv = a_uv;
  v_tint = a_tint;
  v_mode = int(a_mode + 0.5);
}`;

// Output is premultiplied. FLASH is white over the image's outline, as much as its tint says. WARP fills the outline
// with the warp texture, bound in the team colour's place, from where its tint says.
const FRAGMENT = `#version 300 es
precision mediump float;
uniform sampler2D u_diffuse;
uniform sampler2D u_team;
uniform bool u_hasTeam;
in vec2 v_uv;
in vec3 v_tint;
flat in int v_mode;
out vec4 o;
void main() {
  vec4 d = texture(u_diffuse, v_uv);
  float m = u_hasTeam ? texture(u_team, v_uv).r : 0.0;
  vec3 c = d.rgb * mix(vec3(1.0), v_tint, m);
  float a = d.a;
  if (v_mode == ${MODE.SHADOW}) { o = vec4(0.0, 0.0, 0.0, a * 0.5); return; }
  if (v_mode == ${MODE.CLOAK}) a *= 0.3;
  if (v_mode == ${MODE.HALLUCINATION}) c *= vec3(0.55, 0.75, 1.5);
  if (v_mode == ${MODE.WARP}) { o = vec4(texture(u_team, v_tint.xy).rgb * a, a); return; }
  if (v_mode == ${MODE.FLASH}) { o = vec4(v_tint.r * a); return; }
  if (v_mode == ${MODE.SELECTION}) { o = vec4(v_tint * a, a); return; }
  if (v_mode == ${MODE.FOG}) { o = vec4(0.0, 0.0, 0.0, d.r); return; }
  if (v_mode == ${MODE.SOLID}) { o = vec4(v_tint, 1.0); return; }
  o = vec4(c * a, a);
}`;

const FLOATS_PER_VERTEX = 8;
const NO_TINT = [1, 1, 1];
const SELECTION_TINT = [0.06, 0.9, 0.1];
export const CURSOR_MARKER = 445;
const BAR_EDGE = [0, 0, 0];
const BAR_EMPTY = [0.16, 0.16, 0.16];
const HP_HIGH = [0.13, 0.8, 0.13];
const HP_MID = [0.9, 0.8, 0.1];
const HP_LOW = [0.85, 0.12, 0.08];
const SHIELD_TINT = [0.25, 0.45, 0.95];
const ENERGY_TINT = [0.75, 0.3, 0.85];
const BAR_CELL = 3;
const BAR_HEIGHT = 5;

function compile(gl, type, src) {
  const s = gl.createShader(type);
  gl.shaderSource(s, src);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s));
  return s;
}

let drawable = null;

// canDrawClips is whether this browser has the WebGL 2 the clips are drawn with, found once.
export function canDrawClips() {
  if (drawable == null) {
    const gl = document.createElement('canvas').getContext('webgl2');
    drawable = Boolean(gl);
    gl?.getExtension('WEBGL_lose_context')?.loseContext();
  }
  return drawable;
}

// keep holds each drawn frame for the caller to copy out, as the video export does.
export function createRenderer(canvas, keep = false) {
  const gl = canvas.getContext('webgl2', { premultipliedAlpha: true, alpha: false, preserveDrawingBuffer: keep });
  if (!gl) return null;
  const prog = gl.createProgram();
  gl.attachShader(prog, compile(gl, gl.VERTEX_SHADER, VERTEX));
  gl.attachShader(prog, compile(gl, gl.FRAGMENT_SHADER, FRAGMENT));
  gl.linkProgram(prog);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(prog));
  gl.useProgram(prog);
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  const stride = FLOATS_PER_VERTEX * 4;
  [['a_pos', 2, 0], ['a_uv', 2, 2], ['a_tint', 3, 4], ['a_mode', 1, 7]].forEach(([name, size, offset]) => {
    const loc = gl.getAttribLocation(prog, name);
    gl.enableVertexAttribArray(loc);
    gl.vertexAttribPointer(loc, size, gl.FLOAT, false, stride, offset * 4);
  });
  gl.uniform1i(gl.getUniformLocation(prog, 'u_diffuse'), 0);
  gl.uniform1i(gl.getUniformLocation(prog, 'u_team'), 1);
  gl.enable(gl.BLEND);
  gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
  const solid = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, solid);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, 1, 1, 0, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array([255, 255, 255, 255]));
  return {
    gl,
    solid: { diffuse: solid },
    creepArt: new Map(),
    creepLoading: new Map(),
    uView: gl.getUniformLocation(prog, 'u_view'),
    uHasTeam: gl.getUniformLocation(prog, 'u_hasTeam'),
    verts: new Float32Array(FLOATS_PER_VERTEX * 6 * 1024),
  };
}

// tint is the whole quad's, or, with to, runs from its top left corner to its bottom right one.
function pushQuad(r, n, x0, y0, x1, y1, u0, v0, u1, v1, tint, mode, to = tint) {
  const need = (n + 1) * 6 * FLOATS_PER_VERTEX;
  if (need > r.verts.length) {
    const grown = new Float32Array(r.verts.length * 2);
    grown.set(r.verts);
    r.verts = grown;
  }
  let o = n * 6 * FLOATS_PER_VERTEX;
  const corner = (x, y, u, v) => {
    r.verts.set([x, y, u, v, (x === x1 ? to : tint)[0], (y === y1 ? to : tint)[1], tint[2], mode], o);
    o += FLOATS_PER_VERTEX;
  };
  corner(x0, y0, u0, v0); corner(x1, y0, u1, v0); corner(x0, y1, u0, v1);
  corner(x0, y1, u0, v1); corner(x1, y0, u1, v0); corner(x1, y1, u1, v1);
}

// warpFill is what a building warping in is drawn with: its own outline, and at each corner of its box where to read
// the warp texture's frame step, laid over the box from its top left corner as the game does.
export function warpFill(own, warp, step, f) {
  const from = warp.anim.frames[Math.min(step, warp.anim.frames.length - 1)];
  const { texW, texH } = warp.anim;
  const [u, v] = [from.x / 2 / texW, from.y / 2 / texH];
  return { tex: { diffuse: own.tex.diffuse, team: warp.tex.diffuse }, corners: [[u, v, 0], [u + f.w / 2 / texW, v + f.h / 2 / texH, 0]] };
}

function drawRuns(r, runs, n) {
  if (!n) return;
  const { gl } = r;
  gl.bufferData(gl.ARRAY_BUFFER, r.verts.subarray(0, n * 6 * FLOATS_PER_VERTEX), gl.STREAM_DRAW);
  for (const { tex, first, count } of runs) {
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, tex.diffuse);
    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, tex.team || tex.diffuse);
    gl.uniform1i(r.uHasTeam, tex.team ? 1 : 0);
    gl.drawArrays(gl.TRIANGLES, first * 6, count * 6);
  }
}

const hpTint = (share) => (share > 2 / 3 ? HP_HIGH : share > 1 / 3 ? HP_MID : HP_LOW);

// healthBars lays out the bars the game draws under a selected unit, in map pixels: shields, hit points, then
// energy, each a black box of cells 2 pixels wide, lit from the left as far as the unit has left.
export function healthBars(bars, cx, top) {
  const width = bars.width - ((bars.width - 1) % BAR_CELL);
  if (width < BAR_CELL + 1) return [];
  const cells = (width - 1) / BAR_CELL;
  const left = Math.round(cx - width / 2);
  const rows = [];
  if (bars.shields != null) rows.push([bars.shields, SHIELD_TINT]);
  rows.push([bars.hp, hpTint(bars.hp)]);
  if (bars.energy != null) rows.push([bars.energy, ENERGY_TINT]);
  const quads = [];
  rows.forEach(([share, tint], row) => {
    const y = Math.round(top) + row * (BAR_HEIGHT - 1);
    quads.push([left, y, left + width, y + BAR_HEIGHT, BAR_EDGE]);
    const lit = share > 0 ? Math.max(1, Math.round(share * cells)) : 0;
    for (let i = 0; i < cells; i += 1) {
      const x = left + 1 + i * BAR_CELL;
      quads.push([x, y + 1, x + BAR_CELL - 1, y + BAR_HEIGHT - 1, i < lit ? tint : BAR_EMPTY]);
    }
  });
  return quads;
}

function linksAt(clip, frameIndex) {
  if (clip.links?.at !== frameIndex) clip.links = { at: frameIndex, to: frameLinks(clip.frames.at(frameIndex) || [], clip.frames.at(frameIndex + 1) || []) };
  return clip.links.to;
}

// createFogTexture is where a player's fog of war goes on the GPU: a texel a map tile, sampled smoothly so
// the fog's edge fades over a tile as the game's does.
export function createFogTexture(r) {
  const { gl } = r;
  const tex = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, tex);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  return { diffuse: tex };
}

export function uploadFog(r, tex, fog) {
  const { gl } = r;
  gl.bindTexture(gl.TEXTURE_2D, tex.diffuse);
  gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, fog.tilesW, fog.tilesH, 0, gl.RED, gl.UNSIGNED_BYTE, fog.shade);
}

// drawFrame paints the terrain, the creep on it, then each image where the game puts it: the frame's offset from the centre
// of its grp box, at HD scale (4 per map pixel), sampled from the HD2 texture (half of HD). The game runs at
// 24 frames a second and screens at 60 or more, so between two frames each sprite glides part of the way
// to where it is next, by along, rather than standing for two or three screens and jumping.
// selections are the units circled: the reader's pick and what the watched player has selected. The game's
// selection circle for each is drawn just before the unit's own images, so the unit stands on it, and its
// health bars (bars, when given) over everything.
// markers are the game's click markers, { x, y, age } with age from 0 (just clicked) to 1 (gone), drawn
// over the fog as the game draws them over everything.
// fog, when given, is the fog of war of the players in its mask ({ state, mask, tex } from createFog and createFogTexture):
// the images the game does not show that player (out of sight, or cloaked and undetected) are left out, and
// the fog darkens the map over all.
export function drawFrame(r, clip, frameIndex, along, view, art, terrain, selections = [], fog = null, markers = []) {
  const { gl } = r;
  gl.viewport(0, 0, gl.canvas.width, gl.canvas.height);
  gl.clearColor(0.02, 0.03, 0.05, 1);
  gl.clear(gl.COLOR_BUFFER_BIT);
  gl.uniform4f(r.uView, view.x, view.y, view.w, view.h);
  let n = 0;
  const runs = [];
  const use = (tex) => {
    const last = runs[runs.length - 1];
    if (last?.tex === tex) last.count += 1;
    else runs.push({ tex, first: n, count: 1 });
  };
  if (terrain) {
    use(terrain.tex);
    pushQuad(r, n, terrain.x, terrain.y, terrain.x + terrain.w, terrain.y + terrain.h, 0, 0, 1, 1, NO_TINT, MODE.NORMAL);
    n += 1;
  }
  const creepArt = r.creepArt.get(clip.creep?.tileset);
  const creep = creepArt && creepAt(clip.creep, frameIndex);
  for (const q of creep ? creepQuads(creep, creepArt, view) : []) {
    use(q.edge ? creepArt.edges.tex : creepArt.ground.tex);
    pushQuad(r, n, q.x0, q.y0, q.x1, q.y1, q.u0, q.v0, q.u1, q.v1, NO_TINT, MODE.NORMAL);
    n += 1;
  }
  const draws = clip.frames.at(frameIndex) || [];
  const next = along > 0 ? clip.frames.at(frameIndex + 1) : null;
  const links = next ? linksAt(clip, frameIndex) : null;
  const at = (i) => {
    const d = draws[i];
    const to = links && links[i] >= 0 ? next[links[i]] : null;
    return to ? [d.x + (to.x - d.x) * along, d.y + (to.y - d.y) * along] : [d.x, d.y];
  };
  const circles = new Map();
  for (const sel of selections || []) {
    const circle = art.get(sel.circle);
    if (!circle || circles.has(sel.unit)) continue;
    const before = draws.findIndex((d) => d.unit === sel.unit);
    if (before < 0) continue;
    const on = draws.findIndex((d) => d.unit === sel.unit && d.image === sel.mainImage);
    circles.set(before, { sel, circle, on: on >= 0 ? on : before });
  }
  const bars = [];
  for (let i = 0; i < draws.length; i += 1) {
    const ring = circles.get(i);
    const c = ring?.circle.anim.frames[0];
    if (c) {
      const [cx, cy] = at(ring.on);
      const { grpW, grpH, texW, texH } = ring.circle.anim;
      const left = cx + (c.xOff - grpW / 2) / 4;
      const top = cy + ring.sel.circleY + (c.yOff - grpH / 2) / 4;
      use(ring.circle.tex);
      pushQuad(r, n, left, top, left + c.w / 4, top + c.h / 4, c.x / 2 / texW, c.y / 2 / texH, (c.x + c.w) / 2 / texW, (c.y + c.h) / 2 / texH, SELECTION_TINT, MODE.SELECTION);
      n += 1;
      if (ring.sel.bars) bars.push(...healthBars(ring.sel.bars, cx, top + c.h / 4));
    }
    const d = draws[i];
    if (fog && d.owner < 8 && !(d.seen & fog.mask)) continue;
    const mode = drawMode(d.modifier);
    const a = art.get(d.image);
    const f = a?.anim.frames[d.frame];
    if (mode === MODE.SKIP || !f) continue;
    const { grpW, grpH, texW, texH } = a.anim;
    const [x, y] = at(i);
    const left = d.flipped ? x + (grpW / 2 - f.xOff - f.w) / 4 : x + (f.xOff - grpW / 2) / 4;
    const top = y + (f.yOff - grpH / 2) / 4;
    if (left > view.x + view.w || top > view.y + view.h || left + f.w / 4 < view.x || top + f.h / 4 < view.y) continue;
    const fill = mode === MODE.WARP && art.has(WARP_TEXTURE) ? warpFill(a, art.get(WARP_TEXTURE), d.modData, f) : null;
    if (mode === MODE.WARP && !fill) continue;
    use(fill ? fill.tex : a.tex);
    let u0 = f.x / 2 / texW;
    let u1 = (f.x + f.w) / 2 / texW;
    if (d.flipped) [u0, u1] = [u1, u0];
    let tint = d.owner < 12 ? clip.colors[d.owner] : NO_TINT;
    if (mode === MODE.FLASH) tint = [flashAt(d.modData), 0, 0];
    if (fill) [tint] = fill.corners;
    pushQuad(r, n, left, top, left + f.w / 4, top + f.h / 4, u0, f.y / 2 / texH, u1, (f.y + f.h) / 2 / texH, tint, mode, fill ? fill.corners[1] : tint);
    n += 1;
  }
  if (fog) {
    use(fog.tex);
    pushQuad(r, n, 0, 0, fog.state.tilesW * 32, fog.state.tilesH * 32, 0, 0, 1, 1, NO_TINT, MODE.FOG);
    n += 1;
  }
  const marker = markers?.length ? art.get(CURSOR_MARKER) : null;
  for (const m of marker ? markers : []) {
    const frames = marker.anim.frames;
    const f = frames[Math.min(frames.length - 1, Math.floor(m.age * frames.length))];
    if (!f) continue;
    const { grpW, grpH, texW, texH } = marker.anim;
    const left = m.x + (f.xOff - grpW / 2) / 4;
    const top = m.y + (f.yOff - grpH / 2) / 4;
    use(marker.tex);
    pushQuad(r, n, left, top, left + f.w / 4, top + f.h / 4, f.x / 2 / texW, f.y / 2 / texH, (f.x + f.w) / 2 / texW, (f.y + f.h) / 2 / texH, NO_TINT, MODE.NORMAL);
    n += 1;
  }
  for (const [x0, y0, x1, y1, tint] of bars) {
    use(r.solid);
    pushQuad(r, n, x0, y0, x1, y1, 0, 0, 1, 1, tint, MODE.SOLID);
    n += 1;
  }
  drawRuns(r, runs, n);
}

// unitBoxes are the boxes, in map pixels, that the images of each unit cover on a frame: what a click can hit.
// Shadows and the interface are left out.
export function unitBoxes(clip, frameIndex, art) {
  const boxes = new Map();
  const spells = spellsIn(trackAt(clip?.tracks, frameIndex));
  for (const d of clip?.frames.at(frameIndex) || []) {
    if (!d.unit || spells.has(d.unit)) continue;
    const mode = drawMode(d.modifier);
    const a = art.get(d.image);
    const f = a?.anim.frames[d.frame];
    if (mode === MODE.SKIP || mode === MODE.SHADOW || !f || !f.w || !f.h) continue;
    const { grpW, grpH } = a.anim;
    const x0 = d.flipped ? d.x + (grpW / 2 - f.xOff - f.w) / 4 : d.x + (f.xOff - grpW / 2) / 4;
    const y0 = d.y + (f.yOff - grpH / 2) / 4;
    const box = boxes.get(d.unit);
    const x1 = x0 + f.w / 4;
    const y1 = y0 + f.h / 4;
    if (box) {
      box.x0 = Math.min(box.x0, x0); box.y0 = Math.min(box.y0, y0);
      box.x1 = Math.max(box.x1, x1); box.y1 = Math.max(box.y1, y1);
    } else {
      boxes.set(d.unit, { x0, y0, x1, y1, cx: d.x, cy: d.y, seen: d.seen });
    }
  }
  return boxes;
}

// The game cannot select these: spells and missiles that are units only to the engine.
const SPELL_TYPES = new Set([14, 33, 73, 85, 101, 105, 202]);

function spellsIn(track) {
  const out = new Set();
  const v = track?.stats;
  for (let o = 0; v && o + STAT_BYTES <= v.byteLength; o += STAT_BYTES) {
    if (SPELL_TYPES.has(v.getUint16(o + 2, true))) out.add(v.getUint16(o, true));
  }
  return out;
}

// pickUnit is the unit a click at map point (x, y) means: of the units whose images cover it, the one whose
// centre is nearest; 0 for none.
export function pickUnit(boxes, x, y) {
  let best = 0;
  let nearest = Infinity;
  for (const [unit, b] of boxes) {
    if (x < b.x0 || x > b.x1 || y < b.y0 || y > b.y1) continue;
    const d = Math.hypot(x - b.cx, y - b.cy);
    if (d < nearest) {
      nearest = d;
      best = unit;
    }
  }
  return best;
}

const TILE = 32;

const loadImage = (url) => new Promise((resolve) => {
  const img = new Image();
  img.onload = () => resolve(img);
  img.onerror = () => resolve(null);
  img.src = url;
});

const CREEP_TRIES = 3;

// loadCreepArt readies the art of a clip's creep on the GPU, once per tileset: the ground texture, repeating, and
// the strip of edge frames.
export function loadCreepArt(r, creep) {
  if (!creep?.steps.length || !creep.tileset) return Promise.resolve();
  if (!r.creepLoading.has(creep.tileset)) {
    r.creepLoading.set(creep.tileset, (async () => {
      const load = async (kind, wrap) => {
        let img = null;
        for (let i = 0; i < CREEP_TRIES && !img; i += 1) img = await loadImage(`/api/custom/game-assets/creep?tileset=${encodeURIComponent(creep.tileset)}&kind=${kind}`);
        if (!img) return null;
        const { gl } = r;
        const tex = gl.createTexture();
        gl.bindTexture(gl.TEXTURE_2D, tex);
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
        const repeats = wrap === gl.REPEAT;
        if (repeats) gl.generateMipmap(gl.TEXTURE_2D);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, repeats ? gl.LINEAR_MIPMAP_LINEAR : gl.LINEAR);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, wrap);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, wrap);
        return { tex: { diffuse: tex }, w: img.width, h: img.height };
      };
      const [ground, edges] = await Promise.all([load('texture', r.gl.REPEAT), load('edges', r.gl.CLAMP_TO_EDGE)]);
      if (ground) r.creepArt.set(creep.tileset, { ground, edges });
    })());
  }
  return r.creepLoading.get(creep.tileset);
}

// creepQuads lays out the creep in view at a frame, { edge, x0, y0, x1, y1, u0, v0, u1, v1 }: the tileset's creep
// over every tile that has it, and the game's edge frames around them, read half a texel in so no frame shows a
// line of the next.
export function creepQuads(shown, art, view) {
  const inView = (tx, ty, n) => (tx + n) * TILE > view.x && tx * TILE < view.x + view.w && (ty + 1) * TILE > view.y && ty * TILE < view.y + view.h;
  const quads = [];
  const { ground, edges } = art;
  const cells = ground.w / TILE;
  for (const { tx, ty, n } of shown.rows) {
    if (!inView(tx, ty, n)) continue;
    const [u, v] = [(tx % cells) / cells, (ty % cells) / cells];
    quads.push({ edge: false, x0: tx * TILE, y0: ty * TILE, x1: (tx + n) * TILE, y1: (ty + 1) * TILE, u0: u, v0: v, u1: u + n / cells, v1: v + 1 / cells });
  }
  for (const { tx, ty, look } of edges ? shown.edges : []) {
    if (!inView(tx, ty, 1)) continue;
    const x = (look - 1) * TILE;
    quads.push({ edge: true, x0: tx * TILE, y0: ty * TILE, x1: (tx + 1) * TILE, y1: (ty + 1) * TILE, u0: (x + 0.5) / edges.w, v0: 0.5 / edges.h, u1: (x + TILE - 0.5) / edges.w, v1: (TILE - 0.5) / edges.h });
  }
  return quads;
}

export async function loadTerrain(gl, crop) {
  if (!crop) return null;
  try {
    const r = await fetch(crop.url);
    if (!r.ok) return null;
    // An image element would be decoded as it goes to the GPU, holding the page still for a third of a second.
    const picture = await createImageBitmap(await r.blob(), { premultiplyAlpha: 'none' });
    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, picture);
    picture.close();
    // Zoomed out, the camera samples the ground far apart; without smaller copies that is slow and shimmers.
    gl.generateMipmap(gl.TEXTURE_2D);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    return { ...crop, tex: { diffuse: tex, team: null } };
  } catch {
    return null;
  }
}

