// The timeline of a highlight video: its clips one after another, trimmed, joined by a transition, and the
// size and framing of the video. Pure, so the preview and the export lay it out the same way.

export const FPS = 30;
export const TRANSITIONS = ['cut', 'crossfade', 'dip', 'whip'];
export const TRANSITION_SECONDS = { cut: 0, crossfade: 0.8, dip: 1, whip: 0.45 };
export const SHORTEST_CLIP = 1;
const TITLE_FADE = 0.4;

export const ASPECTS = { landscape: 16 / 9, portrait: 9 / 16 };
const SIZES = {
  landscape: { high: [1920, 1080], small: [1280, 720] },
  portrait: { high: [1080, 1920], small: [720, 1280] },
};
// The game's HD art has two texels for every map pixel; a video wider than that would only be upscaled.
const TEXELS_PER_PIXEL = 2;

const even = (n) => Math.max(2, Math.round(n / 2) * 2);

// videoSize is the video's width and height for a quality and shape, never larger than the source: the
// narrowest camera of any clip (in map pixels) at the art's own resolution.
export function videoSize(quality, shape, narrowestView) {
  const [w, h] = SIZES[shape]?.[quality] || SIZES.landscape.high;
  const most = narrowestView > 0 ? (narrowestView * TEXELS_PER_PIXEL) / w : 1;
  const k = Math.min(1, most);
  return { width: even(w * k), height: even(h * k) };
}

// bitrate is bits a second for H.264 that looks clean at the size: generous for high, lean for small.
export const bitrate = (quality, { width, height }) => Math.round(width * height * FPS * (quality === 'high' ? 0.14 : 0.08));

// shapedView grows a region by zoom and widens or heightens it to aspect, inside the map.
export function shapedView(region, aspect, width, height, zoom = 1.15) {
  let w = region.w * zoom;
  let h = region.h * zoom;
  if (w / h < aspect) w = h * aspect; else h = w / aspect;
  w = Math.min(w, width, height * aspect);
  h = w / aspect;
  return {
    x: Math.max(0, Math.min(width - w, region.x + region.w / 2 - w / 2)),
    y: Math.max(0, Math.min(height - h, region.y + region.h / 2 - h / 2)),
    w,
    h,
  };
}

// The closest a camera comes, as map pixels wide: a landscape one about a screen and a half, a portrait one
// as tall as that, so the fighting is as big on a phone as on a wide screen.
export const CLOSEST = { landscape: 960, portrait: 540 };

export const TITLE_MAX = 60;

// shortTitle cuts a title to TITLE_MAX at a word.
export function shortTitle(text) {
  const s = String(text || '').trim();
  if (s.length <= TITLE_MAX) return s;
  const cut = s.slice(0, TITLE_MAX - 1);
  const word = cut.lastIndexOf(' ');
  return `${(word > TITLE_MAX / 2 ? cut.slice(0, word) : cut).trimEnd()}…`;
}

// clipSeconds is how long a clip of length seconds plays once trimmed, never shorter than SHORTEST_CLIP.
export const clipSeconds = (length, trimIn = 0, trimOut = 0) => Math.max(SHORTEST_CLIP, length - trimIn - trimOut);

// clampTrim keeps trims inside the clip, leaving at least SHORTEST_CLIP of it.
export function clampTrim(length, trimIn, trimOut) {
  const tin = Math.max(0, Math.min(trimIn, length - SHORTEST_CLIP));
  const tout = Math.max(0, Math.min(trimOut, length - SHORTEST_CLIP - tin));
  return [tin, tout];
}

// timeline places clips of durations (seconds) one after another, each transition overlapping the clips it
// joins, never by more than half the shorter one.
export function timeline(durations, transition = 'cut') {
  const want = TRANSITION_SECONDS[transition] || 0;
  const overlaps = durations.slice(1).map((d, i) => Math.min(want, d / 2, durations[i] / 2));
  const starts = [];
  let at = 0;
  durations.forEach((d, i) => {
    starts.push(at);
    at += d - (overlaps[i] || 0);
  });
  const total = durations.length ? starts[starts.length - 1] + durations[durations.length - 1] : 0;
  return { starts, overlaps, durations, total, transition };
}

const ease = (p) => (p < 0.5 ? 2 * p * p : 1 - (-2 * p + 2) ** 2 / 2);

