// Plays the game's own sounds as a clip plays: each where it happens, quieter the further from the camera.

const MOST_VOICES = 12;
const SAME_SOUND_MS = 90;
const QUIETEST = 0.04;
// Browsers keep sounds for a day: another number has them ask again when what comes with a sound changes.
const SOUND_VERSION = 2;
const MOST_PAN = 0.7;

// soundsBetween are the sounds of frames after `after`, up to and including `upTo`, of sounds in frame order.
export function soundsBetween(sounds, after, upTo) {
  const out = [];
  for (const s of sounds || []) {
    if (s.frame > upTo) break;
    if (s.frame > after) out.push(s);
  }
  return out;
}

// soundMix is how loud (0 to 1) and how far left or right (-1 to 1) a sound at x, y is heard by a camera on
// view, at volume (0 to 100): full on screen near its middle, fading to nothing a screen's width away. One heard
// everywhere is always at its full volume.
export function soundMix(x, y, view, volume = 100, everywhere = false) {
  if (everywhere) return { gain: Math.min(100, Math.max(0, volume)) / 100, pan: 0 };
  const cx = view.x + view.w / 2;
  const cy = view.y + view.h / 2;
  const far = Math.max(0, Math.hypot((x - cx) / (view.w / 2), (y - cy) / (view.h / 2)) - 0.6);
  const gain = Math.max(0, 1 - far / 1.4) * (Math.min(100, Math.max(0, volume)) / 100);
  const pan = Math.max(-1, Math.min(1, (x - cx) / (view.w / 2))) * MOST_PAN;
  return { gain, pan };
}

// The balance of a highlight video's mix: the game's sounds at SFX_LEVEL and music at MUSIC_LEVEL, dipping to
// MUSIC_DUCKED of it while the game is loud.
export const SFX_LEVEL = 0.24;
export const MUSIC_LEVEL = 0.4;
export const MUSIC_DUCKED = 0.65;
const DUCK_SECONDS = 0.12;

let ctx = null;
let bus = null;
const loaded = new Map();
const lastStart = new Map();
const playing = new Set();
let voices = 0;
let loudness = 0;

function audio() {
  if (ctx) return ctx;
  const Ctx = typeof window !== 'undefined' ? window.AudioContext || window.webkitAudioContext : null;
  ctx = Ctx ? new Ctx() : null;
  return ctx;
}

// output is where sounds and music go: the game's sounds as loud as ever, the music above them by the
// videos' balance, both through a limiter so together they never clip.
export function output() {
  const a = audio();
  if (!a) return null;
  if (!bus) {
    const limiter = a.createDynamicsCompressor();
    limiter.threshold.value = -3;
    limiter.knee.value = 0;
    limiter.ratio.value = 20;
    limiter.attack.value = 0.003;
    limiter.release.value = 0.15;
    limiter.connect(a.destination);
    const sfx = a.createGain();
    sfx.connect(limiter);
    const music = a.createGain();
    music.gain.value = MUSIC_LEVEL / SFX_LEVEL;
    music.connect(limiter);
    bus = { ctx: a, sfx, music };
  }
  return bus;
}

// musicLevel is the music's gain under the game's sounds playing now, ducked as a video's mix ducks it.
export const musicLevel = (loud) => (MUSIC_LEVEL / SFX_LEVEL) * (1 - (1 - MUSIC_DUCKED) * Math.min(1, loud));

function setLoudness(next) {
  loudness = Math.max(0, next);
  const out = bus;
  if (out) out.music.gain.setTargetAtTime(musicLevel(loudness), out.ctx.currentTime, DUCK_SECONDS);
}

// unlockAudio starts the audio output; browsers only allow it from a click or a key press.
export function unlockAudio() {
  audio()?.resume?.();
}

export function loadSound(id) {
  if (!loaded.has(id)) {
    const a = audio();
    loaded.set(id, !a ? Promise.resolve(null) : fetch(`/api/custom/hd/sound/${id}?v=${SOUND_VERSION}`)
      .then(async (r) => {
        if (!r.ok) return null;
        const volume = Number(r.headers.get('X-Sound-Volume')) || 100;
        return { buffer: await a.decodeAudioData(await r.arrayBuffer()), volume, alone: r.headers.has('X-Sound-Alone') };
      })
      .catch(() => null));
  }
  return loaded.get(id);
}

// playSound plays a sound heard from view, if it has loaded; one still loading is skipped, as by the time it
// arrives what made it is over. The game plays some, such as Drones mining, only one at a time.
export function playSound(s, view) {
  const a = audio();
  if (!a || a.state !== 'running') return;
  const pending = loadSound(s.id);
  pending.then((got) => {
    if (!got || voices >= MOST_VOICES || (got.alone && playing.has(s.id))) return;
    const now = performance.now();
    if (now - (lastStart.get(s.id) || 0) < SAME_SOUND_MS) return;
    const { gain, pan } = soundMix(s.x, s.y, view, got.volume, s.launch);
    if (gain < QUIETEST) return;
    lastStart.set(s.id, now);
    const src = a.createBufferSource();
    src.buffer = got.buffer;
    const g = a.createGain();
    g.gain.value = gain;
    let out = src.connect(g);
    if (a.createStereoPanner) {
      const p = a.createStereoPanner();
      p.pan.value = pan;
      out = out.connect(p);
    }
    out.connect(output().sfx);
    voices += 1;
    if (got.alone) playing.add(s.id);
    setLoudness(loudness + gain);
    src.onended = () => {
      voices -= 1;
      if (got.alone) playing.delete(s.id);
      setLoudness(voices ? loudness - gain : 0);
    };
    src.start();
  });
}
