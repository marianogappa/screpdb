// Draws, mixes and encodes highlight videos in the browser: the clips' frames with the game's HD art, their
// sounds and an optional music track, into an MP4 file.
import { ArrayBufferTarget, Muxer } from 'mp4-muxer';
import { api } from '../api';
import { fetchAnim, uploadAnim } from './hdArt';
import { createRenderer, drawFrame, loadTerrain } from './hdRender';
import { overlaySpec, tollAt, tollIcon } from './clipOverlay';
import { calloutsAt, calloutsIn } from './unitCallouts';
import { calloutIcon } from './calloutText';
import { openerSpot } from './openerCard';
import { getResourceIcon, getUnitIcon } from './gameAssets';
import { fallOf, fitPlan, heldView, shortPlace, shortPlan, shortSecond } from './clipShorten';
import { CLIP_SECONDS, LEAST_GROWTH } from './reelBudget';
import { FRAME_MS, cameraTrack, captureView, clipSubject, clipWindow, fetchClip, fightFocus, framedActions, lerpView, clipFraming } from './hdClip';
import { MUSIC_DUCKED, MUSIC_LEVEL, SFX_LEVEL, loadSound, soundMix } from './hdSound';
import { ASPECTS, CLOSEST, FPS, bitrate, clipPlace, layersAt, shapedView, titleAlpha, titleSpan } from './reel';
import { CLIP_CAPTURE, eventRegion, terrainCrop } from '../components/EngineSnapshotMap';

const SAMPLE_RATE = 48000;
const QUIETEST = 0.04;
const SAME_SOUND_S = 0.09;
const MOST_VOICES = 12;
// The mix is scaled down, never up, to just below clipping.
const PEAK = 0.95;
const DUCK_STEP = 0.05;
const MUSIC_FADE_IN = 1;
const MUSIC_FADE_OUT = 2;
const KEY_FRAME_SECONDS = 2;
const WHIP_GHOSTS = [-0.06, -0.03, 0.03, 0.06];
const TITLE_ROOM = 0.1;

export const canExport = () => typeof window !== 'undefined' && 'VideoEncoder' in window && 'OfflineAudioContext' in window;

const clipData = new Map();

const sourceKey = (src) => `${src.replayId}:${src.event.type}:${src.event.second}:${src.event.actor?.player_id ?? ''}`;

// loadClipData is what a clip needs that is the same at any size: its frames, sounds and camera. Kept for
// the page's life, so the preview and the export, or a second export, do not fetch it again.
// loadTollImage is the picture a play's total is counted with in exports, or null for the skull (also when
// it fails to load: the total still shows).
function loadTollImage(spec) {
  const url = tollIcon(spec);
  if (!url) return Promise.resolve(null);
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = url;
  });
}

export function loadClipData(src) {
  const key = sourceKey(src);
  if (!clipData.has(key)) {
    clipData.set(key, (async () => {
      const { replayId, event, mapW, mapH } = src;
      const region = eventRegion(event, mapW, mapH, true);
      const span = clipWindow(event);
      if (!region || !span) throw new Error('no clip');
      const side = Math.max(region.w, region.h);
      const square = { x: region.x + region.w / 2 - side / 2, y: region.y + region.h / 2 - side / 2, w: side, h: side };
      // Square, so a tall camera can step back as far around the fighting as a wide one.
      const capture = captureView(square, mapW, mapH, CLIP_CAPTURE);
      const clip = await fetchClip(replayId, { ...span, view: capture, focus: fightFocus(event) || region, subject: clipSubject(event) });
      if (!clip.frames.length) throw new Error('no clip');
      const second = event.engine?.snapshot_second ?? event.second;
      const snapshot = await snapshotWithRetries(replayId, second);
      const framing = clipFraming(event);
      const actions = framedActions(clip.actions, clip.from, framing, fallOf(event, clip));
      const cameras = {};
      const narrowest = {};
      for (const shape of Object.keys(ASPECTS)) {
        const shown = shapedView(region, ASPECTS[shape], mapW, mapH);
        const closest = Math.max(CLOSEST[shape], framing?.closest || 0);
        const plain = cameraTrack(actions, shown, capture, 0, closest);
        cameras[shape] = { plain, titled: cameraTrack(actions, shown, capture, TITLE_ROOM, closest) };
        narrowest[shape] = Math.min(...plain.map((v) => v.w));
      }
      const plan = shortPlan(event, clip);
      const seconds = (clip.frames.length * FRAME_MS) / 1000;
      return {
        clip,
        frames: clip.frames.length,
        seconds,
        crop: terrainCrop(replayId, capture, mapW, mapH),
        creep: snapshot?.creep || null,
        cameras,
        narrowest,
        plan,
        cut: (plan?.seconds ?? seconds) > CLIP_SECONDS ? fitPlan(event, clip, plan, CLIP_SECONDS) : plan,
        capture,
        tollImage: await loadTollImage(overlaySpec(event)),
        calloutImages: await loadCalloutImages(clip),
        stock: await loadStock(replayId, clip),
        stockImages: await loadStockImages(src.players),
        opener: src.opener ? { ...src.opener, spot: openerSpot(clip, src.opener.point), image: await loadImage(src.opener.icon) } : null,
      };
    })());
    clipData.get(key).catch(() => clipData.delete(key));
  }
  return clipData.get(key);
}

