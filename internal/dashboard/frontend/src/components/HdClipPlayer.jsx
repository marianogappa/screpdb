import React, { useEffect, useRef, useState } from 'react';
import { fetchAnim, uploadAnim } from '../lib/hdArt';
import { createRenderer, drawFrame, loadTerrain } from '../lib/hdRender';
import { FRAME_MS, cameraTrack, camerasBySecond, fetchClip, lerpView, withHold } from '../lib/hdClip';
import { FREE_SECONDS } from '../lib/freeView';
import { autoViews } from '../lib/autoCam';
import { loadSound, playSound, soundsBetween } from '../lib/hdSound';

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
export default function HdClipPlayer({ replayId, window: span, view, capture, focus, subject = '', hold, titleRoom = 0, terrain, creep = null, follow = true, autoCam = null, zoom = 1, loop = true, paused = false, muted = true, startFrame = 0, streamUntil = 0, mapWidth, mapHeight, style, onReady, onFrame, onCameras, onEnd, onFail }) {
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
  const autoCamRef = useRef(autoCam);
  autoCamRef.current = autoCam;
  const zoomRef = useRef(zoom);
  zoomRef.current = zoom;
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
      const got = await fetchClip(replayId, { from: fromFrame, to: toFrame, keep: keepFrame, view: recorded, focus: fightIn, subject });
      await Promise.all(got.images.map(loadArt));
      return got;
    };
    (async () => {
      const groundCreep = creepRef.current;
      const groundLoading = loadTerrain(renderer.gl, terrainRef.current, groundCreep);
      let clip = await loadClip(from, to, keep);
      let ground = await groundLoading;
      reground.current = async () => {
        const next = await loadTerrain(renderer.gl, terrainRef.current, creepRef.current);
        if (cancelled || !next) return;
        ground = next;
        draw?.();
      };
      // The creep of the moment played may arrive while the clip still loads, after the ground was laid
      // with the creep of the moment before (a later one, when the reader jumps back).
      if (creepRef.current !== groundCreep) reground.current();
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
      let centres = null;
      let centresFor = null;
      const autoCameraAt = (i) => {
        const cam = autoCamRef.current;
        if (centresFor !== cam || !centres) {
          centres = cam.centres(clip);
          centresFor = cam;
          cameras = null;
        }
        const shown = viewRef.current;
        const key = `${zoomRef.current},${shown.w},${shown.h}`;
        if (camerasFor !== key || !cameras) {
          cameras = autoViews(centres, shown.w / shown.h, zoomRef.current, mapWidth, mapHeight);
          camerasFor = key;
          callbacks.current.onCameras?.(camerasBySecond(cameras, clip.from));
        }
        return cameras[Math.min(i, cameras.length - 1)];
      };
      const cameraAt = (i) => {
        if (autoCamRef.current) return autoCameraAt(i);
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
        if (autoCamRef.current) return lerpView(cameraAt(frame), along > 0 ? cameraAt(frame + 1) : null, along);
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
          centres = null;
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
      let lastLook = null;
      const tick = (now) => {
        if (!pausedRef.current) played += lastNow ? Math.min(now - lastNow, 100) : 0;
        lastNow = now;
        const was = frame;
        frame = place();
        along = frame < clip.frames.length - 1 ? played / FRAME_MS - frame : 0;
        const shown = camera();
        const look = [clip, frame, along, shown.x, shown.y, shown.w, art.size, ground];
        // A paused clip whose picture would not change is not drawn again, leaving the GPU to anything else.
        if (!pausedRef.current || !lastLook || look.some((v, i) => v !== lastLook[i])) draw();
        lastLook = look;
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
  }, [replayId, key, subject, terrainUrl, follow, loop, streamUntil]);
  const autoKey = autoCam ? `${autoCam.pov}` : '';
  useEffect(() => { redraw.current?.(); }, [viewKey, autoKey, zoom]);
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
