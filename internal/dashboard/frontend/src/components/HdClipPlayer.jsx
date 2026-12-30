import React, { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { fetchAnim, uploadAnim } from '../lib/hdArt';
import { CURSOR_MARKER, createFogTexture, createRenderer, drawFrame, loadCreepArt, loadTerrain, pickUnit, unitBoxes, uploadFog } from '../lib/hdRender';
import { FRAME_MS, cameraTrack, camerasBySecond, cssOf, fetchClip, frameAt, launchSound, lerpView, prefetchClip, secondAt, selectedAt, statOf, trackAt } from '../lib/hdClip';
import { FREE_SECONDS, stretchFrom, stretchTo, stretchesAround } from '../lib/freeView';
import { LOOK, OBSERVER, autoViews } from '../lib/autoCam';

const MARKER_LIFE = Math.round(500 / FRAME_MS);
import { tollAt, tollIcon } from '../lib/clipOverlay';
import { fallOf, DIP_IN, heldView, shortJump, shortPlan } from '../lib/clipShorten';
import { createFog } from '../lib/hdFog';
import { LANDED_LATE, LANDED_SHOWN, calloutsAt, landedIn, unitPlace } from '../lib/unitCallouts';
import { eventActions } from '../lib/eventCamera';
import { openerSpot } from '../lib/openerCard';
import { createAirGroups } from '../lib/airGroups';
import { createBuildingCounts } from '../lib/buildingCounts';
import { NOTICE_SHOWN, createDepletions, launchesIn, noticeText } from '../lib/viewerNotices';
import { stoppedResearch } from '../lib/stoppedResearch';
import { NO_UNITS, unitsInBox, unitsLike } from '../lib/unitSelect';
import { calloutLabel, calloutIcon } from '../lib/calloutText';
import { useT } from '../lib/i18nContext';
import { loadSound, playSound, soundsBetween } from '../lib/hdSound';

// HdClipPlayer loops the game from window.from to window.to with the game's own HD art, or with loop off plays
// it once and holds the last frame. It records capture, a part of the map around view, and looks at view's
// shape of it, following the fighting when follow is set. view may change while it plays (the caller zooms
// out to fit a title, or the reader pans) without recording again.
// It stays invisible until it can play; onReady, onFrame and onFail tell the caller how it goes. By default it
// covers view in a whole-map box (GameMap children); style places it elsewhere.
// With streamUntil (a frame) it plays on past window.to, FREE_SECONDS at a time, loading each stretch while the
// one before plays, until that frame; onReady then says where each stretch starts, and onStall whether the picture is
// waiting for one.
// paused holds the frame on screen; unmuted, it plays the game's sounds as they happen.
// stage, a ref, is told what plays (clip, frame, camera) and how to pick the units under a point or a box, for a minimap
// and a unit panel beside it; the newest player that plays tells it, and shows how many air units a group has as
// it comes by. selected (units, index + 1) are ringed.
// overlay (clipOverlay's overlaySpec) counts the play's victims in a corner.
// short (the event) plays the event's short cut (clipShorten), dipping to black where it skips.
// look, when the box shows another place than the clip recorded (an outgoing clip while the next one loads),
// is the place it keeps looking at instead, in the box's shape: past what it recorded there is only black.
let players = 0;

const boxShaped = (place, box) => {
  if (!box?.w || !box?.h) return place;
  const h = (place.w * box.h) / box.w;
  return { x: place.x, y: place.y + (place.h - h) / 2, w: place.w, h };
};

const OPENER_MARGIN = 10;
const NO_PLAYERS = [];
// What names a unit sits over its art, this many map pixels up from its middle.
const OVER = new Set(['first', 'sighting']);
const OVER_UNIT = 34;
const CALLOUT_CLASS = { kills: 'kills', group: 'group', building: 'group', lost: 'tech hd-callout--stopped', cancelled: 'tech hd-callout--stopped' };
const COUNTED = new Set(['group', 'building']);
const STOPPED = new Set(['lost', 'cancelled']);
// What these say changes while they are up.
const UPDATED = new Set(['spire', 'hatching']);
// A skip asked for from more than this many seconds off is about another moment than the one playing.
const SKIP_AGREES = 1.5;
// While a streamed game plays, the stretches around it are loaded ahead, one at a time with a rest as long as
// each took, so jumping to what comes next finds the game there and the computer stays free.
const MOST_AHEAD = 10;
const AHEAD_REST_MS = 300;
const AHEAD_RETRY_MS = 5000;

const rest = (ms) => new Promise((resolve) => { setTimeout(resolve, ms); });

export default function HdClipPlayer({ replayId, window: span, view, capture, focus, subject = '', framing = null, titleRoom = 0, terrain, follow = true, autoCam = null, fogPlayers = null, zoom = 1, loop = true, paused = false, muted = true, startFrame = 0, streamUntil = 0, mapWidth, mapHeight, style, stage = null, selected = NO_UNITS, buildingCounts = null, cancelledResearch = null, maxedOut = null, gamePlayers = NO_PLAYERS, overlay = null, short = null, fade = false, look = null, opener = null, onReady, onFrame, onCameras, onEnd, onFail, onStall }) {
  const canvasRef = useRef(null);
  const overlayRef = useRef(null);
  const t = useT();
  const tRef = useRef(t);
  tRef.current = t;
  const dipRef = useRef(null);
  const openerRef = useRef(opener);
  openerRef.current = opener;
  const shortRef = useRef(short);
  shortRef.current = short;
  const overlaySpecRef = useRef(overlay);
  overlaySpecRef.current = overlay;
  const selectedRef = useRef(selected);
  selectedRef.current = selected;
  const buildingCountsRef = useRef(buildingCounts);
  buildingCountsRef.current = buildingCounts;
  const cancelledResearchRef = useRef(cancelledResearch);
  cancelledResearchRef.current = cancelledResearch;
  const maxedOutRef = useRef(maxedOut);
  maxedOutRef.current = maxedOut;
  const gamePlayersRef = useRef(gamePlayers);
  gamePlayersRef.current = gamePlayers;
  const stageRef = useRef(stage);
  stageRef.current = stage;
  const playerId = useRef(0);
  if (!playerId.current) {
    players += 1;
    playerId.current = players;
  }
  const [ready, setReady] = useState(false);
  const callbacks = useRef({});
  callbacks.current = { onReady, onFrame, onCameras, onEnd, onFail, onStall };
  const terrainRef = useRef(terrain);
  terrainRef.current = terrain;
  const pausedRef = useRef(paused);
  pausedRef.current = paused;
  const mutedRef = useRef(muted);
  mutedRef.current = muted;
  const startFrameRef = useRef(startFrame);
  const viewRef = useRef(view);
  const autoCamRef = useRef(autoCam);
  autoCamRef.current = autoCam;
  const fogPlayersRef = useRef(fogPlayers);
  fogPlayersRef.current = fogPlayers;
  const zoomRef = useRef(zoom);
  zoomRef.current = zoom;
  const titleRoomRef = useRef(titleRoom);
  titleRoomRef.current = titleRoom;
  viewRef.current = view;
  const lookRef = useRef(look);
  lookRef.current = look;
  const key = [span.from, span.to, span.keep, capture.x, capture.y, capture.w, capture.h, focus?.x ?? 0, focus?.y ?? 0, focus?.w ?? 0, focus?.h ?? 0].map(Math.round).join(',') + '|' + JSON.stringify(framing);
  const viewKey = [view.x, view.y, view.w, view.h].map(Math.round).join(',');
  const redraw = useRef(null);
  const terrainUrl = terrain?.url || '';

  useEffect(() => {
    const [spans, framingKey] = key.split('|');
    const [from, to, keep, cx, cy, cw, ch, fx, fy, fw, fh] = spans.split(',').map(Number);
    const framed = JSON.parse(framingKey);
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
    let stopAhead = null;
    let jumping = null;
    const leaving = new AbortController();
    const resize = () => {
      fitCanvas();
      draw?.();
    };
    // The art has two texels a map pixel: a canvas finer than that only costs the GPU, and the viewer's
    // frames arrive later for it.
    const fitCanvas = (mapW = viewRef.current?.w) => {
      const dpr = window.devicePixelRatio || 1;
      const scale = mapW > 0 && canvas.clientWidth > 0 ? Math.min(dpr, Math.max(1, (2 * mapW) / canvas.clientWidth)) : dpr;
      const w = Math.max(1, Math.round(canvas.clientWidth * scale));
      if (Math.abs(w - canvas.width) <= canvas.width * 0.08 && canvas.height > 1) return;
      canvas.width = w;
      canvas.height = Math.max(1, Math.round(canvas.clientHeight * scale));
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
    const loadClip = async (fromFrame, toFrame, keepFrame, signal = leaving.signal) => {
      const got = await fetchClip(replayId, { from: fromFrame, to: toFrame, keep: keepFrame, view: recorded, focus: fightIn, subject }, signal);
      await Promise.all([...got.images.map(loadArt), loadCreepArt(renderer, got.creep)]);
      return got;
    };
    (async () => {
      const groundLoading = loadTerrain(renderer.gl, terrainRef.current);
      let clip = await loadClip(from, to, keep);
      const ground = await groundLoading;
      if (cancelled || !clip.frames.length) { if (!clip.frames.length) fail(); return; }
      const chunk = Math.round((FREE_SECONDS * 1000) / FRAME_MS);
      let upcoming = null;
      const loadUpcoming = () => {
        const after = clip;
        const end = clip.from + clip.frames.length - 1;
        if (!streamUntil || end >= streamUntil) return;
        const upTo = Math.min(streamUntil, stretchTo(end, chunk));
        loadClip(end, upTo, upTo).then((got) => { if (!cancelled && clip === after && got.frames.length) upcoming = got; }).catch(async () => {
          await rest(AHEAD_RETRY_MS);
          if (!cancelled && clip === after && !upcoming) loadUpcoming();
        });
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
          cameras = cameraTrack(eventActions(clip, framed, fightIn, streamUntil ? null : fallOf(shortRef.current, clip)), shown, recorded, titleRoomRef.current, framed?.closest);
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
      let jumped = -1;
      // seekID counts the jumps asked for; while the stretch of the last one loads (seekLoading), the picture holds.
      let seekID = 0;
      let seekLoading = false;
      let aheadLoading = null;
      const adopt = (next) => {
        clip = next;
        upcoming = null;
        cameras = null;
        camerasFor = null;
        centres = null;
        begin();
        loadUpcoming();
      };
      const jumpTo = (to) => {
        played = (to - clip.from) * FRAME_MS;
        jumped = to - clip.from;
      };
      // seek takes a streamed game to a second of it, at once when it is loaded.
      const seek = (second) => {
        if (!streamUntil || cancelled) return false;
        if (ended) {
          ended = false;
          lastNow = 0;
          raf = requestAnimationFrame(tick);
        }
        const to = Math.max(0, Math.min(frameAt(second), streamUntil - 1));
        const holds = (c) => c && to >= c.from && to < c.from + c.frames.length;
        seekID += 1;
        const id = seekID;
        seekLoading = false;
        jumping?.abort();
        if (!holds(clip) && !holds(upcoming)) {
          seekLoading = true;
          aheadLoading?.abort();
          const start = stretchFrom(to, chunk);
          const end = Math.min(streamUntil, start + chunk);
          jumping = new AbortController();
          loadClip(start, end, end, jumping.signal).then((got) => {
            if (cancelled || id !== seekID) return;
            seekLoading = false;
            if (!holds(got)) return;
            adopt(got);
            jumpTo(to);
          }).catch(() => { if (id === seekID) seekLoading = false; });
          return true;
        }
        if (!holds(clip)) adopt(upcoming);
        jumpTo(to);
        return true;
      };
      const loadAhead = async () => {
        const count = Math.ceil(streamUntil / chunk);
        const loaded = new Set();
        while (!cancelled && loaded.size < count) {
          const at = Math.floor((clip.from + frame) / chunk);
          const next = document.hidden || seekLoading ? undefined : stretchesAround(at, count, MOST_AHEAD).find((i) => !loaded.has(i));
          let wait = AHEAD_RETRY_MS;
          if (seekLoading) wait = AHEAD_REST_MS;
          if (next !== undefined) {
            const began = performance.now();
            const end = Math.min(streamUntil, (next + 1) * chunk);
            aheadLoading = new AbortController();
            const kept = await prefetchClip(replayId, { from: next * chunk, to: end, keep: end, view: recorded, focus: fightIn, subject }, aheadLoading.signal).catch(() => seekLoading);
            if (kept && !aheadLoading.signal.aborted) loaded.add(next);
            if (kept) wait = Math.max(AHEAD_REST_MS, performance.now() - began);
          }
          await rest(wait);
        }
      };
      stopAhead = () => aheadLoading?.abort();
      const camera = () => {
        if (autoCamRef.current) return lerpView(cameraAt(frame), along > 0 ? cameraAt(frame + 1) : null, along);
        if (!follow) return lookRef.current ? boxShaped(lookRef.current, viewRef.current) : viewRef.current;
        return heldView(planNow(), frame, lerpView(cameraAt(frame), along > 0 ? cameraAt(frame + 1) : null, along), capture);
      };
      let shownCamera = null;
      let boxes = null;
      let boxesFor = null;
      const boxesNow = () => {
        if (boxesFor !== frame || boxes?.clip !== clip) {
          boxes = unitBoxes(clip, frame, art);
          boxes.clip = clip;
          boxesFor = frame;
        }
        return boxes;
      };
      const povSlot = () => {
        const pov = autoCamRef.current?.pov;
        return pov != null && pov !== OBSERVER ? clip.slots?.get(Number(pov)) ?? null : null;
      };
      const circled = (track, unit) => {
        const stat = statOf(track, unit);
        const type = stat ? clip.unitTypes?.get(stat.type) : null;
        if (!type) return null;
        loadArt(type.circle);
        return { unit, stat, type, circle: type.circle, circleY: type.circleY, mainImage: type.mainImage };
      };
      // Through a player's eyes the reader sees what that player has selected, as the game circles it.
      const selections = () => {
        const track = trackAt(clip.tracks, frame);
        const out = [];
        for (const unit of picksNow()) {
          const c = circled(track, unit);
          if (c) out.push(withBars(c));
        }
        const slot = povSlot();
        if (slot == null || !track) return out;
        for (const unit of selectedAt(clip.selections, slot, frame)) {
          const c = circled(track, unit);
          if (c) out.push(withBars(c));
        }
        return out;
      };
      // The game's click marker where the watched player orders units to, and where the Observer is taking the
      // reader to a fight, so the reader sees why the camera goes there.
      const markers = () => {
        if (!autoCamRef.current) return [];
        const slot = povSlot();
        const out = [];
        const add = (at, x, y) => {
          const age = (frame - at) / MARKER_LIFE;
          if (age >= 0 && age < 1) out.push({ x, y, age });
        };
        if (slot != null) {
          for (const l of clip.looks || []) {
            if (l.frame > frame) break;
            if (l.owner === slot && l.kind === LOOK.TARGET) add(l.frame, l.x, l.y);
          }
        } else {
          for (const shot of autoCamRef.current.recentShots?.(clip.from + frame, 2) || []) {
            if (shot.kind === 'fight' || shot.kind === 'sighting') add(shot.frame - clip.from, shot.x, shot.y);
          }
        }
        if (out.length) loadArt(CURSOR_MARKER);
        return out;
      };
      // The unit box shows what the game would: through a player's eyes the first unit they have selected, and
      // for the Observer the unit it clicked, unless the reader picked one.
      const autoPick = () => {
        const cam = autoCamRef.current;
        if (!cam) return 0;
        if (cam.pov === OBSERVER) return cam.pickAt ? cam.pickAt(clip.from + frame) : 0;
        const slot = povSlot();
        if (slot == null) return 0;
        const track = trackAt(clip.tracks, frame);
        return selectedAt(clip.selections, slot, frame).find((unit) => statOf(track, unit)) || 0;
      };
      const withBars = (picked) => {
        const { stat, type } = picked;
        const share = (value, most) => (most > 0 ? Math.max(0, Math.min(1, value / most)) : 0);
        const bars = type.healthBar && !type.noHp ? {
          width: type.healthBar,
          hp: share(stat.hp, type.hp),
          shields: type.shields > 0 ? share(stat.shields, type.shields) : null,
          energy: stat.maxEnergy > 0 ? share(stat.energy, stat.maxEnergy) : null,
        } : null;
        return { ...picked, bars };
      };
      // What the unit box shows when the reader picked nothing: everything the watched player has selected, or
      // the unit the Observer clicked.
      const autoPicks = () => {
        const slot = povSlot();
        if (slot == null) {
          const unit = autoPick();
          return unit ? [unit] : [];
        }
        const track = trackAt(clip.tracks, frame);
        return selectedAt(clip.selections, slot, frame).filter((unit) => statOf(track, unit));
      };
      const picksNow = () => {
        if (selectedRef.current.length) return selectedRef.current;
        const unit = autoPick();
        return unit ? [unit] : NO_UNITS;
      };
      const publish = () => {
        const s = stageRef.current;
        if (!s) return;
        if ((s.current.player || 0) > playerId.current) return;
        s.current.player = playerId.current;
        s.current.clip = clip;
        s.current.frame = frame;
        s.current.camera = shownCamera;
        s.current.fog = fogShown?.state || null;
        const cam = autoCamRef.current;
        const at = clip.from + frame;
        s.current.observer = cam?.pov === OBSERVER ? { at, shot: cam.recentShots?.(at, 1)[0]?.frame ?? -1 } : null;
        s.current.autoPicks = selectedRef.current.length ? NO_UNITS : autoPicks();
        const mapPoint = (clientX, clientY) => {
          const rect = canvas.getBoundingClientRect();
          if (!shownCamera || !rect.width) return null;
          return {
            x: shownCamera.x + ((clientX - rect.left) / rect.width) * shownCamera.w,
            y: shownCamera.y + ((clientY - rect.top) / rect.height) * shownCamera.h,
          };
        };
        const known = () => ({ boxes: boxesNow(), track: trackAt(clip.tracks, frame), fogMask: fogShown?.mask || 0 });
        s.current.pickAt = (clientX, clientY, alike) => {
          const at = mapPoint(clientX, clientY);
          const unit = at ? pickUnit(boxesNow(), at.x, at.y) : 0;
          if (!unit) return NO_UNITS;
          return alike ? unitsLike({ ...known(), unit, view: shownCamera }) : [unit];
        };
        // skip moves the game on (or back) by seconds from second at, if that is what plays and the moment is loaded.
        s.current.skip = (seconds, at) => {
          if (ended || Math.abs(secondAt(clip.from + frame) - at) > SKIP_AGREES) return false;
          let to = frame + Math.round((seconds * 1000) / FRAME_MS);
          if (clip.from === 0) to = Math.max(0, to);
          if (to < 0 || to >= clip.frames.length - 1) return false;
          played = to * FRAME_MS;
          jumped = to;
          return true;
        };
        s.current.seek = seek;
        s.current.pickIn = (a, b) => {
          const p = mapPoint(a.x, a.y);
          const q = mapPoint(b.x, b.y);
          if (!p || !q) return NO_UNITS;
          const rect = { x0: Math.min(p.x, q.x), y0: Math.min(p.y, q.y), x1: Math.max(p.x, q.x), y1: Math.max(p.y, q.y) };
          return unitsInBox({ ...known(), rect, prefer: povSlot() });
        };
      };
      let fog = null;
      let fogTex = null;
      let fogShown = null;
      // The fog of war of the players the reader chose, what any of them sees lit.
      const fogNow = () => {
        let mask = 0;
        for (const id of fogPlayersRef.current || []) {
          const slot = clip.slots?.get(Number(id));
          if (slot != null) mask |= 1 << slot;
        }
        if (!mask || !clip.fog?.length) return null;
        if (fog?.mask !== mask) {
          fog = { state: createFog(Math.ceil(mapWidth / 32), Math.ceil(mapHeight / 32), mask), mask, tex: fogTex || createFogTexture(renderer) };
          fogTex = fog.tex;
          uploadFog(renderer, fog.tex, fog.state);
        }
        if (fog.state.at(clip.fog, frame)) uploadFog(renderer, fog.tex, fog.state);
        return fog;
      };
      // The play's total is DOM over the canvas, so the GPU draws nothing more; it changes only when a victim dies.
      let tollBadge = null;
      const layBadges = () => {
        const layer = overlayRef.current;
        const spec = overlaySpecRef.current;
        if (!layer) return;
        const toll = spec ? tollAt(clip, spec, frame) : 0;
        if (toll && !tollBadge) {
          tollBadge = { el: document.createElement('span'), count: 0 };
          tollBadge.el.className = 'hd-clip-badge hd-clip-toll';
          const icon = tollIcon(spec);
          if (icon) Object.assign(tollBadge.el.style, { backgroundImage: `url("${icon}")`, backgroundSize: '18px' });
          layer.appendChild(tollBadge.el);
        }
        if (tollBadge && tollBadge.count !== toll) {
          tollBadge.el.textContent = String(toll);
          tollBadge.el.hidden = !toll;
          tollBadge.el.classList.remove('is-new');
          void tollBadge.el.offsetWidth;
          if (toll > tollBadge.count) tollBadge.el.classList.add('is-new');
          tollBadge.count = toll;
        }
      };
      // Kill milestones and finished tech float over their units as DOM, kept while they last.
      const callouts = new Map();
      const airGroups = stageRef.current ? createAirGroups() : null;
      const wholeMap = cw >= mapWidth && ch >= mapHeight;
      const layCallouts = () => {
        const layer = overlayRef.current;
        if (!layer) return;
        const stopped = shownCamera ? stoppedResearch(cancelledResearchRef.current, clip, frame, shownCamera) : [];
        const now = shownCamera ? calloutsAt(clip, frame, along).filter((c) => !stopped.some((r) => r.name === c.name && r.slot === c.owner)) : [];
        now.push(...stopped);
        const sighting = shownCamera && autoCamRef.current?.sightingAt?.(clip.from + frame);
        const spotted = sighting && unitPlace(clip, frame, sighting.unit, along);
        if (spotted) now.push({ ...sighting, kind: 'sighting', ...spotted, y: spotted.y - OVER_UNIT, age: 0, frame: 0 });
        for (const first of (shownCamera && autoCamRef.current?.firstsAt?.(clip.from + frame, clip, shownCamera)) || []) {
          const at = unitPlace(clip, frame, first.unit, along);
          now.push({ ...first, kind: 'first', ...at, y: at.y - OVER_UNIT, age: 0, frame: 0 });
        }
        for (const label of (shownCamera && autoCamRef.current?.labelsAt?.(clip.from + frame, clip, shownCamera)) || []) {
          now.push({ ...label, seen: label.saw, age: 0 });
        }
        for (const group of airGroups && shownCamera ? airGroups.at(clip, frame, shownCamera, fogShown?.mask || 0, wholeMap) : []) {
          now.push({ ...group, kind: 'group', seen: ~0 });
        }
        const s = stageRef.current?.current;
        if (s && shownCamera && (s.player || 0) <= playerId.current) {
          if (s.buildingsOf !== replayId) {
            s.buildingsOf = replayId;
            s.buildings = createBuildingCounts();
          }
          for (const b of s.buildings.at(buildingCountsRef.current, clip, frame, shownCamera)) now.push({ ...b, kind: 'building' });
        }
        const live = new Set();
        const [acrossPx, downPx] = now.length ? [layer.clientWidth, layer.clientHeight] : [0, 0];
        for (const c of now) {
          if (fogShown && !(c.seen & fogShown.mask)) continue;
          const key = UPDATED.has(c.kind) ? `${c.kind}:${c.key}` : COUNTED.has(c.kind) || STOPPED.has(c.kind) ? `${c.kind}:${c.key}:${c.count}` : `${c.kind}:${c.unit}:${c.frame}`;
          live.add(key);
          let el = callouts.get(key);
          if (!el) {
            el = document.createElement('span');
            el.className = `hd-callout hd-callout--${CALLOUT_CLASS[c.kind] || 'tech'}${c.label || UPDATED.has(c.kind) ? ' hd-callout--plain' : ''}${OVER.has(c.kind) ? ' hd-callout--over' : ''}`;
            if (COUNTED.has(c.kind)) el.style.setProperty('--owner', cssOf(clip.colors[c.slot]));
            const icon = c.label || COUNTED.has(c.kind) || UPDATED.has(c.kind) ? null : calloutIcon(c);
            if (icon) {
              const img = document.createElement('img');
              img.src = icon;
              img.alt = '';
              el.appendChild(img);
            }
            el.appendChild(document.createTextNode(c.label || calloutLabel(tRef.current, c)));
            layer.appendChild(el);
            callouts.set(key, el);
          } else if (UPDATED.has(c.kind)) {
            el.lastChild.data = calloutLabel(tRef.current, c);
          }
          el.style.translate = `${((c.x - shownCamera.x) / shownCamera.w) * acrossPx}px ${((c.y - shownCamera.y) / shownCamera.h) * downPx}px`;
          el.style.opacity = String(c.age > 0.8 ? (1 - c.age) / 0.2 : 1);
        }
        for (const [key, el] of callouts) {
          if (live.has(key)) continue;
          el.remove();
          callouts.delete(key);
        }
      };
      // An upgrade that lands mid fight shows at the top of the screen, as its building is elsewhere. What is up is
      // kept on the stage: the next stretch of the game goes on showing it.
      const banners = new Map();
      const ownStage = {};
      let noticeList = null;
      const layLanded = () => {
        const layer = overlayRef.current;
        const s = stageRef.current?.current;
        if (!layer || !s || !shownCamera) return;
        const at = clip.from + frame;
        const up = (s.landed || []).filter((b) => b.replayId === replayId && at >= b.from && at < b.from + LANDED_SHOWN);
        const overBuilding = calloutsAt(clip, frame).filter((c) => c.x >= shownCamera.x && c.x <= shownCamera.x + shownCamera.w && c.y >= shownCamera.y && c.y <= shownCamera.y + shownCamera.h);
        const news = (autoCamRef.current?.newsAt?.(at, clip, shownCamera) || []).map((n) => ({ ...n, owner: clip.slots?.get(Number(n.player)), key: `news:${n.player}:${n.name}` })).filter((n) => n.owner != null);
        for (const m of maxedOutRef.current || []) {
          const owner = clip.slots?.get(Number(m.player));
          if (owner != null && at >= m.frame && at < m.frame + LANDED_LATE) news.push({ ...m, owner, key: `maxed:${m.player}` });
        }
        for (const u of [...news, ...landedIn(clip, frame, shownCamera)]) {
          if (fogShown && !(fogShown.mask & (1 << u.owner))) continue;
          if (up.some((b) => b.key === u.key || (b.owner === u.owner && b.name === u.name && b.kind === u.kind)) || overBuilding.some((c) => c.owner === u.owner && c.name === u.name)) continue;
          up.push({ ...u, replayId, from: at });
        }
        s.landed = up;
        up.forEach((b, i) => {
          let el = banners.get(b.key);
          if (!el) {
            el = document.createElement('div');
            el.className = 'hd-landed';
            el.style.setProperty('--owner', `rgb(${clip.colors[b.owner].map((c) => Math.round(c * 255)).join(',')})`);
            const img = document.createElement('img');
            img.src = b.icon || calloutIcon(b);
            img.alt = '';
            el.append(img, document.createTextNode(b.label || calloutLabel(tRef.current, b)));
            layer.appendChild(el);
            banners.set(b.key, el);
          }
          const age = (at - b.from) / LANDED_SHOWN;
          el.style.top = `${16 + i * 48}px`;
          el.style.opacity = String(age > 0.85 ? (1 - age) / 0.15 : 1);
        });
        for (const [key, el] of banners) {
          if (up.some((b) => b.key === key)) continue;
          el.remove();
          banners.delete(key);
        }
      };
      // A nuclear launch, a dry geyser and a mined out base are told at the bottom of the screen, where the game says
      // so, wherever the camera is. The game tells everyone of a launch, but only a player of their own minerals and gas.
      const notices = new Map();
      const layNotices = () => {
        const layer = overlayRef.current;
        if (!layer) return;
        const at = clip.from + frame;
        const s = stageRef.current?.current || ownStage;
        if (wholeMap && s.depletionsOf !== replayId) {
          s.depletionsOf = replayId;
          s.depletions = createDepletions();
        }
        const live = (n) => at >= n.at && at < n.at + NOTICE_SHOWN;
        const up = (s.notices || []).filter((n) => n.replayId === replayId && live(n));
        for (const n of [...launchesIn(clip), ...(wholeMap ? s.depletions.in(clip) : [])]) {
          if (live(n) && !up.some((x) => x.key === n.key)) up.push({ ...n, replayId });
        }
        s.notices = up;
        const shown = up.filter((n) => n.owner == null || !fogShown || fogShown.mask & (1 << n.owner));
        for (const n of shown) {
          let el = notices.get(n.key);
          if (!el) {
            const player = gamePlayersRef.current.find((p) => clip.slots?.get(Number(p.id)) === n.owner);
            if (n.owner != null && !player) continue;
            el = document.createElement('div');
            el.className = `hd-notice${n.kind === 'nuke' ? ' hd-notice--nuke' : ''}`;
            if (n.owner != null) el.style.setProperty('--owner', cssOf(clip.colors[n.owner]));
            el.textContent = noticeText(tRef.current, n, player?.name);
            if (!noticeList) {
              noticeList = document.createElement('div');
              noticeList.className = 'hd-notices';
              layer.appendChild(noticeList);
            }
            noticeList.appendChild(el);
            notices.set(n.key, el);
          }
          const age = (at - n.at) / NOTICE_SHOWN;
          el.style.opacity = String(age > 0.85 ? (1 - age) / 0.15 : 1);
        }
        for (const [key, el] of notices) {
          if (shown.some((n) => n.key === key)) continue;
          el.remove();
          notices.delete(key);
        }
      };
      let openerCard = null;
      const layOpener = () => {
        const want = openerRef.current;
        const layer = overlayRef.current;
        // By content: the page hands over a new object each second, and a rebuilt card fades in all over again.
        const key = want ? JSON.stringify(want) : '';
        if (openerCard && openerCard.key !== key) {
          openerCard.el.remove();
          openerCard = null;
        }
        if (!want || !layer || !shownCamera) return;
        if (!openerCard) {
          const el = document.createElement('div');
          el.className = 'hd-opener';
          el.style.setProperty('--opener-color', want.color || '#fff');
          const who = document.createElement('div');
          who.className = 'hd-opener-who';
          if (want.icon) {
            const img = document.createElement('img');
            img.src = want.icon;
            img.alt = '';
            who.appendChild(img);
          }
          who.appendChild(document.createTextNode(want.name));
          const bo = document.createElement('div');
          bo.className = 'hd-opener-bo';
          bo.textContent = want.bo;
          el.append(who, bo);
          layer.appendChild(el);
          openerCard = { key, el, spot: openerSpot(clip, want.point), w: el.offsetWidth, h: el.offsetHeight };
        }
        const { el, spot, w, h } = openerCard;
        // Beside the base, but always whole on screen.
        const kept = (at, size, shift) => `clamp(${OPENER_MARGIN - shift * size}px, ${at * 100}%, calc(100% - ${(1 + shift) * size + OPENER_MARGIN}px))`;
        el.style.left = kept((spot.x - shownCamera.x) / shownCamera.w, w, spot.ax);
        el.style.top = kept((spot.y - shownCamera.y) / shownCamera.h, h, spot.ay);
        el.style.transform = `translate(${spot.ax * 100}%, ${spot.ay * 100}%)`;
      };
      draw = () => {
        shownCamera = camera();
        if (shownCamera) fitCanvas(shownCamera.w);
        fogShown = fogNow();
        drawFrame(renderer, clip, frame, along, shownCamera, art, ground, selections(), fogShown, markers());
        layBadges();
        layCallouts();
        layLanded();
        layNotices();
        layOpener();
        publish();
      };
      redraw.current = draw;
      const begin = () => callbacks.current.onReady?.({ from: clip.from, frames: clip.frames.length });
      // place finds the frame played ms into the clip: looping, moving on to the next stretch, or holding the
      // last frame while that stretch still loads.
      const planNow = () => {
        const event = shortRef.current;
        if (!event || streamUntil) return null;
        if (clip.shortFor !== event) {
          clip.shortFor = event;
          clip.shortPlan = shortPlan(event, clip);
        }
        return clip.shortPlan;
      };
      const skipTo = (to) => {
        played = to * FRAME_MS;
        jumped = to;
        dipRef.current?.animate([{ opacity: 1 }, { opacity: 0 }], { duration: DIP_IN * 1000, easing: 'ease-out' });
        return to;
      };
      const place = () => {
        const count = clip.frames.length;
        const at = Math.floor(played / FRAME_MS);
        const plan = planNow();
        if (plan) {
          const next = at < count ? shortJump(plan, at) : -1;
          if (next === at) return at;
          if (next >= 0) return skipTo(next);
          if (loop) return skipTo(plan.segments[0][0]);
          const last = plan.segments[plan.segments.length - 1][1] - 1;
          played = last * FRAME_MS;
          if (!ended) {
            ended = true;
            callbacks.current.onEnd?.();
          }
          return last;
        }
        if (at < count) return at;
        if (loop) {
          played %= count * FRAME_MS;
          return Math.floor(played / FRAME_MS);
        }
        if (upcoming) {
          const repeated = Math.max(0, clip.from + count - upcoming.from);
          played -= (count - repeated) * FRAME_MS;
          adopt(upcoming);
          return place();
        }
        played = (count - 1) * FRAME_MS;
        const last = clip.from + count - 1;
        if (!ended && !seekLoading && (!streamUntil || last >= streamUntil)) {
          ended = true;
          callbacks.current.onEnd?.();
        }
        return count - 1;
      };
      draw();
      setReady(true);
      begin();
      loadUpcoming();
      if (streamUntil) loadAhead();
      let heardFrom = clip;
      const hear = (was) => {
        if (mutedRef.current || pausedRef.current) return;
        if (!clip.soundsLoading) {
          clip.soundsLoading = true;
          new Set(clip.sounds.map((x) => x.id)).forEach(loadSound);
        }
        const after = jumped >= 0 ? jumped - 1 : heardFrom === clip && frame >= was ? was : -1;
        heardFrom = clip;
        const shown = camera();
        const slot = povSlot();
        const listener = slot == null ? null : gamePlayersRef.current.find((p) => clip.slots?.get(Number(p.id)) === slot);
        soundsBetween(clip.sounds, after, frame).forEach((x) => playSound(x.launch ? { ...x, id: launchSound(listener?.race) } : x, shown));
      };
      let lastLook = null;
      let toldOf = clip;
      let toldStalled = false;
      // stalled is whether the picture waits for the game: a jump still loading, or a stretch that played out first.
      const stalled = () => seekLoading || Boolean(streamUntil && !ended && !upcoming && !pausedRef.current && frame === clip.frames.length - 1 && clip.from + frame < streamUntil);
      const tick = (now) => {
        if (!pausedRef.current && !seekLoading) played += lastNow ? Math.min(now - lastNow, 100) : 0;
        lastNow = now;
        const was = frame;
        frame = place();
        along = frame < clip.frames.length - 1 ? played / FRAME_MS - frame : 0;
        const shown = camera();
        const look = [clip, frame, along, shown.x, shown.y, shown.w, art.size, ground, selectedRef.current];
        // A paused clip whose picture would not change is not drawn again, leaving the GPU to anything else.
        if (!pausedRef.current || !lastLook || look.some((v, i) => v !== lastLook[i])) draw();
        lastLook = look;
        if (frame !== was || heardFrom !== clip) hear(was);
        jumped = -1;
        if (frame !== was || toldOf !== clip) callbacks.current.onFrame?.(frame, clip.frames.length);
        toldOf = clip;
        if (stalled() !== toldStalled) {
          toldStalled = !toldStalled;
          callbacks.current.onStall?.(toldStalled);
        }
        if (!ended) raf = requestAnimationFrame(tick);
      };
      raf = requestAnimationFrame(tick);
    })().catch(fail);
    return () => {
      cancelled = true;
      stopAhead?.();
      jumping?.abort();
      leaving.abort();
      cancelAnimationFrame(raf);
      ro.disconnect();
      overlayRef.current?.replaceChildren();
      const s = stageRef.current;
      if (s && s.current.player === playerId.current) s.current.player = 0;
      renderer.gl.getExtension('WEBGL_lose_context')?.loseContext();
    };
  }, [replayId, key, subject, terrainUrl, follow, loop, streamUntil]);
  const autoKey = autoCam ? `${autoCam.pov}` : '';
  const fogKey = (fogPlayers || []).join(',');
  useLayoutEffect(() => { redraw.current?.(); }, [viewKey, autoKey, zoom, fogKey]);

  const box = style || {
    left: `${(view.x / mapWidth) * 100}%`,
    top: `${(view.y / mapHeight) * 100}%`,
    width: `${(view.w / mapWidth) * 100}%`,
    height: `${(view.h / mapHeight) * 100}%`,
  };
  return (
    <div className={`hd-clip${ready ? '' : ' hd-clip--loading'}${fade && ready ? ' hd-clip--fade' : ''}`} style={box} aria-hidden="true">
      <canvas ref={canvasRef} className="hd-clip-canvas" />
      <div ref={overlayRef} className="hd-clip-overlay" />
      <div ref={dipRef} className="hd-clip-dip" />
    </div>
  );
}