const loadImage = (url) => new Promise((resolve) => {
  if (!url) return resolve(null);
  const img = new Image();
  img.onload = () => resolve(img);
  img.onerror = () => resolve(null);
  img.src = url;
});

const SUPPLY_UNIT = { terran: 'Supply Depot', protoss: 'Pylon', zerg: 'Overlord' };
const stockIcons = (race) => ({ minerals: getResourceIcon('minerals', race), gas: getResourceIcon('gas', race), supply: getUnitIcon(SUPPLY_UNIT[race] || 'Supply Depot') });

// loadStock is each player's minerals, gas and supply for every second of a clip, as the details beside the
// Replay Viewer show them, keyed by second and then player. A clip without them still plays, with names only.
async function loadStock(replayId, clip) {
  const from = Math.floor((clip.from * FRAME_MS) / 1000);
  const to = Math.ceil(((clip.from + clip.frames.length) * FRAME_MS) / 1000);
  try {
    const r = await fetch(`/api/custom/games/${encodeURIComponent(replayId)}/moment?from=${from}&to=${to}`);
    if (!r.ok) return null;
    const data = await r.json();
    return new Map((data.seconds || []).map((s) => [s.second, new Map((s.players || []).map((p) => [p.player_id, p]))]));
  } catch {
    return null;
  }
}

async function loadStockImages(players) {
  const urls = [...new Set((players || []).flatMap((p) => Object.values(stockIcons(p.race))).filter(Boolean))];
  const images = await Promise.all(urls.map(loadImage));
  return new Map(urls.map((url, i) => [url, images[i]]).filter(([, img]) => img));
}

// loadCalloutImages fetches the icons of a clip's callouts before it is drawn, as a video frame cannot wait.
async function loadCalloutImages(clip) {
  const urls = [...new Set(calloutsIn(clip).map(calloutIcon).filter(Boolean))];
  const images = new Map();
  await Promise.all(urls.map((url) => new Promise((resolve) => {
    const img = new Image();
    img.onload = () => { images.set(url, img); resolve(); };
    img.onerror = () => resolve();
    img.src = url;
  })));
  return images;
}

const SNAPSHOT_TRIES = 3;

// snapshotWithRetries is the moment's snapshot, for its creep: a video must never be drawn on bare ground.
async function snapshotWithRetries(replayId, second) {
  for (let i = 1; ; i += 1) {
    try {
      return await api.getEngineSnapshot(replayId, second, { exact: true });
    } catch (err) {
      if (i >= SNAPSHOT_TRIES) throw err;
    }
  }
}

// createStage is a canvas the video is drawn on at one size, with the GPU textures its clips need.
export function createStage(width, height, { export: exporting = false } = {}) {
  const glCanvas = document.createElement('canvas');
  glCanvas.width = width;
  glCanvas.height = height;
  const renderer = createRenderer(glCanvas, true);
  if (!renderer) return null;
  const out = document.createElement('canvas');
  out.width = width;
  out.height = height;
  const art = new Map();
  const loading = new Map();
  const grounds = new Map();
  const ready = new Map();
  const loadArt = (id) => {
    if (!loading.has(id)) {
      loading.set(id, fetchAnim(id).then((anim) => { if (anim) art.set(id, { anim, tex: uploadAnim(renderer.gl, anim) }); }));
    }
    return loading.get(id);
  };
  return {
    width,
    height,
    glCanvas,
    renderer,
    out,
    // A canvas kept in memory, as an export reads every frame back, which costs many times more from one on the GPU.
    ctx: out.getContext('2d', { willReadFrequently: exporting }),
    art,
    // bind readies a clip's art and ground on this stage; ground is then that ground, or null before.
    bind: async (data) => {
      await Promise.all(data.clip.images.map(loadArt));
      if (!grounds.has(data)) grounds.set(data, loadTerrain(renderer.gl, data.crop, data.creep));
      ready.set(data, await grounds.get(data));
    },
    ground: (data) => ready.get(data),
    dispose: () => renderer.gl.getExtension('WEBGL_lose_context')?.loseContext(),
  };
}

// cutTo is an item's cut to about seconds, null when its whole clip fits.
export function cutTo(item, seconds) {
  const { plan, clip, cut } = item.data;
  if (Math.abs((cut?.seconds ?? item.data.seconds) - seconds) < 0.1) return cut;
  return fitPlan(item.event, clip, plan, seconds);
}

// cutOf is the cut an item plays: the reel's own for it, else its usual one, or null when it plays in full.
const cutOf = (item) => {
  if (item.longer) return null;
  return item.cut === undefined ? item.data.cut : item.cut;
};

const cutSeconds = (data, cut) => cut?.seconds ?? data.seconds;

// itemSeconds is how long an item's clip lasts in its cut, before its trims.
export const itemSeconds = (item) => cutSeconds(item.data, cutOf(item));

// otherSeconds is how long an item would last switched between its cut and its whole clip, or 0 when it has
// nothing more to show.
export function otherSeconds(item) {
  if (!item.data) return 0;
  const cut = cutSeconds(item.data, cutOf({ ...item, longer: false }));
  if (item.data.seconds - cut < LEAST_GROWTH) return 0;
  return item.longer ? cut : item.data.seconds;
}

