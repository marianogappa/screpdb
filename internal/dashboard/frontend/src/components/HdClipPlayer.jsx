import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { fetchAnim, uploadAnim } from '../lib/hdArt';
import { FRAME_MS, MODE, drawMode, fetchClip } from '../lib/hdClip';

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
  const gl = canvas.getContext('webgl2', { premultipliedAlpha: true, alpha: false, preserveDrawingBuffer: true });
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

function flush(r, n, tex) {
  if (!n) return;
  const { gl } = r;
  gl.activeTexture(gl.TEXTURE0);
  gl.bindTexture(gl.TEXTURE_2D, tex.diffuse);
  gl.activeTexture(gl.TEXTURE1);
  gl.bindTexture(gl.TEXTURE_2D, tex.team || tex.diffuse);
  gl.uniform1i(r.uHasTeam, tex.team ? 1 : 0);
  gl.bufferData(gl.ARRAY_BUFFER, r.verts.subarray(0, n * 6 * FLOATS_PER_VERTEX), gl.STREAM_DRAW);
  gl.drawArrays(gl.TRIANGLES, 0, n * 6);
}

// drawFrame paints the terrain, then each image where the game puts it: the frame's offset from the centre
// of its grp box, at HD scale (4 per map pixel), sampled from the HD2 texture (half of HD).
function drawFrame(r, clip, frameIndex, view, art, terrain) {
  const { gl } = r;
  gl.viewport(0, 0, gl.canvas.width, gl.canvas.height);
  gl.clearColor(0.02, 0.03, 0.05, 1);
  gl.clear(gl.COLOR_BUFFER_BIT);
  gl.uniform4f(r.uView, view.x, view.y, view.w, view.h);
  if (terrain) {
    pushQuad(r, 0, terrain.x, terrain.y, terrain.x + terrain.w, terrain.y + terrain.h, 0, 0, 1, 1, NO_TINT, MODE.NORMAL);
    flush(r, 1, terrain.tex);
  }
  let n = 0;
  let current = null;
  for (const d of clip.frames[frameIndex] || []) {
    const mode = drawMode(d.modifier);
    const a = art.get(d.image);
    const f = a?.anim.frames[d.frame];
    if (mode === MODE.SKIP || !f) continue;
    if (current && current !== a.tex) {
      flush(r, n, current);
      n = 0;
    }
    current = a.tex;
    const { grpW, grpH, texW, texH } = a.anim;
    const left = d.flipped ? d.x + (grpW / 2 - f.xOff - f.w) / 4 : d.x + (f.xOff - grpW / 2) / 4;
    const top = d.y + (f.yOff - grpH / 2) / 4;
    let u0 = f.x / 2 / texW;
    let u1 = (f.x + f.w) / 2 / texW;
    if (d.flipped) [u0, u1] = [u1, u0];
    const tint = d.owner < 12 ? clip.colors[d.owner] : NO_TINT;
    pushQuad(r, n, left, top, left + f.w / 4, top + f.h / 4, u0, f.y / 2 / texH, u1, (f.y + f.h) / 2 / texH, tint, mode);
    n += 1;
  }
  if (current) flush(r, n, current);
}

function loadTerrain(gl, crop) {
  return new Promise((resolve) => {
    if (!crop) { resolve(null); return; }
    const img = new Image();
    img.onload = () => {
      const tex = gl.createTexture();
      gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      resolve({ ...crop, tex: { diffuse: tex, team: null } });
    };
    img.onerror = () => resolve(null);
    img.src = crop.url;
  });
}

