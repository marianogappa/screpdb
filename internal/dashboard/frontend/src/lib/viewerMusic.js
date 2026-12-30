// Plays the game's music under the Replay Viewer: one race's tracks in a random order, never the same twice in a
// row, the way the game plays them. The order comes from the replay, so a game always sounds the same.
import { output } from './hdSound.js';

const RACES = ['terran', 'protoss', 'zerg'];
const TRACKS_PER_RACE = 4;

export const raceTracks = (race) => {
  const r = String(race || '').toLowerCase();
  return Array.from({ length: TRACKS_PER_RACE }, (_, i) => `${RACES.includes(r) ? r : 'terran'}${i + 1}`);
};

// seededRandom is a small PRNG (mulberry32) that answers numbers in [0, 1).
export function seededRandom(seed) {
  let a = (Number(seed) >>> 0) || 1;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// nextTrack picks one of tracks other than last.
export function nextTrack(tracks, last, random) {
  const pool = tracks.filter((t) => t !== last);
  return pool[Math.min(pool.length - 1, Math.floor(random() * pool.length))];
}

// createViewerMusic streams the tracks through the sound output, so the music sits under the game's sounds as in
// a highlight video and ducks while they are loud. A track is streamed, not decoded whole.
export function createViewerMusic() {
  let el = null;
  let playlist = null;
  const ensure = () => {
    if (el) return el;
    const out = output();
    if (!out) return null;
    el = new Audio();
    el.crossOrigin = 'anonymous';
    el.preload = 'auto';
    out.ctx.createMediaElementSource(el).connect(out.music);
    // The race's next theme follows, as in the game, however long the replay is and also after it ends.
    el.addEventListener('ended', () => {
      if (!playlist) return;
      playlist.track = nextTrack(playlist.tracks, playlist.track, playlist.random);
      el.src = `/api/custom/hd/music/${playlist.track}`;
      el.play().catch(() => {});
    });
    return el;
  };
  return {
    // play starts, or resumes, the music of race for the game seed.
    play(race, seed) {
      const audio = ensure();
      if (!audio) return;
      const key = `${raceTracks(race)[0]}:${seed}`;
      if (!playlist || playlist.key !== key) {
        const random = seededRandom(seed);
        const tracks = raceTracks(race);
        playlist = { key, tracks, random, track: nextTrack(tracks, null, random) };
        audio.src = `/api/custom/hd/music/${playlist.track}`;
      }
      audio.play().catch(() => {});
    },
    pause() {
      el?.pause();
    },
    dispose() {
      el?.pause();
      if (el) el.removeAttribute('src');
      playlist = null;
    },
  };
}
