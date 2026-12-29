import React, { useEffect, useLayoutEffect, useId, useMemo, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { api } from '../api';
import { GAME_ASSET_MAP_RENDER_VERSION, getUnitIcon, normalizeUnitName, spriteKeyOf } from '../lib/gameAssets';
import { highlightedItems } from '../lib/eventHighlight';
import GameMap from './GameMap';
import { NO_UNITS } from '../lib/unitSelect';
import { createScrollGuard } from '../lib/scrollGuard';
import HdClipPlayer from './HdClipPlayer';
import { useScreenBackdrop } from '../lib/screenBackdrop';
import { captureView, clipKey, clipWindow, fetchClip, frameAt, isFightEvent, secondAt, clipFraming, fightFocus, clipSubject } from '../lib/hdClip';
import { overlaySpec } from '../lib/clipOverlay';
import { baseView, clampView, openingView, QUIET_W, freeWindow, isSeek, panView, roomForTitle, TITLE_ROOM_SHARE, wheelIntent, zoomView } from '../lib/freeView';

const TILE = 32;
// scmapanalyzer's sprites are Remastered HD2 art: two sprite pixels per map pixel.
const SPRITE_SCALE = 0.5;
const LIFT_HEIGHT = 24;
const FALLBACK_METRIC = { w: 56, h: 56, ax: 28, ay: 28 };
// A clip records this much more than the event's region, so its camera can follow the fighting.
export const CLIP_CAPTURE = 3;

// Flyers are drawn above everything on the ground, as the game draws air above ground.
const FLYERS = new Set([
  'overlord', 'mutalisk', 'scourge', 'guardian', 'devourer', 'queen', 'wraith', 'dropship', 'sciencevessel', 'battlecruiser',
  'valkyrie', 'scout', 'carrier', 'arbiter', 'corsair', 'shuttle', 'observer', 'interceptor',
]);

// Only the Lurker has a burrowed sprite; other burrowed units are drawn see-through.
const variantOf = (unitType, burrowed) => (burrowed && normalizeUnitName(unitType).endsWith('lurker') ? 'burrowed' : '');

const metricKey = (unitType, burrowed) => {
  const key = spriteKeyOf(unitType);
  const variant = variantOf(unitType, burrowed);
  return key && variant ? `${key}@${variant}` : key;
};

const spriteMetrics = new Map();

// useSpriteMetrics fetches each sprite's size and anchor once per page: the anchor is the pixel the
// unit's position falls on, so drawing at position minus anchor places it as the game does.
function useSpriteMetrics(keys) {
  const [, setLoaded] = useState(0);
  useEffect(() => {
    const missing = keys.filter((k) => k && !spriteMetrics.has(k));
    if (missing.length === 0) return;
    for (const k of missing) spriteMetrics.set(k, null);
    api.getSpriteMetrics(missing)
      .then((metrics) => {
        for (const [k, m] of Object.entries(metrics || {})) spriteMetrics.set(k, m);
        setLoaded((n) => n + 1);
      })
      .catch(() => { for (const k of missing) spriteMetrics.delete(k); });
  }, [keys]);
  return (key) => spriteMetrics.get(key) || null;
}

const naturalWidths = new Map();

function useNaturalWidth(href) {
  const [, setLoaded] = useState(0);
  useEffect(() => {
    if (!href || naturalWidths.has(href)) return;
    naturalWidths.set(href, 0);
    const img = new Image();
    img.onload = () => {
      naturalWidths.set(href, img.naturalWidth);
      setLoaded((n) => n + 1);
    };
    img.src = href;
  }, [href]);
  return href ? naturalWidths.get(href) || 0 : 0;
}

// The wrench of the game's "under construction" status, on a 24-unit grid.
const WRENCH_PATH = 'M22.7 19l-9.1-9.1c.9-2.3.4-5-1.5-6.9-2-2-5-2.4-7.4-1.3L9 6 6 9 1.6 4.7C.4 7.1.9 10.1 2.9 12.1c1.9 1.9 4.6 2.4 6.9 1.5l9.1 9.1c.4.4 1 .4 1.4 0l2.3-2.3c.5-.4.5-1.1.1-1.4z';

// ProgressBar is the game's construction bar: a dark frame, a segmented green fill, a wrench beside it.
function ProgressBar({ cx, top, width, progress, scale, segmentsId }) {
  const h = 7 * scale;
  const icon = 11 * scale;
  const gap = 2 * scale;
  const total = icon + gap + width;
  const x0 = cx - total / 2;
  const barX = x0 + icon + gap;
  const fill = Math.max(0, Math.min(1, progress)) * (width - 2 * scale);
  return (
    <g className="engine-progress" pointerEvents="none">
      <rect x={x0 - scale} y={top - (icon - h) / 2 - scale} width={icon + 2 * scale} height={icon + 2 * scale} rx={2 * scale} fill="#0b0f14" stroke="#5c6670" strokeWidth={scale} />
      <path d={WRENCH_PATH} transform={`translate(${x0 + scale} ${top - (icon - h) / 2 + scale}) scale(${(icon - 2 * scale) / 24})`} fill="#d9dee4" />
      <rect x={barX} y={top} width={width} height={h} fill="#05070a" stroke="#5c6670" strokeWidth={scale} />
      {fill > 0 ? <rect x={barX + scale} y={top + scale} width={fill} height={h - 2 * scale} fill={`url(#${segmentsId})`} /> : null}
    </g>
  );
}

// A Maelstromed unit wears a swirl about its own size, as the game paints one over it.
const MAELSTROM_RADIUS = 18;
const MAELSTROM_SWIRL = 'M0,-14A14,14 0 0 1 14,0M0,14A14,14 0 0 1 -14,0M-7,-7A9,9 0 0 1 7,-7M7,7A9,9 0 0 1 -7,7';

function Sprite({ href, x, y, w, h, opacity = 1, filter, title, className }) {
  if (!href) return null;
  return (
    <g opacity={opacity} className={className}>
      <image href={href} x={x} y={y} width={w} height={h} preserveAspectRatio="none" filter={filter} />
      <title>{title}</title>
    </g>
  );
}

// creepPath turns the creep bits into one path of tile runs, row by row.
const creepPath = (creep) => {
  if (!creep?.bits || !creep.w) return '';
  let bytes;
  try {
    bytes = Uint8Array.from(atob(creep.bits), (c) => c.charCodeAt(0));
  } catch {
    return '';
  }
  const has = (i) => (bytes[i >> 3] >> (i & 7)) & 1;
  const rows = Math.floor((bytes.length * 8) / creep.w);
  const parts = [];
  for (let ty = 0; ty < rows; ty += 1) {
    let run = -1;
    for (let tx = 0; tx <= creep.w; tx += 1) {
      const on = tx < creep.w && has(ty * creep.w + tx);
      if (on && run < 0) run = tx;
      if (!on && run >= 0) {
        parts.push(`M${run * TILE} ${ty * TILE}h${(tx - run) * TILE}v${TILE}h${-(tx - run) * TILE}z`);
        run = -1;
      }
    }
  }
  return parts.join('');
};

// CreepTiles fills creep with the tileset's own creep tiles and draws the game's edge frame on every
// tile that borders it.
function CreepTiles({ id, creep, path, edgesWidth }) {
  const base = `/api/custom/game-assets/creep?tileset=${encodeURIComponent(creep.tileset)}`;
  const edges = creep.edges || [];
  const cells = [];
  if (edgesWidth > 0) {
    for (let i = 0; i + 2 < edges.length; i += 3) {
      const [tx, ty, frame] = [edges[i], edges[i + 1], edges[i + 2]];
      cells.push(
        <svg key={i} x={tx * TILE} y={ty * TILE} width={TILE} height={TILE} viewBox={`${(frame - 1) * TILE} 0 ${TILE} ${TILE}`}>
          <image href={`${base}&kind=edges`} width={edgesWidth} height={TILE} />
        </svg>,
      );
    }
  }
  return (
    <>
      <defs>
        <pattern id={id} width={128} height={128} patternUnits="userSpaceOnUse">
          <image href={`${base}&kind=texture`} width={128} height={128} />
        </pattern>
      </defs>
      <path d={path} fill={`url(#${id})`} />
      {cells}
    </>
  );
}

// CreepDefs paints creep the way the game reads: a dark violet organic mat with ragged edges. The
// ragged edge comes from displacing the tile outline with noise; the texture from a second noise.
function CreepDefs({ id, width, height }) {
  return (
    <filter id={id} filterUnits="userSpaceOnUse" x={0} y={0} width={width} height={height} colorInterpolationFilters="sRGB">
      <feTurbulence type="fractalNoise" baseFrequency="0.09" numOctaves="2" seed="7" result="edgeNoise" />
      <feDisplacementMap in="SourceGraphic" in2="edgeNoise" scale="22" xChannelSelector="R" yChannelSelector="G" result="shape" />
      <feTurbulence type="fractalNoise" baseFrequency="0.16" numOctaves="3" seed="3" result="grain" />
      <feTurbulence type="turbulence" baseFrequency="0.035" numOctaves="2" seed="11" result="veins" />
      <feBlend in="grain" in2="veins" mode="multiply" result="texture" />
      <feColorMatrix
        in="texture"
        type="matrix"
        values="0.38 0 0 0 0.13  0.22 0 0 0 0.08  0.3 0 0 0 0.11  0 0 0 0 1"
        result="tinted"
      />
      <feComposite in="tinted" in2="shape" operator="in" result="creep" />
      <feGaussianBlur in="shape" stdDeviation="3" result="soft" />
      <feComposite in="creep" in2="soft" operator="in" />
    </filter>
  );
}

// terrainCrop is the region grown to whole tiles, for the sharp terrain image the whole-map one lacks.
export const terrainCrop = (replayId, region, width, height) => {
  const x = Math.max(0, Math.floor(region.x / TILE));
  const y = Math.max(0, Math.floor(region.y / TILE));
  const w = Math.min(Math.ceil((region.x + region.w) / TILE), Math.floor(width / TILE)) - x;
  const h = Math.min(Math.ceil((region.y + region.h) / TILE), Math.floor(height / TILE)) - y;
  if (w <= 0 || h <= 0) return null;
  const url = `/api/custom/game-assets/map-crop?replay_id=${encodeURIComponent(replayId)}&x=${x}&y=${y}&w=${w}&h=${h}&v=${GAME_ASSET_MAP_RENDER_VERSION}`;
  return {
    url: `${url}&layer=terrain`,
    resourcesUrl: `${url}&layer=resources`,
    x: x * TILE,
    y: y * TILE,
    w: w * TILE,
    h: h * TILE,
  };
};

export const clampRegion = (region, width, height) => {
  const x = Math.max(0, Math.min(region.x, width - 1));
  const y = Math.max(0, Math.min(region.y, height - 1));
  return { x, y, w: Math.min(region.w, width - x), h: Math.min(region.h, height - y) };
};

const DRAG_START_PX = 4;
// In the reader's own camera the arrow keys move it this share of a screen.
// Held arrow keys scroll every frame, as the game does, this many view widths a second.
const ARROW_PAN_PER_SECOND = 1.1;
const ARROW_PAN = { ArrowUp: [0, -1], ArrowDown: [0, 1] };
// The map counts as in place this near the window's top.
const DOCKED_PX = 4;
const FAILED_DWELL_MS = 4000;
const CROSSFADE_MS = 450;
const CREEP_SECONDS = 20;

// The Ghost painting a nuke stands within its sight range of the target: 11 tiles with Ocular Implants.
const NUKE_GHOST_REACH = 14 * TILE;

const nukeGhost = (units, playerId, point) => {
  let best = null;
  let bestDist = NUKE_GHOST_REACH;
  for (const u of units || []) {
    if (u.player_id !== playerId || spriteKeyOf(u.unit_type) !== 'ghost') continue;
    const d = Math.hypot(u.x - point.x, u.y - point.y);
    if (d <= bestDist) {
      best = u;
      bestDist = d;
    }
  }
  return best;
};

const polygonCentroid = (polygon) => {
  const n = (polygon || []).length;
  if (n === 0) return null;
  return {
    x: polygon.reduce((sum, p) => sum + p.x, 0) / n,
    y: polygon.reduce((sum, p) => sum + p.y, 0) / n,
  };
};

const NO_SECONDS = [];

// eventRegion is the part of the map an event is shown on: its own screen for a fight, close around its spot
// for a quiet moment played as a clip.
export function eventRegion(event, width, height, hdClips) {
  const engine = event?.engine;
  if (!engine?.region || !width || !height) return null;
  const spot = engine.focus ? { x: engine.focus.x + engine.focus.w / 2, y: engine.focus.y + engine.focus.h / 2 } : engine.point;
  if (hdClips && spot && !engine.clip_seconds && !isFightEvent(event)) return baseView(spot, width, height, QUIET_W);
  return clampRegion(engine.region, width, height);
}

// EngineSnapshotMap draws the game as the engine had it at one moment: creep, shadows, every building (a
// bar with a wrench while it is being built), every unit at its real size and place. It opens zoomed to the event.
// eventSeconds are the snapshot seconds of every event of this game: the first exact request computes
// them all in one engine pass, so moving between events afterwards is instant.
export default function EngineSnapshotMap({ replayId, event, eventSeconds, mapUrl, mapWidth, mapHeight, colorByPlayerId, leaveMarker, mapAlt, title, centerTitle, progress, overlay, maxHeight = '100vh', screen = false, onClipSecond, onClipCameras, freeSecond = null, freeFocus = null, onFree, durationSeconds = 0, frameClassName = '', onSnapshot, hdClips = false, loop = true, paused = false, muted = true, onClipEnd, nextEvent = null, autoCam = null, fogPlayers = null, autoZoom = 1, onAutoZoom, onTakeOver, onScrollHeld, stage = null, selectedUnits = NO_UNITS, onSelectUnits, buildingCounts = null, cancelledResearch = null, maxedOut = null, gamePlayers = undefined, shortClip = false, opener = null, closing = null }) {
  const t = useT();
  const rootRef = useRef(null);
  const screenRef = useRef(null);
  const backdrop = useScreenBackdrop(screen ? mapUrl : '');
  const ids = useId().replace(/:/g, '');
  const engine = event?.engine;
  const free = Number.isFinite(freeSecond);
  const second = free ? freeSecond : (engine?.snapshot_second ?? event?.second ?? 0);
  const [snapshot, setSnapshot] = useState(null);
  // The quick snapshot comes from the digest, which has no creep: a clip waits for the exact one, or for it
  // to fail, so it never starts on bare ground and has creep pop in under it.
  const [groundSecond, setGroundSecond] = useState(null);
  const [unavailable, setUnavailable] = useState(false);
  const [loadingExact, setLoadingExact] = useState(false);
  const [clip, setClip] = useState(null);
  const freeSpan = free ? freeWindow(freeSecond, Number(durationSeconds) || 0) : null;
  const spanKey = (() => {
    if (freeSpan && hdClips) return `${frameAt(freeSpan.from)},${frameAt(freeSpan.to)},${frameAt(freeSpan.to)}`;
    return hdClips ? clipKey(event) : '';
  })();
  const clipSpan = useMemo(() => {
    if (!spanKey) return null;
    const [from, to, keep] = spanKey.split(',').map(Number);
    return { from, to, keep };
  }, [spanKey]);
  useEffect(() => { setClip(spanKey ? { loading: true } : null); }, [replayId, spanKey]);
  useEffect(() => { if (snapshot) onSnapshot?.(snapshot); }, [snapshot, onSnapshot]);

  // Free play shows no event, so the events arriving while the game plays on reload nothing.
  const askedSeconds = free ? NO_SECONDS : eventSeconds;
  useEffect(() => {
    let cancelled = false;
    let exactArrived = false;
    setLoadingExact(true);
    setUnavailable(false);
    api.getEngineSnapshot(replayId, second)
      .then((data) => {
        if (cancelled || exactArrived) return;
        setSnapshot(data);
      })
      .catch(() => { if (!cancelled) setUnavailable(true); });
    api.getEngineSnapshot(replayId, second, { exact: true, seconds: askedSeconds || [] })
      .then((data) => {
        if (cancelled) return;
        exactArrived = true;
        setSnapshot(data);
        setGroundSecond(second);
        setLoadingExact(false);
      })
      .catch(() => {
        if (cancelled) return;
        setGroundSecond(second);
        setLoadingExact(false);
      });
    return () => { cancelled = true; };
  }, [replayId, second, askedSeconds]);

  const width = Number(mapWidth) || 0;
  const height = Number(mapHeight) || 0;
  const region = useMemo(() => eventRegion(event, width, height, hdClips), [event, hdClips, width, height]);
  const focus = useMemo(() => (engine?.focus && width && height ? clampRegion(engine.focus, width, height) : null), [engine, width, height]);
  const creep = useMemo(() => creepPath(snapshot?.creep), [snapshot?.creep]);
  const tileset = snapshot?.creep?.tileset || '';
  const edgesWidth = useNaturalWidth(tileset ? `/api/custom/game-assets/creep?tileset=${encodeURIComponent(tileset)}&kind=edges` : '');
  const metricKeys = useMemo(() => [...new Set([
    ...(snapshot?.buildings || []).map((b) => metricKey(b.unit_type, false)),
    ...(snapshot?.units || []).map((u) => metricKey(u.unit_type, u.burrowed)),
  ])].filter(Boolean).sort(), [snapshot]);
  const metricOf = useSpriteMetrics(metricKeys);
  const tagged = Boolean(title) && !centerTitle;
  const eventView = useMemo(() => (region && tagged ? roomForTitle(region, width, height) : region), [region, tagged, width, height]);
  const highlighted = useMemo(() => highlightedItems(event, snapshot), [event, snapshot]);
  const capture = useMemo(() => {
    if (free) return { x: 0, y: 0, w: width, h: height };
    return region ? captureView(region, width, height, CLIP_CAPTURE) : null;
  }, [free, region, width, height]);
  const captureCrop = useMemo(() => (capture ? terrainCrop(replayId, capture, width, height) : null), [replayId, capture, width, height]);
  // Once this clip plays, the next event's is asked for, so moving on finds it ready.
  const nextKey = nextEvent ? `${nextEvent.type}:${nextEvent.second}:${nextEvent.actor?.player_id ?? ''}` : '';
  useEffect(() => {
    if (!hdClips || free || !clip?.ready || !nextEvent || !width || !height) return;
    const span = clipWindow(nextEvent);
    const nextRegion = eventRegion(nextEvent, width, height, hdClips);
    if (!span || !nextRegion) return;
    fetchClip(replayId, { ...span, view: captureView(nextRegion, width, height, CLIP_CAPTURE), focus: fightFocus(nextEvent) || nextRegion, subject: clipSubject(nextEvent) }).catch(() => {});
  }, [replayId, nextKey, Boolean(clip?.ready), free, hdClips, width, height]); // eslint-disable-line react-hooks/exhaustive-deps
  const onClipSecondRef = useRef(onClipSecond);
  onClipSecondRef.current = onClipSecond;
  const onClipCamerasRef = useRef(onClipCameras);
  onClipCamerasRef.current = onClipCameras;
  // While the next clip loads, the one playing goes on under it (outgoing), and the next starts where it is
  // when it covers that moment, so moving to another event never stops the game or rewinds it.
  const outgoing = useRef(null);
  const fadeIn = useRef(false);
  const fadeDone = useRef(0);
  const [, setFaded] = useState(0);
  useEffect(() => () => clearTimeout(fadeDone.current), []);
  const lastPlayer = useRef(null);
  const groundedKey = useRef('');
  const headFrame = useRef(-1);
  const startFrame = useRef(0);
  const onClipEndRef = useRef(onClipEnd);
  onClipEndRef.current = onClipEnd;
  const failedDwell = useRef(0);
  useEffect(() => () => clearTimeout(failedDwell.current), [spanKey]);
  const clipCameras = useRef(null);
  const clipClock = useRef({ from: 0, second: -1 });
  // While the game plays on, the creep on the ground keeps up with it: the creep of every CREEP_SECONDS
  // played, never one from after the moment the stream started, so jumping back never shows creep to come.
  const [liveCreep, setLiveCreep] = useState(null);
  const [creepSecond, setCreepSecond] = useState(null);
  const creepSecondRef = useRef(null);
  const creepAfter = useRef(0);
  useEffect(() => {
    creepSecondRef.current = null;
    creepAfter.current = freeSecond ?? 0;
    setCreepSecond(null);
    setLiveCreep(null);
  }, [replayId, free, freeSecond]);
  useEffect(() => {
    if (!free || creepSecond == null) return undefined;
    let cancelled = false;
    api.getEngineSnapshot(replayId, creepSecond, { exact: true })
      .then((data) => { if (!cancelled && data?.creep) setLiveCreep({ second: creepSecond, creep: data.creep }); })
      .catch(() => {});
    return () => { cancelled = true; };
  }, [replayId, free, creepSecond]);
  const freeRef = useRef({ free, freeSecond });
  freeRef.current = { free, freeSecond };
  const clipCallbacks = useMemo(() => ({
    onReady: ({ from, frames }) => {
      clearTimeout(fadeDone.current);
      if (fadeIn.current && outgoing.current) {
        fadeDone.current = setTimeout(() => {
          outgoing.current = null;
          setFaded((n) => n + 1);
        }, CROSSFADE_MS);
      } else {
        outgoing.current = null;
      }
      clipClock.current = { from, second: -1 };
      setPlayedSecond(-1);
      setClip({ ready: true, from: secondAt(from), to: secondAt(from + frames - 1) });
    },
    onFrame: (frame, frames) => {
      headFrame.current = clipClock.current.from + frame;
      // Set on the bar alone: a custom property changed on the screen restyles everything under the clip too.
      (screenRef.current || rootRef.current)?.querySelector('.workflow-event-progress-loop-fill')?.style.setProperty('--clip-at', String(frame / Math.max(1, frames - 1)));
      const second = Math.floor(secondAt(clipClock.current.from + frame));
      if (second !== clipClock.current.second) {
        clipClock.current.second = second;
        setPlayedSecond(second);
        onClipSecondRef.current?.(second);
        const { free: streaming } = freeRef.current;
        // The snapshot it opened on is newer than the creep of the step it is in, until the reader goes back.
        if (second < creepAfter.current) creepAfter.current = -1;
        const step = Math.floor(second / CREEP_SECONDS) * CREEP_SECONDS;
        if (streaming && step > creepAfter.current && step !== creepSecondRef.current) {
          creepSecondRef.current = step;
          setCreepSecond(step);
        }
      }
    },
    onCameras: (cameras) => {
      clipCameras.current = cameras;
      onClipCamerasRef.current?.(cameras);
    },
    onEnd: () => onClipEndRef.current?.(),
    // A clip that cannot play still stands for its moment as long as a short one would, then moves on.
    onFail: () => {
      outgoing.current = null;
      setClip({ failed: true });
      clearTimeout(failedDwell.current);
      failedDwell.current = setTimeout(() => onClipEndRef.current?.(), FAILED_DWELL_MS);
    },
  }), []);
  const [playedSecond, setPlayedSecond] = useState(-1);
  const [freeView, setFreeView] = useState(null);
  const freeViewRef = useRef(null);
  const startViewRef = useRef(null);
  const gesture = useRef({});
  const onFreeRef = useRef(onFree);
  onFreeRef.current = onFree;
  const autoZoomRef = useRef(null);
  autoZoomRef.current = autoCam && free ? onAutoZoom : null;
  const takeOverRef = useRef(null);
  takeOverRef.current = autoCam && free ? onTakeOver : null;
  const onScrollHeldRef = useRef(onScrollHeld);
  onScrollHeldRef.current = onScrollHeld;
  const lookAtRef = useRef(null);
  const onSelectUnitsRef = useRef(onSelectUnits);
  onSelectUnitsRef.current = onSelectUnits;
  const selectBoxRef = useRef(null);
  const spaceHeld = useRef(false);
  if (stage) stage.current.lookAt = (pt) => lookAtRef.current?.(pt);
  useEffect(() => { if (!free) setFreeView(null); }, [free]);
  // Before paint, so the whole map never flashes by ahead of the camera's view.
  useLayoutEffect(() => {
    if (free && !freeView && width && height) setFreeView(freeFocus ? openingView(freeFocus, width, height) : startViewRef.current());
  }, [free, freeView, width, height, freeFocus]);
  useEffect(() => {
    if (free && freeFocus && width && height) setFreeView(openingView(freeFocus, width, height));
  }, [freeFocus]); // eslint-disable-line react-hooks/exhaustive-deps
  const mounted = width > 0 && height > 0;
  // As in the game, a click picks the unit under it, with Ctrl or Cmd every one like it in view, and a drag those
  // in its box; one on nothing lets go of them. The right button, Space and a drag, or a finger pan instead.
  useEffect(() => {
    const el = rootRef.current;
    if (!el || !stage) return undefined;
    let press = null;
    const hideBox = () => { if (selectBoxRef.current) selectBoxRef.current.hidden = true; };
    const down = (e) => {
      press = e.button === 0 && !spaceHeld.current ? { x: e.clientX, y: e.clientY, boxes: e.pointerType !== 'touch', boxing: false } : null;
    };
    const move = (e) => {
      if (!press?.boxes) return;
      if (!press.boxing) {
        if (Math.hypot(e.clientX - press.x, e.clientY - press.y) < DRAG_START_PX) return;
        press.boxing = true;
        el.setPointerCapture?.(e.pointerId);
      }
      const box = selectBoxRef.current;
      const rect = el.getBoundingClientRect();
      if (!box) return;
      const within = (v, most) => Math.max(0, Math.min(most, v));
      const x0 = within(Math.min(press.x, e.clientX) - rect.left, rect.width);
      const y0 = within(Math.min(press.y, e.clientY) - rect.top, rect.height);
      const x1 = within(Math.max(press.x, e.clientX) - rect.left, rect.width);
      const y1 = within(Math.max(press.y, e.clientY) - rect.top, rect.height);
      Object.assign(box.style, { left: `${x0}px`, top: `${y0}px`, width: `${x1 - x0}px`, height: `${y1 - y0}px` });
      box.hidden = false;
    };
    const up = (e) => {
      const p = press;
      press = null;
      hideBox();
      if (!p || !stage.current.pickAt) return;
      if (p.boxing) onSelectUnitsRef.current?.(stage.current.pickIn(p, { x: e.clientX, y: e.clientY }));
      else if (Math.hypot(e.clientX - p.x, e.clientY - p.y) < DRAG_START_PX) onSelectUnitsRef.current?.(stage.current.pickAt(e.clientX, e.clientY, e.metaKey || e.ctrlKey));
    };
    const cancel = () => {
      press = null;
      hideBox();
    };
    const onMenu = (e) => e.preventDefault();
    const isControl = (target) => target?.isContentEditable || ['input', 'textarea', 'select', 'button'].includes(String(target?.tagName || '').toLowerCase());
    const onKey = (e) => {
      if (e.code !== 'Space' || isControl(e.target)) return;
      e.preventDefault();
      spaceHeld.current = true;
    };
    const onKeyUp = (e) => { if (e.code === 'Space') spaceHeld.current = false; };
    const release = () => { spaceHeld.current = false; };
    el.addEventListener('pointerdown', down);
    el.addEventListener('pointermove', move);
    el.addEventListener('pointerup', up);
    el.addEventListener('pointercancel', cancel);
    el.addEventListener('contextmenu', onMenu);
    window.addEventListener('keydown', onKey);
    window.addEventListener('keyup', onKeyUp);
    window.addEventListener('blur', release);
    return () => {
      el.removeEventListener('pointerdown', down);
      el.removeEventListener('pointermove', move);
      el.removeEventListener('pointerup', up);
      el.removeEventListener('pointercancel', cancel);
      el.removeEventListener('contextmenu', onMenu);
      window.removeEventListener('keydown', onKey);
      window.removeEventListener('keyup', onKeyUp);
      window.removeEventListener('blur', release);
    };
  }, [mounted, stage]);
  // Panning and zooming the map leaves the event views for the reader's own camera, which then plays on.
  useEffect(() => {
    const el = rootRef.current;
    if (!el || !onFreeRef.current) return undefined;
    const frameRect = () => el.querySelector('.engine-snapshot-frame')?.getBoundingClientRect();
    const apply = (move) => {
      const g = gesture.current;
      // Taking over from Auto-cam starts where its camera is.
      const following = takeOverRef.current && stage?.current.camera ? clampView(stage.current.camera, g.width, g.height) : null;
      const base = following || (g.free && freeViewRef.current ? freeViewRef.current : startViewRef.current());
      const next = move(base, g);
      if (!g.free) onFreeRef.current?.(g.second);
      if (following) {
        takeOverRef.current();
        takeOverRef.current = null;
      }
      freeViewRef.current = next;
      setFreeView(next);
    };
    // A trackpad or a drag sends more moves than the screen shows frames: they add up and move the camera once
    // a frame, so each frame shows where the hand is rather than catching up.
    let owed = null;
    let panRaf = 0;
    const panBy = (dx, dy) => {
      owed = { dx: (owed?.dx || 0) + dx, dy: (owed?.dy || 0) + dy };
      if (panRaf) return;
      panRaf = requestAnimationFrame(() => {
        panRaf = 0;
        const { dx: x, dy: y } = owed;
        owed = null;
        const rect = frameRect();
        if (!rect?.width) return;
        apply((v, g) => panView(v, (x * v.w) / rect.width, (y * v.w) / rect.width, g.width, g.height));
      });
    };
    const guard = createScrollGuard();
    const onWheel = (e) => {
      const rect = frameRect();
      if (!rect?.width) return;
      const intent = wheelIntent(e);
      const page = document.scrollingElement;
      const pageDown = page.scrollTop + page.clientHeight < page.scrollHeight - 1;
      const layout = el.closest('.workflow-events-layout');
      const whose = guard({
        at: e.timeStamp,
        dx: e.deltaX,
        dy: e.deltaY,
        pinch: e.ctrlKey,
        docked: !layout || !pageDown || layout.getBoundingClientRect().top <= DOCKED_PX,
        pageUp: page.scrollTop > 0,
        pageDown,
        manual: gesture.current.free && !autoZoomRef.current,
        zooms: Boolean(autoZoomRef.current && intent.zoom),
      });
      if (whose === 'page') return;
      e.preventDefault();
      if (whose === 'held') {
        onScrollHeldRef.current?.();
        return;
      }
      if (autoZoomRef.current && intent.zoom) {
        autoZoomRef.current(intent.zoom);
        return;
      }
      if (intent.pan) {
        panBy(e.deltaX, e.deltaY);
        return;
      }
      apply((v, g) => {
        const perPx = v.w / rect.width;
        return zoomView(v, intent.zoom, v.x + (e.clientX - rect.left) * perPx, v.y + (e.clientY - rect.top) * perPx, g.width, g.height);
      });
    };
    lookAtRef.current = (pt) => apply((v, g) => clampView({ ...v, x: pt.x - v.w / 2, y: pt.y - v.h / 2 }, g.width, g.height));
    let drag = null;
    const down = (e) => {
      if (autoZoomRef.current) return;
      const pans = stage && e.pointerType !== 'touch' ? e.button === 2 || (e.button === 0 && spaceHeld.current) : e.button === 0;
      if (pans) drag = { x: e.clientX, y: e.clientY, moved: false, id: e.pointerId };
    };
    const move = (e) => {
      if (!drag) return;
      const dx = e.clientX - drag.x;
      const dy = e.clientY - drag.y;
      if (!drag.moved && Math.hypot(dx, dy) < DRAG_START_PX) return;
      if (!drag.moved) {
        drag.moved = true;
        el.setPointerCapture?.(drag.id);
      }
      drag.x = e.clientX;
      drag.y = e.clientY;
      panBy(-dx, -dy);
    };
    const up = () => { drag = null; };
    el.addEventListener('wheel', onWheel, { passive: false });
    el.addEventListener('pointerdown', down);
    el.addEventListener('pointermove', move);
    el.addEventListener('pointerup', up);
    el.addEventListener('pointercancel', up);
    return () => {
      cancelAnimationFrame(panRaf);
      el.removeEventListener('wheel', onWheel);
      el.removeEventListener('pointerdown', down);
      el.removeEventListener('pointermove', move);
      el.removeEventListener('pointerup', up);
      el.removeEventListener('pointercancel', up);
    };
  }, [mounted]);
  useEffect(() => {
    if (!free || autoCam || !onFreeRef.current) return undefined;
    const held = new Set();
    let raf = 0;
    let last = 0;
    const tick = (now) => {
      const dt = Math.min(50, now - last);
      last = now;
      let dx = 0;
      let dy = 0;
      held.forEach((key) => { dx += ARROW_PAN[key][0]; dy += ARROW_PAN[key][1]; });
      const v = freeViewRef.current;
      if (v && (dx || dy)) {
        const step = (v.w * ARROW_PAN_PER_SECOND * dt) / 1000;
        const next = panView(v, dx * step, dy * step, width, height);
        freeViewRef.current = next;
        setFreeView(next);
      }
      raf = held.size ? requestAnimationFrame(tick) : 0;
    };
    const onKey = (e) => {
      const step = ARROW_PAN[e.key];
      if (!step || e.metaKey || e.ctrlKey || e.altKey) return;
      const tag = String(e.target?.tagName || '').toLowerCase();
      if (e.target?.isContentEditable || tag === 'input' || tag === 'textarea' || tag === 'select') return;
      if (!freeViewRef.current) return;
      e.preventDefault();
      held.add(e.key);
      if (!raf) {
        last = performance.now() - 16;
        tick(performance.now());
      }
    };
    const onKeyUp = (e) => { held.delete(e.key); };
    const release = () => held.clear();
    window.addEventListener('keydown', onKey);
    window.addEventListener('keyup', onKeyUp);
    window.addEventListener('blur', release);
    return () => {
      cancelAnimationFrame(raf);
      window.removeEventListener('keydown', onKey);
      window.removeEventListener('keyup', onKeyUp);
      window.removeEventListener('blur', release);
    };
  }, [free, autoCam, width, height]);
  const view = free && freeView ? freeView : eventView;
  freeViewRef.current = freeView;
  startViewRef.current = () => clampView(clipCameras.current?.get(clipClock.current.second) || eventView || { x: 0, y: 0, w: width, h: width * 0.75 }, width, height);
  gesture.current = { free, view, second: clipClock.current.second >= 0 ? clipClock.current.second : second, width, height };
  // A clip waits for the creep of its moment (groundReady), so it never starts on bare ground and grows creep a moment later.
  if (groundSecond === second || unavailable) groundedKey.current = spanKey;
  const player = clip && clipSpan && Boolean(view) && capture ? {
    groundReady: groundedKey.current === spanKey,
    replayId,
    window: clipSpan,
    capture,
    focus: free ? null : fightFocus(event) || region,
    subject: free ? '' : clipSubject(event),
    overlay: free ? null : overlaySpec(event),
    short: free || !shortClip ? null : event,
    framing: free ? null : clipFraming(event),
    titleRoom: tagged && !free ? TITLE_ROOM_SHARE : 0,
    follow: !free && isFightEvent(event),
    autoCam: free ? autoCam : null,
    zoom: autoZoom,
    loop: !free && loop,
    creep: (free && liveCreep ? liveCreep.creep : snapshot?.creep) || null,
    streamUntil: free ? frameAt(Number(durationSeconds) || freeSpan.to) : 0,
    terrain: captureCrop,
    mapWidth: width,
    mapHeight: height,
  } : null;
  if (lastPlayer.current && lastPlayer.current.key !== spanKey) {
    const was = lastPlayer.current;
    const from = clipClock.current.from;
    const sought = free && isSeek(freeSecond, headFrame.current >= 0 ? secondAt(headFrame.current) : NaN);
    // The same stretch seen from elsewhere, like the next player's start, plays from its beginning.
    const again = !free && clipSpan?.from === from;
    startFrame.current = clipSpan && !sought && !again && headFrame.current > clipSpan.from && headFrame.current < clipSpan.to ? headFrame.current : 0;
    // An event that picks up where the game is plays straight on; one elsewhere in the game fades in over the
    // last. Unless it plays on, the last keeps its own clock to itself meanwhile, since it no longer tells where
    // the game is.
    const continuous = startFrame.current > 0 || (free && !sought);
    fadeIn.current = !continuous && !free;
    outgoing.current = was.ready && was.replayId === replayId ? {
      key: was.key,
      props: was.props,
      look: was.view,
      onFrame: (frame) => {
        headFrame.current = from + frame;
        const sec = Math.floor(secondAt(from + frame));
        if (continuous && sec !== clipClock.current.second) {
          clipClock.current.second = sec;
          onClipSecondRef.current?.(sec);
        }
      },
    } : null;
    lastPlayer.current = null;
  }
  if (player) lastPlayer.current = { key: spanKey, props: player, ready: Boolean(clip?.ready), replayId, view };
  const going = outgoing.current && outgoing.current.key !== spanKey ? outgoing.current : null;
  const hdShown = Boolean(clip?.ready || going);
  if (!width || !height) return null;
  // A player who left or stopped playing is marked where the event says: the snapshot of that very second
  // may no longer hold any of their bases.
  const leaveBases = leaveMarker ? (snapshot?.bases || []).filter((b) => b.player_id === leaveMarker.playerID && (b.polygon || []).length >= 3) : [];
  const leaveBase = leaveBases.find((b) => b.kind === 'main') || leaveBases[0] || null;
  const leavePoint = engine?.point || (leaveBase ? polygonCentroid(leaveBase.polygon) : event?.base?.center || null);
  const showZoomed = Boolean(view);
  // Terrain, then creep on the floor, then minerals and geysers, then everything else.
  const crop = showZoomed ? terrainCrop(replayId, view, width, height) : null;
  const color = (id) => colorByPlayerId?.get(id) || '#e2e8f0';
  const still = !spanKey || Boolean(clip?.failed);
  // The mark goes up as the player leaves, not over the seconds of the clip before it.
  const leaveDue = still || (Boolean(clip?.ready) && playedSecond >= (Number(event?.second) || 0));
  // Under a clip the still map's own units may keep loading, which nobody sees: only a wait with nothing to watch shows.
  const waiting = still ? loadingExact : Boolean(clip?.loading) && !going;
  // Bars and icons keep a readable size on screen whether the view is a base or the whole map.
  const uiScale = showZoomed ? Math.max(1, view.w / 1100) : Math.max(2.5, width / 1100);
  const segmentsId = `${ids}-seg`;
  const creepId = `${ids}-creep`;
  const warpId = `${ids}-warp`;
  const focusId = `${ids}-focus`;


  // place puts an image so its anchor lands on (x, y), at the given map-pixel scale.
  const place = (m, x, y, scale) => ({
    x: x - m.ax * SPRITE_SCALE * scale,
    y: y - m.ay * SPRITE_SCALE * scale,
    w: m.w * SPRITE_SCALE * scale,
    h: m.h * SPRITE_SCALE * scale,
  });

  // The game draws shadows first, then everything on the ground from north to south, then flyers.
  const shadows = [];
  const ground = [];
  const air = [];
  (snapshot?.buildings || []).forEach((b, i) => {
    const m = metricOf(metricKey(b.unit_type, false)) || FALLBACK_METRIC;
    const lift = b.lifted ? LIFT_HEIGHT : 0;
    const box = place(m, b.x, b.y - lift, 1);
    if (m.shadow) {
      const sb = place(m.shadow, b.x, b.y, 1);
      shadows.push(<image key={`bs-${i}`} href={getUnitIcon(b.unit_type, { shadow: true })} x={sb.x} y={sb.y} width={sb.w} height={sb.h} preserveAspectRatio="none" />);
    }
    const lit = highlighted.buildings.has(i);
    const building = b.progress != null;
    const title = building ? t('snapshot.underConstruction', { unit: b.unit_type }) : b.unit_type;
    (b.lifted ? air : ground).push({
      y: b.y,
      node: (
        <g key={`b-${i}`}>
          <Sprite
            href={getUnitIcon(b.unit_type, { color: color(b.player_id) })}
            x={box.x}
            y={box.y}
            w={box.w}
            h={box.h}
            filter={building ? `url(#${warpId})` : undefined}
            title={title}
            className={lit ? 'engine-hl-glow' : undefined}
          />
          {building ? (
            <ProgressBar cx={b.x} top={b.y + b.h / 2 + 2 * uiScale} width={Math.min(b.w * 0.8, 110 * uiScale)} progress={b.progress} scale={uiScale} segmentsId={segmentsId} />
          ) : null}
        </g>
      ),
    });
  });

  (snapshot?.units || []).forEach((u, i) => {
    const m = metricOf(metricKey(u.unit_type, u.burrowed)) || FALLBACK_METRIC;
    const box = place(m, u.x, u.y, 1);
    const variant = variantOf(u.unit_type, u.burrowed);
    const burrowedLook = u.burrowed && !variant;
    const lit = highlighted.units.has(i);
    if (m.shadow && !burrowedLook) {
      const sb = place(m.shadow, u.x, u.y, 1);
      shadows.push(<image key={`us-${i}`} href={getUnitIcon(u.unit_type, { shadow: true, variant })} x={sb.x} y={sb.y} width={sb.w} height={sb.h} preserveAspectRatio="none" />);
    }
    (FLYERS.has(spriteKeyOf(u.unit_type)) ? air : ground).push({
      y: u.y,
      node: (
        <Sprite
          key={`u-${i}`}
          href={getUnitIcon(u.unit_type, { color: color(u.player_id), variant })}
          x={box.x}
          y={box.y}
          w={box.w}
          h={box.h}
          opacity={burrowedLook ? 0.45 : 1}
          title={u.unit_type}
          className={lit ? 'engine-hl-glow' : undefined}
        />
      ),
    });
  });
  const byY = (a, b) => a.y - b.y;
  ground.sort(byY);
  air.sort(byY);
  const nukePoint = event?.type === 'nuke' && engine?.point ? engine.point : null;
  const insightPath = Array.isArray(event?.path) ? event.path : [];
  const pathNumbered = event?.type === 'elevator';
  const pathMaelstrom = event?.type === 'maelstrom';
  const pathColor = color(event?.actor?.player_id);
  const ghost = nukePoint ? nukeGhost(snapshot?.units, event?.actor?.player_id, nukePoint) : null;

  const progressBar = clip?.ready && React.isValidElement(progress) ? React.cloneElement(progress, { loop: { from: clip.from, to: clip.to } }) : progress;
  const body = (
    <div className={`engine-snapshot${onFree ? ' engine-snapshot--movable' : ''}${free ? ' engine-snapshot--free' : ''}${hdShown ? ' engine-snapshot--hd' : ''}${paused && player ? ' engine-snapshot--paused' : ''}`} ref={rootRef}>
      <GameMap
        className={`engine-snapshot-frame${frameClassName ? ` ${frameClassName}` : ''}`}
        mapUrl={mapUrl}
        mapWidth={width}
        mapHeight={height}
        view={showZoomed ? view : null}
        detail={crop}
        maxHeight={maxHeight}
        alt={mapAlt}
        mapLayers={(
          <>
            <defs>
              <pattern id={segmentsId} width={4 * uiScale} height={8} patternUnits="userSpaceOnUse">
                <rect width={3 * uiScale} height={8} fill="#38d13c" />
                <rect width={3 * uiScale} height={2 * uiScale} fill="#9cf59a" />
              </pattern>
              {creep && !tileset ? <CreepDefs id={creepId} width={width} height={height} /> : null}
              <filter id={warpId} colorInterpolationFilters="sRGB">
                <feColorMatrix type="matrix" values="0.25 0.25 0.1 0 0.12  0.3 0.35 0.15 0 0.25  0.35 0.4 0.25 0 0.45  0 0 0 0.85 0" />
              </filter>
              {focus ? (
                <radialGradient
                  id={focusId}
                  gradientUnits="userSpaceOnUse"
                  cx={0}
                  cy={0}
                  r={1}
                  gradientTransform={`translate(${focus.x + focus.w / 2} ${focus.y + focus.h / 2}) scale(${focus.w * 0.75 + 2 * TILE} ${focus.h * 0.75 + 2 * TILE})`}
                >
                  <stop offset="0.55" stopColor="#05070c" stopOpacity="0" />
                  <stop offset="1" stopColor="#05070c" stopOpacity="0.5" />
                </radialGradient>
              ) : null}
            </defs>
            {creep && tileset ? <CreepTiles id={creepId} creep={snapshot.creep} path={creep} edgesWidth={showZoomed ? edgesWidth : 0} /> : null}
            {creep && !tileset ? <path d={creep} fill="#000" filter={`url(#${creepId})`} opacity={0.92} /> : null}
            {crop ? <image href={crop.resourcesUrl} x={crop.x} y={crop.y} width={crop.w} height={crop.h} preserveAspectRatio="none" /> : null}
            {shadows}
            {ground.map((g) => g.node)}
            {air.map((a) => a.node)}
            {overlay}
            {focus ? <rect className="engine-focus-dim" width={width} height={height} fill={`url(#${focusId})`} /> : null}

            {ghost ? (
              <g className="engine-nuke-ghost" pointerEvents="none">
                <line x1={ghost.x} y1={ghost.y} x2={nukePoint.x} y2={nukePoint.y} stroke="#ff2b2b" strokeOpacity={0.7} strokeWidth={2 * uiScale} strokeDasharray={`${6 * uiScale} ${5 * uiScale}`} />
                <circle className="engine-nuke-ghost-ring" cx={ghost.x} cy={ghost.y} r={Math.max(24, 18 * uiScale)} strokeWidth={3 * uiScale} />
              </g>
            ) : null}
            {nukePoint ? (
              <g className={`engine-nuke-target${event?.result === 'cancelled' || event?.result === 'ghost_killed' ? ' engine-nuke-target--failed' : ''}`} pointerEvents="none">
                <circle className="engine-nuke-target-wave" cx={nukePoint.x} cy={nukePoint.y} r={24 * uiScale} strokeWidth={4 * uiScale} />
                <circle cx={nukePoint.x} cy={nukePoint.y} r={24 * uiScale} fill="#ff1a1a" fillOpacity={0.3} />
                <circle cx={nukePoint.x} cy={nukePoint.y} r={12 * uiScale} fill="#ff1a1a" stroke="#fff" strokeWidth={2.5 * uiScale} />
              </g>
            ) : null}
            {insightPath.length > 0 ? (
              <g className="engine-insight-path" pointerEvents="none">
                {pathNumbered && insightPath.length > 1 ? (
                  <polyline
                    points={insightPath.map((p) => `${p.x},${p.y}`).join(' ')}
                    fill="none"
                    stroke={pathColor}
                    strokeOpacity={0.8}
                    strokeWidth={2.5 * uiScale}
                    strokeDasharray={`${7 * uiScale} ${5 * uiScale}`}
                  />
                ) : null}
                {insightPath.map((p, i) => (pathNumbered ? (
                  <g key={`hop-${i}`}>
                    <circle cx={p.x} cy={p.y} r={11 * uiScale} fill={pathColor} stroke="#fff" strokeWidth={2 * uiScale} />
                    <text x={p.x} y={p.y} fontSize={12 * uiScale}>{i + 1}</text>
                  </g>
                ) : pathMaelstrom ? (
                  <g key={`maelstrom-${i}`} className="engine-maelstrom" transform={`translate(${p.x} ${p.y})`}>
                    <circle r={MAELSTROM_RADIUS} />
                    <path d={MAELSTROM_SWIRL} />
                  </g>
                ) : (
                  <path
                    key={`kill-${i}`}
                    d={`M${p.x - 5 * uiScale},${p.y - 5 * uiScale}L${p.x + 5 * uiScale},${p.y + 5 * uiScale}M${p.x + 5 * uiScale},${p.y - 5 * uiScale}L${p.x - 5 * uiScale},${p.y + 5 * uiScale}`}
                    stroke="#ff3b3b"
                    strokeOpacity={0.55}
                    strokeWidth={2 * uiScale}
                    strokeLinecap="round"
                  />
                )))}
              </g>
            ) : null}
          </>
        )}
      >
        {going ? <HdClipPlayer key={going.key} {...going.props} view={view} look={going.look} paused={paused} muted={muted} stage={stage} selected={selectedUnits} buildingCounts={buildingCounts} cancelledResearch={cancelledResearch} maxedOut={maxedOut} gamePlayers={gamePlayers} fogPlayers={fogPlayers} onFrame={going.onFrame} /> : null}
        {player ? <HdClipPlayer key={spanKey} {...player} view={view} paused={paused} muted={muted} stage={stage} selected={selectedUnits} buildingCounts={buildingCounts} cancelledResearch={cancelledResearch} maxedOut={maxedOut} gamePlayers={gamePlayers} fogPlayers={fogPlayers} opener={free ? null : opener} startFrame={startFrame.current} fade={fadeIn.current && Boolean(going)} {...clipCallbacks} /> : null}
        {leaveMarker && leavePoint && leaveDue && !free ? (
          <div className="workflow-event-map-leave-marker" style={{ left: `${(leavePoint.x / width) * 100}%`, top: `${(leavePoint.y / height) * 100}%` }}>
            <div
              className="engine-leave-marker"
              style={{ transform: `translateX(${leavePoint.x < width * 0.15 ? '50%' : leavePoint.x > width * 0.85 ? '-50%' : '0'})` }}
            >
              <span className="workflow-event-map-leave-emoji" role="img" aria-label={leaveMarker.label}>{leaveMarker.emoji}</span>
              <span className="workflow-event-map-leave-name map-pill" style={{ borderColor: leaveMarker.color }}>
                <span className="map-pill-dot" style={{ background: leaveMarker.color }} />
                {leaveMarker.name}
              </span>
            </div>
          </div>
        ) : null}
      </GameMap>
      {stage ? <div className="unit-select-box" ref={selectBoxRef} hidden /> : null}
      {title && centerTitle && !free ? <div className="engine-title engine-title--center">{title}</div> : null}
      {title && !centerTitle && !free ? <div className="engine-title engine-title--tag">{title}</div> : null}
      {screen ? null : progressBar}
      {waiting ? <div className="engine-loading" role="status" aria-label={t('snapshot.loading')} title={t('snapshot.loading')} /> : null}
    </div>
  );
  if (!screen) return body;
  // A whole map is squarer than the zoomed views, so it sits in a screen of fixed shape over a blur of itself.
  return (
    <div className="engine-snapshot-screen" ref={screenRef} style={backdrop ? { '--screen-backdrop': backdrop } : undefined}>
      {body}
      {progressBar}
      {closing}
    </div>
  );
}