// itemPlace is where second local of an item's trimmed clip falls: the frame, how far along, and the black of
// a short cut's join.
export function itemPlace(item, local) {
  const cut = cutOf(item);
  if (cut) return shortPlace(cut, item.trimIn + local);
  return { ...clipPlace(local, item.trimIn, item.data.frames, FRAME_MS), black: 0 };
}

// itemSecond is when a clip frame plays in an item's cut, before its trims, or null when the cut skips it.
const itemSecond = (item, frame) => {
  const cut = cutOf(item);
  return cut ? shortSecond(cut, frame) : (frame * FRAME_MS) / 1000;
};

const shapeOf = (stage) => (stage.height > stage.width ? 'portrait' : 'landscape');

const cameraOf = (item, frame, along, titled, shape) => {
  const tracks = item.data.cameras[shape];
  const track = titled && item.title?.trim() ? tracks.titled : tracks.plain;
  const view = lerpView(track[frame], along > 0 ? track[frame + 1] : null, along);
  return heldView(cutOf(item), frame, view, item.data.capture);
};

function wrapLines(ctx, text, maxWidth) {
  const lines = [];
  let line = '';
  for (const word of String(text).split(/\s+/)) {
    const next = line ? `${line} ${word}` : word;
    if (line && ctx.measureText(next).width > maxWidth) {
      lines.push(line);
      line = word;
    } else {
      line = next;
    }
  }
  if (line) lines.push(line);
  return lines.slice(0, 3);
}

// roundRect traces a box with its corners rounded by r: one radius, or top left, top right, bottom right
// and bottom left.
function roundRect(ctx, x, y, w, h, r) {
  const [tl, tr, br, bl] = Array.isArray(r) ? r : [r, r, r, r];
  ctx.beginPath();
  ctx.moveTo(x + tl, y);
  ctx.arcTo(x + w, y, x + w, y + h, tr);
  ctx.arcTo(x + w, y + h, x, y + h, br);
  ctx.arcTo(x, y + h, x, y, bl);
  ctx.arcTo(x, y, x + w, y, tl);
  ctx.closePath();
}

const unitOf = (stage) => Math.min(stage.width, stage.height) / 1080;

// drawTitle draws the title as the Replay Viewer tags its events: capitals on a dark plate with a green edge.
function drawTitle(stage, text, alpha) {
  if (!text?.trim() || alpha <= 0) return;
  const { ctx, width } = stage;
  const u = unitOf(stage);
  const size = Math.round(30 * u);
  ctx.save();
  ctx.globalAlpha = alpha;
  ctx.font = `650 ${size}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  if ('letterSpacing' in ctx) ctx.letterSpacing = `${(0.05 * size).toFixed(1)}px`;
  const padX = 20 * u;
  const padY = 13 * u;
  const edge = 5 * u;
  const margin = 30 * u;
  const lines = wrapLines(ctx, String(text).toUpperCase(), width * (stage.height > width ? 0.86 : 0.62) - 2 * padX - edge);
  const w = Math.max(...lines.map((l) => ctx.measureText(l).width)) + 2 * padX + edge;
  const lineH = size * 1.3;
  const h = lines.length * lineH + 2 * padY - (lineH - size);
  // A tall video keeps its top for the players, so its title sits low, clear of the total and the watermark.
  const top = stage.height > width ? stage.height - 140 * u - h : margin;
  ctx.fillStyle = 'rgba(5, 7, 10, 0.74)';
  roundRect(ctx, margin, top, w, h, [0, 12 * u, 12 * u, 0]);
  ctx.fill();
  ctx.fillStyle = '#38d13c';
  ctx.fillRect(margin, top, edge, h);
  ctx.fillStyle = '#ffffff';
  ctx.textBaseline = 'top';
  lines.forEach((l, i) => ctx.fillText(l, margin + edge + padX, top + padY + i * lineH));
  ctx.restore();
}

// drawWatermark is the band along the bottom every video carries: Blizzard's notice on the left, screpdb's
// name and version on the right, on one line, smaller when a narrow video needs it. A dark band under the
// text keeps it readable on any ground.
function drawWatermark(stage, left, right) {
  const { ctx, width, height } = stage;
  const u = unitOf(stage);
  const margin = 22 * u;
  const gap = 24 * u;
  let size = Math.round(17 * u);
  ctx.save();
  const font = () => { ctx.font = `500 ${size}px system-ui, -apple-system, "Segoe UI", sans-serif`; };
  font();
  const room = width - 2 * margin - gap;
  const need = ctx.measureText(left).width + ctx.measureText(right).width;
  if (need > room) {
    size = Math.max(8, Math.floor((size * room) / need));
    font();
  }
  const band = size * 3.2;
  const g = ctx.createLinearGradient(0, height - band, 0, height);
  g.addColorStop(0, 'rgba(0, 0, 0, 0)');
  g.addColorStop(1, 'rgba(0, 0, 0, 0.72)');
  ctx.fillStyle = g;
  ctx.fillRect(0, height - band, width, band);
  ctx.fillStyle = 'rgba(255, 255, 255, 0.9)';
  ctx.shadowColor = 'rgba(0, 0, 0, 0.9)';
  ctx.shadowBlur = 4 * u;
  ctx.textBaseline = 'alphabetic';
  ctx.textAlign = 'left';
  ctx.fillText(left, margin, height - margin);
  ctx.textAlign = 'right';
  ctx.fillText(right, width - margin, height - margin);
  ctx.restore();
}

// The total flashes red this long after the play kills again, as the Replay Viewer's does.
const BADGE_FLASH_FRAMES = 8;

// drawBadges draws the play's total over a clip drawn at x.
function drawBadges(stage, item, frame, alpha, x) {
  const spec = overlaySpec(item.event);
  if (!spec || alpha <= 0) return;
  const { clip, tollImage } = item.data;
  const toll = tollAt(clip, spec, frame);
  if (toll) drawToll(stage, toll, tollAt(clip, spec, frame - BADGE_FLASH_FRAMES) < toll, alpha, x, tollImage);
}

// drawToll is the play's total in the bottom right corner, above the watermark.
function drawToll(stage, toll, fresh, alpha, x, image) {
  const { ctx, width, height } = stage;
  const u = unitOf(stage);
  const size = Math.round(32 * u);
  const h = Math.round(size * 1.35);
  const icon = size * 0.8;
  const pad = size * 0.45;
  ctx.save();
  ctx.font = `700 ${size}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  ctx.textBaseline = 'middle';
  const text = String(toll);
  const w = Math.round(pad * 2.4 + icon + ctx.measureText(text).width);
  const bx = x + width - 30 * u - w;
  const by = height - 70 * u - h;
  ctx.globalAlpha = alpha;
  ctx.fillStyle = fresh ? 'rgba(196, 58, 46, 0.95)' : 'rgba(12, 14, 20, 0.78)';
  roundRect(ctx, bx, by, w, h, h / 2);
  ctx.fill();
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.18)';
  ctx.lineWidth = Math.max(1, u);
  ctx.stroke();
  if (image) ctx.drawImage(image, bx + pad, by + (h - icon) / 2, icon, icon);
  else drawSkull(ctx, bx + pad + icon / 2, by + h / 2, icon);
  ctx.fillStyle = '#f2efe9';
  ctx.fillText(text, bx + pad * 1.6 + icon, by + h / 2 + u);
  ctx.restore();
}