// layersAt is what is on screen at second t: each clip playing, at its own second (local), drawn with alpha,
// shifted by dx (a share of the width) and dimmed by black (0 to 1). gain is how loud its sounds are.
export function layersAt(line, t) {
  const out = [];
  const { starts, overlaps, durations, transition } = line;
  for (let i = 0; i < starts.length; i += 1) {
    const local = t - starts[i];
    if (local < 0 || local >= durations[i]) continue;
    const layer = { index: i, local, alpha: 1, dx: 0, black: 0, gain: 1 };
    const inT = i > 0 ? overlaps[i - 1] : 0;
    const outT = overlaps[i] || 0;
    const entering = inT > 0 && local < inT ? local / inT : null;
    const leaving = outT > 0 && local > durations[i] - outT ? (local - (durations[i] - outT)) / outT : null;
    if (transition === 'crossfade') {
      if (entering != null) { layer.alpha = entering; layer.gain = entering; }
      if (leaving != null) layer.gain = 1 - leaving;
    } else if (transition === 'dip') {
      if (entering != null) {
        if (entering < 0.5) continue;
        layer.black = 2 - 2 * entering;
        layer.gain = 2 * entering - 1;
      }
      if (leaving != null) {
        if (leaving >= 0.5) continue;
        layer.black = 2 * leaving;
        layer.gain = 1 - 2 * leaving;
      }
    } else if (transition === 'whip') {
      if (entering != null) { layer.dx = 1 - ease(entering); layer.gain = entering; }
      if (leaving != null) { layer.dx = -ease(leaving); layer.gain = 1 - leaving; }
    }
    out.push(layer);
  }
  return out;
}

// titleSpan is the seconds of clip i its title shows: those it has the screen to itself, so a title never comes
// before its clip does nor stays over the next one.
export const titleSpan = ({ overlaps, durations }, i) => [i > 0 ? overlaps[i - 1] : 0, durations[i] - (overlaps[i] || 0)];

// titleAlpha fades a clip's title in after its span starts and out before it ends.
export const titleAlpha = (local, [from, to]) => Math.max(0, Math.min(1, (local - from) / TITLE_FADE, (to - local) / TITLE_FADE));

// titledSecond is the second of the video nearest to t where clip i's title is fully shown.
export function titledSecond(line, i, t) {
  const [from, to] = titleSpan(line, i);
  const middle = (from + to) / 2;
  const first = Math.min(middle, from + TITLE_FADE);
  const last = Math.max(middle, to - TITLE_FADE);
  return line.starts[i] + Math.min(last, Math.max(first, t - line.starts[i]));
}

// clipAt is the clip on screen at second t: during a transition, the one coming in once it is halfway.
export function clipAt(line, t) {
  let at = 0;
  line.starts.forEach((start, i) => { if (t >= start + (i > 0 ? line.overlaps[i - 1] / 2 : 0)) at = i; });
  return at;
}

// clipPlace is where in its clip a second of its trimmed part falls: the game frame and how far along to the next.
export function clipPlace(local, trimIn, frames, frameMs) {
  const ms = Math.max(0, (trimIn + local) * 1000);
  const frame = Math.min(frames - 1, Math.floor(ms / frameMs));
  const along = frame < frames - 1 ? ms / frameMs - frame : 0;
  return { frame, along };
}

export const MUSIC_TRACKS = ['terran1', 'terran2', 'terran3', 'terran4', 'protoss1', 'protoss2', 'protoss3', 'protoss4', 'zerg1', 'zerg2', 'zerg3', 'zerg4'];

// musicFor is the first track of a race's music, the race the reel is mostly about.
export const musicFor = (race) => {
  const r = String(race || '').toLowerCase();
  return MUSIC_TRACKS.includes(`${r}1`) ? `${r}1` : 'terran1';
};

// fileName is a safe name for the video from its title.
export const fileName = (title) => `${String(title || 'highlight').normalize('NFKD').replace(/[^\p{L}\p{N}]+/gu, ' ').trim().replace(/\s+/g, '_').slice(0, 60) || 'highlight'}.mp4`;

// clipKey tells one event's clip from another's.
export const clipKey = (replayId, event) => `${replayId}:${event?.type}:${event?.second}:${event?.actor?.player_id || 0}`;

// clipSource is what the video export needs of one event: where it is, its title and who plays.
export function clipSource({ key, replayId, event, game, title, opener = null }) {
  const actor = (game.players || []).find((p) => p.player_id === event.actor?.player_id);
  return {
    key,
    replayId,
    event,
    mapW: Number(game.map_width_pixels) || 0,
    mapH: Number(game.map_height_pixels) || 0,
    title: shortTitle(title),
    trimIn: 0,
    trimOut: 0,
    skip: false,
    longer: false,
    race: actor?.race || '',
    players: (game.players || []).map((p) => ({ id: p.player_id, name: p.name, race: String(p.race || '').toLowerCase() })),
    opener,
  };
}

// reelTrack is the music of the race most of the clips are about.
export function reelTrack(sources) {
  const count = new Map();
  sources.forEach((s) => { if (s.race) count.set(s.race, (count.get(s.race) || 0) + 1); });
  const [race] = [...count.entries()].sort((a, b) => b[1] - a[1])[0] || [];
  return musicFor(race);
}