// HdClipPlayer plays the game in view from frame `from` to `to` with the game's own HD art, over the part of
// the whole-map box (GameMap children) that view covers. terrain is a map-crop image ({url, x, y, w, h}).
export default function HdClipPlayer({ replayId, from, to, view, mapWidth, mapHeight, terrain }) {
  const t = useT();
  const canvasRef = useRef(null);
  const state = useRef({ frame: 0, playing: true, last: 0 });
  const [ready, setReady] = useState(false);
  const [failed, setFailed] = useState(false);
  const [frame, setFrame] = useState(0);
  const [playing, setPlaying] = useState(true);
  const [frameCount, setFrameCount] = useState(0);
  const drawRef = useRef(null);
  const terrainRef = useRef(terrain);
  terrainRef.current = terrain;
  const viewKey = `${view.x},${view.y},${view.w},${view.h}`;
  const terrainUrl = terrain?.url || '';

  useEffect(() => {
    const [vx, vy, vw, vh] = viewKey.split(',').map(Number);
    const clipView = { x: vx, y: vy, w: vw, h: vh };
    const canvas = canvasRef.current;
    if (!canvas) return undefined;
    let cancelled = false;
    let raf = 0;
    let renderer;
    try {
      renderer = createRenderer(canvas);
    } catch {
      renderer = null;
    }
    if (!renderer) { setFailed(true); return undefined; }
    const resize = () => {
      const dpr = window.devicePixelRatio || 1;
      canvas.width = Math.max(1, Math.round(canvas.clientWidth * dpr));
      canvas.height = Math.max(1, Math.round(canvas.clientHeight * dpr));
      drawRef.current?.();
    };
    const ro = new ResizeObserver(resize);
    ro.observe(canvas);
    resize();
    (async () => {
      const clip = await fetchClip(replayId, { from, to, view: clipView });
      const art = new Map();
      const [ground] = await Promise.all([
        loadTerrain(renderer.gl, terrainRef.current),
        ...clip.images.map(async (id) => {
          const anim = await fetchAnim(id);
          if (anim && !cancelled) art.set(id, { anim, tex: uploadAnim(renderer.gl, anim) });
        }),
      ]);
      if (cancelled) return;
      setFrameCount(clip.frames.length);
      drawRef.current = () => drawFrame(renderer, clip, state.current.frame, clipView, art, ground);
      setReady(true);
      const tick = (now) => {
        const s = state.current;
        if (s.playing && now - s.last >= FRAME_MS) {
          s.last = s.last && now - s.last < FRAME_MS * 4 ? s.last + FRAME_MS : now;
          s.frame = (s.frame + 1) % clip.frames.length;
          setFrame(s.frame);
        }
        drawRef.current();
        raf = requestAnimationFrame(tick);
      };
      raf = requestAnimationFrame(tick);
    })().catch(() => { if (!cancelled) setFailed(true); });
    return () => {
      cancelled = true;
      cancelAnimationFrame(raf);
      ro.disconnect();
      renderer.gl.getExtension('WEBGL_lose_context')?.loseContext();
    };
  }, [replayId, from, to, viewKey, terrainUrl]);

  const togglePlaying = () => {
    state.current.playing = !state.current.playing;
    state.current.last = 0;
    setPlaying(state.current.playing);
  };
  const seek = (value) => {
    state.current.frame = value;
    setFrame(value);
    drawRef.current?.();
  };

  const box = {
    left: `${(view.x / mapWidth) * 100}%`,
    top: `${(view.y / mapHeight) * 100}%`,
    width: `${(view.w / mapWidth) * 100}%`,
    height: `${(view.h / mapHeight) * 100}%`,
  };
  return (
    <div className="hd-clip" style={box}>
      <canvas ref={canvasRef} className="hd-clip-canvas" />
      {!ready && !failed ? <div className="engine-loading" role="status" aria-label={t('snapshot.loading')} title={t('snapshot.loading')} /> : null}
      {ready ? (
        <div className="hd-clip-controls">
          <button type="button" className="hd-clip-toggle" onClick={togglePlaying} aria-label={t(playing ? 'clip.pause' : 'clip.play')}>
            {playing ? '❚❚' : '▶'}
          </button>
          <input
            type="range"
            min={0}
            max={Math.max(0, frameCount - 1)}
            value={frame}
            aria-label={t('clip.seek')}
            onChange={(e) => seek(Number(e.target.value))}
          />
        </div>
      ) : null}
    </div>
  );
}