function drawSkull(ctx, cx, cy, s) {
  const r = s * 0.36;
  ctx.fillStyle = '#e8e6e3';
  ctx.beginPath();
  ctx.arc(cx, cy - s * 0.08, r, 0, Math.PI * 2);
  ctx.fill();
  ctx.fillRect(cx - r * 0.62, cy, r * 1.24, s * 0.4);
  ctx.fillStyle = '#0c0e14';
  ctx.beginPath();
  ctx.arc(cx - r * 0.42, cy - s * 0.06, r * 0.26, 0, Math.PI * 2);
  ctx.arc(cx + r * 0.42, cy - s * 0.06, r * 0.26, 0, Math.PI * 2);
  ctx.fill();
}

const rgbCss = (rgb, alpha = 1) => (rgb ? `rgba(${Math.round(rgb[0] * 255)}, ${Math.round(rgb[1] * 255)}, ${Math.round(rgb[2] * 255)}, ${alpha})` : `rgba(226, 232, 240, ${alpha})`);

// Columns of the scoreboard hold this many digits from the start, so a player's row stays put as numbers grow.
const STOCK_DIGITS = 5;
const SUPPLY_DIGITS = 3;

// digitWidth is the room one digit takes, as wide as the widest of them.
const digitWidth = (ctx) => Math.max(...[...'0123456789'].map((d) => ctx.measureText(d).width));

// drawDigits writes a number a digit to a cell, so none moves as another changes, its last one ending at right.
function drawDigits(ctx, text, right, y, cell) {
  ctx.textAlign = 'center';
  [...text].forEach((d, i) => ctx.fillText(d, right - (text.length - i - 0.5) * cell, y));
  ctx.textAlign = 'left';
}

