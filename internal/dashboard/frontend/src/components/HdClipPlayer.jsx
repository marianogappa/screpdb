import React, { useEffect, useRef, useState } from 'react';
import { fetchAnim, uploadAnim } from '../lib/hdArt';
import { FRAME_MS, MODE, cameraTrack, camerasBySecond, drawMode, fetchClip, frameLinks, lerpView, withHold } from '../lib/hdClip';
import { FREE_SECONDS } from '../lib/freeView';
import { loadSound, playSound, soundsBetween } from '../lib/hdSound';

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

function createRenderer(canvas) {
  const gl = canvas.getContext('webgl2', { premultipliedAlpha: true, alpha: false });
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
function drawFrame(r, clip, frameIndex, along, view, art, terrain) {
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

function loadTerrain(gl, crop, creep) {
  return new Promise((resolve) => {
    if (!crop) { resolve(null); return; }
    const img = new Image();
    img.onload = async () => {
      const ground = await withCreep(img, crop, creep).catch(() => img);
      const tex = gl.createTexture();
      gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, ground);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      resolve({ ...crop, tex: { diffuse: tex, team: null } });
    };
    img.onerror = () => resolve(null);
    img.src = crop.url;
  });
}

// HdClipPlayer loops the game from window.from to window.to with the game's own HD art, or with loop off plays
// it once and holds the last frame. It records capture, a part of the map around view, and looks at view's
// shape of it, following the fighting when follow is set. view may change while it plays (the caller zooms
// out to fit a title, or the reader pans) without recording again.
// It stays invisible until it can play; onReady, onFrame and onFail tell the caller how it goes. By default it
// covers view in a whole-map box (GameMap children); style places it elsewhere.
// With streamUntil (a frame) it plays on past window.to, FREE_SECONDS at a time, loading each stretch while the
// one before plays, until that frame; onReady then says where each stretch starts.
// paused holds the frame on screen; unmuted, it plays the game's sounds as they happen. creep (a snapshot's)
// is painted on the terrain.
export default function HdClipPlayer({ replayId, window: span, view, capture, focus, hold, titleRoom = 0, terrain, creep = null, follow = true, loop = true, paused = false, muted = true, startFrame = 0, streamUntil = 0, mapWidth, mapHeight, style, onReady, onFrame, onCameras, onEnd, onFail }) {
  const canvasRef = useRef(null);
  const [ready, setReady] = useState(false);
  const callbacks = useRef({});
  callbacks.current = { onReady, onFrame, onCameras, onEnd, onFail };
  const terrainRef = useRef(terrain);
  terrainRef.current = terrain;
  const creepRef = useRef(creep);
  creepRef.current = creep;
  const pausedRef = useRef(paused);
  pausedRef.current = paused;
  const mutedRef = useRef(muted);
  mutedRef.current = muted;
  const reground = useRef(null);
  const startFrameRef = useRef(startFrame);
  const viewRef = useRef(view);
  const titleRoomRef = useRef(titleRoom);
  titleRoomRef.current = titleRoom;
  viewRef.current = view;
  const key = [span.from, span.to, span.keep, capture.x, capture.y, capture.w, capture.h, focus?.x ?? 0, focus?.y ?? 0, focus?.w ?? 0, focus?.h ?? 0, hold?.until ?? 0, hold?.box.x ?? 0, hold?.box.y ?? 0, hold?.box.w ?? 0, hold?.box.h ?? 0].map(Math.round).join(',');
  const viewKey = [view.x, view.y, view.w, view.h].map(Math.round).join(',');
  const redraw = useRef(null);
  const terrainUrl = terrain?.url || '';

  useEffect(() => {
    const [from, to, keep, cx, cy, cw, ch, fx, fy, fw, fh, holdUntil, hx, hy, hw, hh] = key.split(',').map(Number);
    const holding = hw > 0 ? { until: holdUntil, box: { x: hx, y: hy, w: hw, h: hh } } : null;
    const recorded = { x: cx, y: cy, w: cw, h: ch };
    const fightIn = fw > 0 && fh > 0 ? { x: fx, y: fy, w: fw, h: fh } : null;
    const canvas = canvasRef.current;
    if (!canvas) return undefined;
    setReady(false);
    let cancelled = false;
    let raf = 0;
    let renderer;
    try {
      renderer = createRenderer(canvas);
    } catch {
      renderer = null;
    }
    const fail = () => { if (!cancelled) callbacks.current.onFail?.(); };
    if (!renderer) { fail(); return undefined; }
    let draw = null;
    const resize = () => {
      const dpr = window.devicePixelRatio || 1;
      canvas.width = Math.max(1, Math.round(canvas.clientWidth * dpr));
      canvas.height = Math.max(1, Math.round(canvas.clientHeight * dpr));
      draw?.();
    };
    const ro = new ResizeObserver(resize);
    ro.observe(canvas);
    resize();
    const art = new Map();
    const loading = new Map();
    const loadArt = (id) => {
      if (!loading.has(id)) {
        loading.set(id, fetchAnim(id).then((anim) => {
          if (anim && !cancelled) art.set(id, { anim, tex: uploadAnim(renderer.gl, anim) });
        }));
      }
      return loading.get(id);
    };
    const loadClip = async (fromFrame, toFrame, keepFrame) => {
      const got = await fetchClip(replayId, { from: fromFrame, to: toFrame, keep: keepFrame, view: recorded, focus: fightIn });
      await Promise.all(got.images.map(loadArt));
      return got;
    };
    (async () => {
      const groundLoading = loadTerrain(renderer.gl, terrainRef.current, creepRef.current);
      let clip = await loadClip(from, to, keep);
      let ground = await groundLoading;
      reground.current = async () => {
        const next = await loadTerrain(renderer.gl, terrainRef.current, creepRef.current);
        if (cancelled || !next) return;
        ground = next;
        draw?.();
      };
      if (cancelled || !clip.frames.length) { if (!clip.frames.length) fail(); return; }
      const chunk = Math.round((FREE_SECONDS * 1000) / FRAME_MS);
      let upcoming = null;
      const loadUpcoming = () => {
        const end = clip.from + clip.frames.length - 1;
        if (!streamUntil || end >= streamUntil) return;
        const upTo = Math.min(streamUntil, end + chunk);
        loadClip(end, upTo, upTo).then((got) => { if (!cancelled && got.frames.length) upcoming = got; }).catch(() => {});
      };
      let cameras = null;
      let camerasFor = null;
      const cameraAt = (i) => {
        const shown = viewRef.current;
        if (!follow) return null;
        if (camerasFor !== shown) {
          cameras = cameraTrack(withHold(clip.actions, clip.from, holding), shown, recorded, titleRoomRef.current);
          camerasFor = shown;
          callbacks.current.onCameras?.(camerasBySecond(cameras, clip.from));
        }
        return cameras[i];
      };
      const startAt = startFrameRef.current - clip.from;
      let played = startAt > 0 && startAt < clip.frames.length ? startAt * FRAME_MS : 0;
      let frame = Math.floor(played / FRAME_MS);
      let along = 0;
      let lastNow = 0;
      let ended = false;
      const camera = () => {
        if (!follow) return viewRef.current;
        return lerpView(cameraAt(frame), along > 0 ? cameraAt(frame + 1) : null, along);
      };
      draw = () => drawFrame(renderer, clip, frame, along, camera(), art, ground);
      redraw.current = draw;
      const begin = () => callbacks.current.onReady?.({ from: clip.from, frames: clip.frames.length });
      // place finds the frame played ms into the clip: looping, moving on to the next stretch, or holding the
      // last frame while that stretch still loads.
      const place = () => {
        const count = clip.frames.length;
        const at = Math.floor(played / FRAME_MS);
        if (at < count) return at;
        if (loop) {
          played %= count * FRAME_MS;
          return Math.floor(played / FRAME_MS);
        }
        if (upcoming) {
          const repeated = Math.max(0, clip.from + count - upcoming.from);
          played -= (count - repeated) * FRAME_MS;
          clip = upcoming;
          upcoming = null;
          cameras = null;
          camerasFor = null;
          begin();
          loadUpcoming();
          return place();
        }
        played = (count - 1) * FRAME_MS;
        const last = clip.from + count - 1;
        if (!ended && (!streamUntil || last >= streamUntil)) {
          ended = true;
          callbacks.current.onEnd?.();
        }
        return count - 1;
      };
      draw();
      setReady(true);
      begin();
      loadUpcoming();
      let heardFrom = clip;
      const hear = (was) => {
        if (mutedRef.current || pausedRef.current) return;
        if (!clip.soundsLoading) {
          clip.soundsLoading = true;
          new Set(clip.sounds.map((x) => x.id)).forEach(loadSound);
        }
        const after = heardFrom === clip && frame >= was ? was : -1;
        heardFrom = clip;
        const shown = camera();
        soundsBetween(clip.sounds, after, frame).forEach((x) => playSound(x, shown));
      };
      const tick = (now) => {
        if (!pausedRef.current) played += lastNow ? Math.min(now - lastNow, 100) : 0;
        lastNow = now;
        const was = frame;
        frame = place();
        along = frame < clip.frames.length - 1 ? played / FRAME_MS - frame : 0;
        draw();
        if (frame !== was || heardFrom !== clip) hear(was);
        if (frame !== was) callbacks.current.onFrame?.(frame, clip.frames.length);
        if (!ended) raf = requestAnimationFrame(tick);
      };
      raf = requestAnimationFrame(tick);
    })().catch(fail);
    return () => {
      cancelled = true;
      cancelAnimationFrame(raf);
      ro.disconnect();
      renderer.gl.getExtension('WEBGL_lose_context')?.loseContext();
    };
  }, [replayId, key, terrainUrl, follow, loop, streamUntil]);
  useEffect(() => { redraw.current?.(); }, [viewKey]);
  const creepKey = creep?.bits || '';
  useEffect(() => { reground.current?.(); }, [creepKey]);

  const box = style || {
    left: `${(view.x / mapWidth) * 100}%`,
    top: `${(view.y / mapHeight) * 100}%`,
    width: `${(view.w / mapWidth) * 100}%`,
    height: `${(view.h / mapHeight) * 100}%`,
  };
  return (
    <div className={`hd-clip${ready ? '' : ' hd-clip--loading'}`} style={box} aria-hidden="true">
      <canvas ref={canvasRef} className="hd-clip-canvas" />
    </div>
  );
}
