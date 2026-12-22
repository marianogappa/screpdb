// Plays the game's own sounds as a clip plays: each where it happens, quieter the further from the camera.

const MOST_VOICES = 12;
const SAME_SOUND_MS = 90;
const QUIETEST = 0.04;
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
// view, at volume (0 to 100): full on screen near its middle, fading to nothing a screen's width away.
export function soundMix(x, y, view, volume = 100) {
  const cx = view.x + view.w / 2;
  const cy = view.y + view.h / 2;
  const far = Math.max(0, Math.hypot((x - cx) / (view.w / 2), (y - cy) / (view.h / 2)) - 0.6);
  const gain = Math.max(0, 1 - far / 1.4) * (Math.min(100, Math.max(0, volume)) / 100);
  const pan = Math.max(-1, Math.min(1, (x - cx) / (view.w / 2))) * MOST_PAN;
  return { gain, pan };
}

let ctx = null;
const loaded = new Map();
const lastStart = new Map();
let voices = 0;

function audio() {
  if (ctx) return ctx;
  const Ctx = typeof window !== 'undefined' ? window.AudioContext || window.webkitAudioContext : null;
  ctx = Ctx ? new Ctx() : null;
  return ctx;
}

// unlockAudio starts the audio output; browsers only allow it from a click or a key press.
export function unlockAudio() {
  audio()?.resume?.();
}

export function loadSound(id) {
  if (!loaded.has(id)) {
    const a = audio();
    loaded.set(id, !a ? Promise.resolve(null) : fetch(`/api/custom/hd/sound/${id}`)
      .then(async (r) => {
        if (!r.ok) return null;
        const volume = Number(r.headers.get('X-Sound-Volume')) || 100;
        return { buffer: await a.decodeAudioData(await r.arrayBuffer()), volume };
      })
      .catch(() => null));
  }
  return loaded.get(id);
}

// playSound plays a sound heard from view, if it has loaded; one still loading is skipped, as by the time it
// arrives what made it is over.
export function playSound(s, view) {
  const a = audio();
  if (!a || a.state !== 'running') return;
  const pending = loadSound(s.id);
  pending.then((got) => {
    if (!got || voices >= MOST_VOICES) return;
    const now = performance.now();
    if (now - (lastStart.get(s.id) || 0) < SAME_SOUND_MS) return;
    const { gain, pan } = soundMix(s.x, s.y, view, got.volume);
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
    out.connect(a.destination);
    voices += 1;
    src.onended = () => { voices -= 1; };
    src.start();
  });
}