// drawScoreboard is the observer panel in the top right corner of StarCraft broadcasts: each player's name in
// their colour with their minerals, gas and supply, in both shapes.
function drawScoreboard(stage, item, frame, alpha, x) {
  const players = item.players || [];
  const { clip, stock, stockImages } = item.data;
  if (!players.length || alpha <= 0) return;
  const { ctx, width } = stage;
  const u = unitOf(stage);
  const second = Math.floor(((clip.from + frame) * FRAME_MS) / 1000);
  const at = stock?.get(second) || stock?.get(second - 1);
  const rows = players.filter((p) => clip.slots?.has(Number(p.id))).map((p) => ({
    name: p.name,
    color: rgbCss(clip.colors[clip.slots.get(Number(p.id))]),
    icons: stockIcons(p.race),
    stock: at?.get(p.id) || at?.get(Number(p.id)) || null,
  }));
  if (!rows.length) return;
  const size = Math.round(21 * u);
  const lineH = size * 1.32;
  const padX = size * 0.6;
  const padY = size * 0.32;
  const icon = size * 0.95;
  const iconGap = size * 0.3;
  const colGap = size * 0.9;
  const frameW = Math.max(1.5, 2 * u);
  const margin = 24 * u;
  const font = (weight, px) => { ctx.font = `${weight} ${px}px system-ui, -apple-system, "Segoe UI", sans-serif`; };
  const numbers = (r) => (r.stock ? [
    ['minerals', String(r.stock.minerals ?? 0)],
    ['gas', String(r.stock.gas ?? 0)],
    ['supply', String(Math.floor((r.stock.supply_used ?? 0) / 2)), String(Math.floor((r.stock.supply_max ?? 0) / 2))],
  ] : []);
  ctx.save();
  ctx.globalAlpha = alpha;
  ctx.textBaseline = 'middle';
  font(700, size);
  const nameW = Math.min(width * 0.3, Math.max(...rows.map((r) => ctx.measureText(r.name).width)));
  font(600, size);
  const cell = digitWidth(ctx);
  const slash = ctx.measureText(' / ').width;
  const lead = icon + iconGap;
  const cols = stock?.size ? [lead + STOCK_DIGITS * cell, lead + STOCK_DIGITS * cell, lead + 2 * SUPPLY_DIGITS * cell + slash] : [];
  const statsW = cols.reduce((a, b) => a + b + colGap, 0);
  const w = nameW + statsW + 2 * padX;
  const h = rows.length * lineH + 2 * padY;
  const bx = x + width - margin - w;
  const by = margin;
  // The observer panel of StarCraft: Remastered broadcasts, a navy plate in a thin dark red frame.
  ctx.fillStyle = 'rgba(8, 11, 26, 0.86)';
  ctx.fillRect(bx, by, w, h);
  ctx.lineWidth = frameW;
  ctx.strokeStyle = '#5b1d1d';
  ctx.strokeRect(bx + frameW / 2, by + frameW / 2, w - frameW, h - frameW);
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.08)';
  ctx.lineWidth = Math.max(1, u);
  ctx.strokeRect(bx + frameW * 1.5, by + frameW * 1.5, w - frameW * 3, h - frameW * 3);
  rows.forEach((r, i) => {
    const cy = by + padY + lineH * (i + 0.5);
    font(700, size);
    ctx.lineWidth = size * 0.16;
    ctx.strokeStyle = 'rgba(0, 0, 0, 0.8)';
    ctx.strokeText(r.name, bx + padX, cy, nameW);
    ctx.fillStyle = r.color;
    ctx.fillText(r.name, bx + padX, cy, nameW);
    font(600, size);
    ctx.fillStyle = '#e2e8f0';
    let cx = bx + padX + nameW + colGap;
    numbers(r).forEach(([kind, text, most], c) => {
      const image = stockImages?.get(r.icons[kind]);
      if (image) ctx.drawImage(image, cx, cy - icon / 2, icon, icon);
      const right = cx + lead + (most ? SUPPLY_DIGITS : STOCK_DIGITS) * cell;
      drawDigits(ctx, text, right, cy + u, cell);
      if (most) {
        ctx.fillText(' / ', right, cy + u);
        drawDigits(ctx, most, right + slash + most.length * cell, cy + u, cell);
      }
      cx += cols[c] + colGap;
    });
  });
  ctx.restore();
}

