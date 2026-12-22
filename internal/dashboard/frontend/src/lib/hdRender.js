import { MODE, drawMode, frameLinks } from './hdClip';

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

// Output is premultiplied: GLOW adds light without covering what is under it.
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
  if (v_mode == ${MODE.WARP}) { c = mix(c, vec3(0.3, 0.6, 1.0), 0.5); a *= 0.8; }
  if (v_mode == ${MODE.GLOW_BLUE} || v_mode == ${MODE.GLOW_GREEN}) {
    float l = max(c.r, max(c.g, c.b));
    vec3 hue = v_mode == ${MODE.GLOW_BLUE} ? vec3(0.45, 0.7, 1.0) : vec3(0.35, 1.0, 0.3);
    c = mix(hue * l, vec3(l), l * l);
    o = vec4(c * a, 0.0);
    return;
  }
  if (v_mode == ${MODE.GLOW}) { o = vec4(c * a, 0.0); return; }
  o = vec4(c * a, a);
}`;

const FLOATS_PER_VERTEX = 8;
const NO_TINT = [1, 1, 1];

function compile(gl, type, src) {
  const s = gl.createShader(type);
  gl.shaderSource(s, src);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s));
  return s;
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
  return {
    gl,
    uView: gl.getUniformLocation(prog, 'u_view'),
    uHasTeam: gl.getUniformLocation(prog, 'u_hasTeam'),
    verts: new Float32Array(FLOATS_PER_VERTEX * 6 * 1024),
  };
}

function pushQuad(r, n, x0, y0, x1, y1, u0, v0, u1, v1, tint, mode) {
  const need = (n + 1) * 6 * FLOATS_PER_VERTEX;
  if (need > r.verts.length) {
    const grown = new Float32Array(r.verts.length * 2);
    grown.set(r.verts);
    r.verts = grown;
  }
  let o = n * 6 * FLOATS_PER_VERTEX;
  const corner = (x, y, u, v) => {
    r.verts.set([x, y, u, v, tint[0], tint[1], tint[2], mode], o);
    o += FLOATS_PER_VERTEX;
  };
  corner(x0, y0, u0, v0); corner(x1, y0, u1, v0); corner(x0, y1, u0, v1);
  corner(x0, y1, u0, v1); corner(x1, y0, u1, v0); corner(x1, y1, u1, v1);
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

function linksAt(clip, frameIndex) {
  clip.links = clip.links || [];
  if (!clip.links[frameIndex]) clip.links[frameIndex] = frameLinks(clip.frames[frameIndex] || [], clip.frames[frameIndex + 1] || []);
  return clip.links[frameIndex];
}

// drawFrame paints the terrain, then each image where the game puts it: the frame's offset from the centre
// of its grp box, at HD scale (4 per map pixel), sampled from the HD2 texture (half of HD). The game runs at
// 24 frames a second and screens at 60 or more, so between two frames each sprite glides part of the way
// to where it is next, by along, rather than standing for two or three screens and jumping.
export function drawFrame(r, clip, frameIndex, along, view, art, terrain) {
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
  const draws = clip.frames[frameIndex] || [];
  const next = along > 0 ? clip.frames[frameIndex + 1] : null;
  const links = next ? linksAt(clip, frameIndex) : null;
  for (let i = 0; i < draws.length; i += 1) {
    const d = draws[i];
    const mode = drawMode(d.modifier, d.modData);
    const a = art.get(d.image);
    const f = a?.anim.frames[d.frame];
    if (mode === MODE.SKIP || !f) continue;
    const { grpW, grpH, texW, texH } = a.anim;
    const to = links && links[i] >= 0 ? next[links[i]] : null;
    const x = to ? d.x + (to.x - d.x) * along : d.x;
    const y = to ? d.y + (to.y - d.y) * along : d.y;
    const left = d.flipped ? x + (grpW / 2 - f.xOff - f.w) / 4 : x + (f.xOff - grpW / 2) / 4;
    const top = y + (f.yOff - grpH / 2) / 4;
    if (left > view.x + view.w || top > view.y + view.h || left + f.w / 4 < view.x || top + f.h / 4 < view.y) continue;
    use(a.tex);
    let u0 = f.x / 2 / texW;
    let u1 = (f.x + f.w) / 2 / texW;
    if (d.flipped) [u0, u1] = [u1, u0];
    const tint = d.owner < 12 ? clip.colors[d.owner] : NO_TINT;
    pushQuad(r, n, left, top, left + f.w / 4, top + f.h / 4, u0, f.y / 2 / texH, u1, (f.y + f.h) / 2 / texH, tint, mode);
    n += 1;
  }
  drawRuns(r, runs, n);
}

const TILE = 32;
const CREEP_TEXTURE = 128;

const loadImage = (url) => new Promise((resolve) => {
  const img = new Image();
  img.onload = () => resolve(img);
  img.onerror = () => resolve(null);
  img.src = url;
});

const creepBits = (creep) => {
  try {
    return Uint8Array.from(atob(creep.bits), (c) => c.charCodeAt(0));
  } catch {
    return null;
  }
};

// withCreep paints creep over the terrain crop the way the snapshot map does: the tileset's creep tiles on
// every tile with creep and the game's edge frames around them.
async function withCreep(img, crop, creep) {
  const bits = creep?.bits && creep.w && creep.tileset ? creepBits(creep) : null;
  if (!bits) return img;
  const base = `/api/custom/game-assets/creep?tileset=${encodeURIComponent(creep.tileset)}`;
  const [texture, edges] = await Promise.all([loadImage(`${base}&kind=texture`), loadImage(`${base}&kind=edges`)]);
  if (!texture) return img;
  const canvas = document.createElement('canvas');
  canvas.width = img.width;
  canvas.height = img.height;
  const g = canvas.getContext('2d');
  g.drawImage(img, 0, 0);
  const scale = img.width / crop.w;
  const fromX = Math.floor(crop.x / TILE);
  const fromY = Math.floor(crop.y / TILE);
  const toX = Math.min(creep.w, Math.ceil((crop.x + crop.w) / TILE));
  const toY = Math.ceil((crop.y + crop.h) / TILE);
  const at = (tx, ty) => [(tx * TILE - crop.x) * scale, (ty * TILE - crop.y) * scale, TILE * scale];
  for (let ty = fromY; ty < toY; ty += 1) {
    for (let tx = fromX; tx < toX; tx += 1) {
      const i = ty * creep.w + tx;
      if (!((bits[i >> 3] >> (i & 7)) & 1)) continue;
      const [x, y, size] = at(tx, ty);
      g.drawImage(texture, (tx * TILE) % CREEP_TEXTURE, (ty * TILE) % CREEP_TEXTURE, TILE, TILE, x, y, size, size);
    }
  }
  const list = edges ? creep.edges || [] : [];
  for (let i = 0; i + 2 < list.length; i += 3) {
    const [tx, ty, frame] = [list[i], list[i + 1], list[i + 2]];
    if (tx < fromX || tx >= toX || ty < fromY || ty >= toY) continue;
    const [x, y, size] = at(tx, ty);
    g.drawImage(edges, (frame - 1) * TILE, 0, TILE, TILE, x, y, size, size);
  }
  return canvas;
}

export function loadTerrain(gl, crop, creep) {
  return new Promise((resolve) => {
    if (!crop) { resolve(null); return; }
    const img = new Image();
    img.crossOrigin = 'anonymous';
    img.onload = async () => {
      const ground = await withCreep(img, crop, creep).catch(() => img);
      const tex = gl.createTexture();
      gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, ground);
      // Zoomed out, the camera samples the ground far apart; without smaller copies that is slow and shimmers.
      gl.generateMipmap(gl.TEXTURE_2D);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      resolve({ ...crop, tex: { diffuse: tex, team: null } });
    };
    img.onerror = () => resolve(null);
    img.src = crop.url;
  });
}