// drawCallouts floats kill milestones and finished tech over their units, as the Replay Viewer does.
// drawOpener draws a player's build order large beside their base, as the viewer does, rising in at the start.
function drawOpener(stage, item, frame, camera, alpha, x) {
  const card = item.data.opener;
  if (!card || alpha <= 0 || !camera) return;
  const { ctx, width, height } = stage;
  const u = unitOf(stage);
  const rise = Math.min(1, frame / 18);
  const nameSize = Math.round(26 * u);
  const boSize = Math.round(52 * u);
  const pad = 26 * u;
  const icon = card.image ? nameSize * 1.3 : 0;
  ctx.save();
  ctx.font = `700 ${nameSize}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  const nameW = ctx.measureText(card.name).width + (icon ? icon + nameSize * 0.4 : 0);
  ctx.font = `800 ${boSize}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  const boW = ctx.measureText(card.bo).width;
  const w = Math.max(nameW, boW) + pad * 2;
  const h = pad * 2 + nameSize * 1.3 + boSize * 1.15;
  const px = x + ((card.spot.x - camera.x) / camera.w) * width + card.spot.ax * w;
  const py = ((card.spot.y - camera.y) / camera.h) * height + card.spot.ay * h + (1 - rise) * 16 * u;
  const bx = Math.min(x + width - w - 12 * u, Math.max(x + 12 * u, px));
  const by = Math.min(height - h - 12 * u, Math.max(12 * u, py));
  ctx.globalAlpha = alpha * rise;
  ctx.fillStyle = 'rgba(8, 11, 18, 0.78)';
  roundRect(ctx, bx, by, w, h, 14 * u);
  ctx.fill();
  ctx.fillStyle = card.color || '#fff';
  roundRect(ctx, bx, by, 6 * u, h, 3 * u);
  ctx.fill();
  ctx.textBaseline = 'middle';
  ctx.textAlign = 'left';
  const nameY = by + pad + nameSize * 0.6;
  if (card.image) ctx.drawImage(card.image, bx + pad, nameY - icon / 2, icon, icon);
  ctx.font = `700 ${nameSize}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  ctx.fillStyle = card.color || '#fff';
  ctx.fillText(card.name, bx + pad + (icon ? icon + nameSize * 0.4 : 0), nameY);
  ctx.font = `800 ${boSize}px system-ui, -apple-system, "Segoe UI", sans-serif`;
  ctx.fillStyle = '#f8fafc';
  ctx.fillText(card.bo, bx + pad, by + pad + nameSize * 1.3 + boSize * 0.6);
  ctx.restore();
}

function drawCallouts(stage, item, frame, camera, alpha, x, label) {
  if (!label || alpha <= 0 || !camera) return;
  const { ctx, width, height } = stage;
  const u = unitOf(stage);
  for (const c of calloutsAt(item.data.clip, frame)) {
    const px = x + ((c.x - camera.x) / camera.w) * width;
    const py = ((c.y - camera.y) / camera.h) * height;
    if (px < 0 || px > x + width || py < 0 || py > height) continue;
    const fade = c.age > 0.8 ? (1 - c.age) / 0.2 : Math.min(1, c.age * 12);
    const text = label(c);
    ctx.save();
    ctx.globalAlpha = alpha * fade;
    ctx.textBaseline = 'middle';
    if (c.kind === 'kills') {
      const size = Math.round(30 * u);
      ctx.font = `800 ${size}px system-ui, -apple-system, "Segoe UI", sans-serif`;
      ctx.textAlign = 'center';
      ctx.lineWidth = size * 0.18;
      ctx.strokeStyle = 'rgba(0, 0, 0, 0.85)';
      ctx.strokeText(text, px, py - 52 * u);
      ctx.fillStyle = '#fde047';
      ctx.fillText(text, px, py - 52 * u);
    } else {
      const size = Math.round(24 * u);
      ctx.font = `700 ${size}px system-ui, -apple-system, "Segoe UI", sans-serif`;
      const image = item.data.calloutImages?.get(calloutIcon(c));
      const icon = image ? size * 1.5 : 0;
      const pad = size * 0.45;
      const w = ctx.measureText(text).width + icon + pad * (image ? 2.6 : 2);
      const h = size * 1.9;
      const bx = px - w / 2;
      const by = py - 68 * u - h;
      ctx.fillStyle = 'rgba(8, 12, 20, 0.84)';
      roundRect(ctx, bx, by, w, h, h / 2);
      ctx.fill();
      ctx.strokeStyle = 'rgba(147, 197, 253, 0.55)';
      ctx.lineWidth = Math.max(1, 2 * u);
      ctx.stroke();
      if (image) ctx.drawImage(image, bx + pad * 0.6, by + (h - icon) / 2, icon, icon);
      ctx.fillStyle = '#e0f2fe';
      ctx.fillText(text, bx + pad * (image ? 1.6 : 1) + icon, by + h / 2);
    }
    ctx.restore();
  }
}

// drawReel draws second t of the video: each clip on screen as the transition has it, its title, then the
// watermark.
export function drawReel(stage, items, line, t, opts) {
  const { ctx, width, height, glCanvas } = stage;
  const shape = shapeOf(stage);
  ctx.fillStyle = '#000';
  ctx.fillRect(0, 0, width, height);
  for (const layer of layersAt(line, t)) {
    const item = items[layer.index];
    const ground = item?.data && stage.ground(item.data);
    if (ground === undefined) continue;
    const { frame, along, black } = itemPlace(item, layer.local);
    const camera = cameraOf(item, frame, along, opts.titles, shape);
    drawFrame(stage.renderer, item.data.clip, frame, along, camera, stage.art, ground);
    ctx.save();
    ctx.globalAlpha = layer.alpha;
    const x = layer.dx * width;
    if (layer.dx) {
      ctx.globalAlpha = layer.alpha * 0.22;
      WHIP_GHOSTS.forEach((k) => ctx.drawImage(glCanvas, x + k * width, 0));
      ctx.globalAlpha = layer.alpha * 0.6;
    }
    ctx.drawImage(glCanvas, x, 0);
    ctx.restore();
    drawOpener(stage, item, frame, camera, layer.alpha * (1 - layer.black), x);
    if (opts.overlays) {
      drawBadges(stage, item, frame, layer.alpha * (1 - layer.black), x);
      drawScoreboard(stage, item, frame, layer.alpha * (1 - layer.black), x);
      drawCallouts(stage, item, frame, camera, layer.alpha * (1 - layer.black), x, opts.calloutLabel);
    }
    if (black > 0) {
      ctx.fillStyle = `rgba(0, 0, 0, ${Math.min(1, black * layer.alpha)})`;
      ctx.fillRect(x, 0, width, height);
    }
    if (opts.titles) drawTitle(stage, item.title, layer.alpha * titleAlpha(layer.local, titleSpan(line, layer.index)) * (1 - layer.black));
    if (layer.black > 0) {
      ctx.fillStyle = `rgba(0, 0, 0, ${Math.min(1, layer.black)})`;
      ctx.fillRect(0, 0, width, height);
    }
  }
  drawWatermark(stage, opts.notice, opts.brand);
}

// bindAll readies every item on the stage; drawReel then draws them without waiting.
export const bindAll = (stage, items) => Promise.all(items.map((item) => stage.bind(item.data)));

const musicBuffers = new Map();

function loadMusic(track) {
  if (!musicBuffers.has(track)) {
    musicBuffers.set(track, fetch(`/api/custom/hd/music/${encodeURIComponent(track)}`)
      .then((r) => (r.ok ? r.arrayBuffer() : null))
      .then((buf) => (buf ? new OfflineAudioContext(2, 1, SAMPLE_RATE).decodeAudioData(buf) : null))
      .catch(() => null));
  }
  return musicBuffers.get(track);
}

// addInto adds buffer, mono, to the left and right channels from sample at on, at the given level and
// equal power pan, reading it at the mix's own rate.
function addInto(left, right, buffer, at, level, pan) {
  const data = buffer.getChannelData(0);
  const other = buffer.numberOfChannels > 1 ? buffer.getChannelData(1) : null;
  const step = buffer.sampleRate / SAMPLE_RATE;
  const angle = ((pan + 1) / 2) * (Math.PI / 2);
  const gl = Math.cos(angle) * level;
  const gr = Math.sin(angle) * level;
  const count = Math.min(left.length - at, Math.floor((data.length - 1) / step));
  for (let i = 0; i < count; i += 1) {
    const x = i * step;
    const j = Math.floor(x);
    const f = x - j;
    let v = data[j] + (data[j + 1] - data[j]) * f;
    if (other) v = (v + other[j] + (other[j + 1] - other[j]) * f) / 2;
    left[at + i] += v * gl;
    right[at + i] += v * gr;
  }
}

// mixAudio renders the video's sound: each clip's game sounds as its camera hears them, as loud as the
// transition lets its clip be heard, and the music under them, lowered while the game is loud so it never
// covers what happens. It mixes the samples itself: the browser's offline audio graph took seconds for a
// long reel's thousands of sounds.
export async function mixAudio(items, line, { sound, music, track, titles, shape }) {
  if (!line.total || (!sound && !music)) return null;
  const length = Math.ceil(line.total * SAMPLE_RATE);
  const left = new Float32Array(length);
  const right = new Float32Array(length);
  const loudness = new Float32Array(Math.ceil(line.total / DUCK_STEP) + 1);
  const [sounds, musicBuffer] = await Promise.all([
    sound ? gatherSounds(items, line) : [],
    music ? loadMusic(track) : null,
  ]);
  const lastStart = new Map();
  let ends = [];
  for (const { p, got } of sounds) {
    const layer = layersAt(line, p.at).find((l) => l.index === p.index);
    if (!layer || layer.gain <= 0) continue;
    if (p.at - (lastStart.get(p.s.id) ?? -1) < SAME_SOUND_S) continue;
    ends = ends.filter((e) => e > p.at);
    if (ends.length >= MOST_VOICES) continue;
    const view = cameraOf(p.item, Math.min(p.s.frame, p.item.data.frames - 1), 0, titles, shape);
    const { gain, pan } = soundMix(p.s.x, p.s.y, view, got.volume);
    const level = gain * layer.gain;
    if (level < QUIETEST) continue;
    lastStart.set(p.s.id, p.at);
    ends.push(p.at + got.buffer.duration);
    addInto(left, right, got.buffer, Math.floor(p.at * SAMPLE_RATE), level * SFX_LEVEL, pan);
    const from = Math.floor(p.at / DUCK_STEP);
    const to = Math.min(loudness.length - 1, Math.ceil((p.at + got.buffer.duration) / DUCK_STEP));
    for (let k = from; k <= to; k += 1) loudness[k] += level;
  }
  if (musicBuffer) {
    const ml = musicBuffer.getChannelData(0);
    const mr = musicBuffer.numberOfChannels > 1 ? musicBuffer.getChannelData(1) : ml;
    const fadeIn = Math.min(MUSIC_FADE_IN, line.total / 2);
    const fadeAt = Math.max(fadeIn, line.total - MUSIC_FADE_OUT);
    const ease = 1 - Math.exp(-1 / (0.12 * SAMPLE_RATE));
    const fadeEase = 1 - Math.exp(-1 / ((MUSIC_FADE_OUT / 4) * SAMPLE_RATE));
    let level = MUSIC_LEVEL;
    for (let i = 0; i < length; i += 1) {
      const t = i / SAMPLE_RATE;
      if (t < fadeIn) {
        level = MUSIC_LEVEL * (1 - (1 - MUSIC_DUCKED) * Math.min(1, loudness[Math.floor(t / DUCK_STEP)]));
        const g = level * (t / fadeIn);
        left[i] += ml[i % ml.length] * g;
        right[i] += mr[i % mr.length] * g;
        continue;
      }
      const target = t < fadeAt ? MUSIC_LEVEL * (1 - (1 - MUSIC_DUCKED) * Math.min(1, loudness[Math.floor(t / DUCK_STEP)])) : 0;
      level += (target - level) * (t < fadeAt ? ease : fadeEase);
      left[i] += ml[i % ml.length] * level;
      right[i] += mr[i % mr.length] * level;
    }
  }
  let peak = 0;
  for (let i = 0; i < length; i += 1) peak = Math.max(peak, Math.abs(left[i]), Math.abs(right[i]));
  if (peak > PEAK) {
    const k = PEAK / peak;
    for (let i = 0; i < length; i += 1) { left[i] *= k; right[i] *= k; }
  }
  const mixed = new AudioBuffer({ length, numberOfChannels: 2, sampleRate: SAMPLE_RATE });
  mixed.copyToChannel(left, 0);
  mixed.copyToChannel(right, 1);
  return mixed;
}

// gatherSounds is every game sound the clips play inside their trims, in time order, with its loaded sound.
async function gatherSounds(items, line) {
  const plays = [];
  items.forEach((item, index) => {
    for (const s of item.data.clip.sounds || []) {
      const second = itemSecond(item, s.frame);
      if (second == null) continue;
      const local = second - item.trimIn;
      if (local < 0 || local >= line.durations[index]) continue;
      plays.push({ s, item, index, at: line.starts[index] + local });
    }
  });
  plays.sort((a, b) => a.at - b.at);
  const loaded = await Promise.all(plays.map((p) => loadSound(p.s.id)));
  return plays.map((p, i) => ({ p, got: loaded[i] })).filter((x) => x.got);
}

async function videoCodec(width, height, rate) {
  for (const codec of ['avc1.640028', 'avc1.4d0028', 'avc1.42e028', 'avc1.640033']) {
    const config = { codec, width, height, bitrate: rate, framerate: FPS, avc: { format: 'avc' } };
    // eslint-disable-next-line no-await-in-loop
    const { supported } = await VideoEncoder.isConfigSupported(config).catch(() => ({ supported: false }));
    if (supported) return config;
  }
  return null;
}

async function audioCodec() {
  for (const [codec, muxed] of [['mp4a.40.2', 'aac'], ['opus', 'opus']]) {
    const config = { codec, sampleRate: SAMPLE_RATE, numberOfChannels: 2, bitrate: 192000 };
    // eslint-disable-next-line no-await-in-loop
    const { supported } = await AudioEncoder.isConfigSupported(config).catch(() => ({ supported: false }));
    if (supported) return { config, muxed };
  }
  return null;
}

const nextTask = () => new Promise((resolve) => { setTimeout(resolve, 0); });

// encodeMp4 draws every frame of the video on stage and encodes it with audio (an AudioBuffer, or null for a
// silent video) into an MP4 blob. onProgress gets 0 to 1; signal stops it.
export async function encodeMp4({ stage, items, line, opts, audio, quality, onProgress, signal }) {
  const { width, height } = stage;
  const video = await videoCodec(width, height, bitrate(quality, stage));
  if (!video) throw new Error('This browser cannot encode H.264 video.');
  const sound = audio && 'AudioEncoder' in window ? await audioCodec() : null;
  const target = new ArrayBufferTarget();
  const muxer = new Muxer({
    target,
    video: { codec: 'avc', width, height, frameRate: FPS },
    audio: sound ? { codec: sound.muxed, numberOfChannels: 2, sampleRate: SAMPLE_RATE } : undefined,
    fastStart: 'in-memory',
    firstTimestampBehavior: 'offset',
  });
  let failure = null;
  const fail = (e) => { failure = failure || e; };
  if (sound) {
    const enc = new AudioEncoder({ output: (chunk, meta) => muxer.addAudioChunk(chunk, meta), error: fail });
    enc.configure(sound.config);
    const step = SAMPLE_RATE;
    for (let at = 0; at < audio.length; at += step) {
      const n = Math.min(step, audio.length - at);
      const data = new Float32Array(n * 2);
      data.set(audio.getChannelData(0).subarray(at, at + n), 0);
      data.set(audio.getChannelData(1).subarray(at, at + n), n);
      const chunk = new AudioData({ format: 'f32-planar', sampleRate: SAMPLE_RATE, numberOfFrames: n, numberOfChannels: 2, timestamp: Math.round((at / SAMPLE_RATE) * 1e6), data });
      enc.encode(chunk);
      chunk.close();
    }
    await enc.flush();
    enc.close();
  }
  const enc = new VideoEncoder({ output: (chunk, meta) => muxer.addVideoChunk(chunk, meta), error: fail });
  enc.configure({ ...video, latencyMode: 'quality' });
  const count = Math.max(1, Math.ceil(line.total * FPS));
  for (let k = 0; k < count; k += 1) {
    if (signal?.aborted) {
      enc.close();
      throw new DOMException('Stopped', 'AbortError');
    }
    if (failure) throw failure;
    drawReel(stage, items, line, k / FPS, opts);
    // Chrome encodes a frame of a canvas several times slower than one of its pixels read out here.
    const pixels = stage.ctx.getImageData(0, 0, width, height).data;
    const frame = new VideoFrame(pixels, { format: 'RGBA', codedWidth: width, codedHeight: height, timestamp: Math.round((k * 1e6) / FPS), duration: Math.round(1e6 / FPS) });
    enc.encode(frame, { keyFrame: k % (FPS * KEY_FRAME_SECONDS) === 0 });
    frame.close();
    while (enc.encodeQueueSize > 6) await nextTask(); // eslint-disable-line no-await-in-loop
    if (k % 6 === 0) {
      onProgress?.(k / count);
      await nextTask(); // eslint-disable-line no-await-in-loop
    }
  }
  await enc.flush();
  enc.close();
  if (failure) throw failure;
  muxer.finalize();
  onProgress?.(1);
  return new Blob([target.buffer], { type: 'video/mp4' });
}
