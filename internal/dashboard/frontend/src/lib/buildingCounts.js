import { FRAME_MS, statOf, trackAt } from './hdClip.js';

// How long a building's count shows.
export const BUILDING_COUNT_SHOWN = Math.round(1000 / FRAME_MS);
// A building is drawn about where the engine says it stands.
const NEAR = 40;
// Its count sits on top of the building, not across it.
const LIFT = 44;

// nth is a count as an ordinal in the reader's language: 2nd, 3rd, 11th.
export function nth(count, locale = 'en') {
  if (locale === 'ko') return `${count}번째`;
  const tens = count % 100;
  const suffix = tens > 10 && tens < 14 ? 'th' : { 1: 'st', 2: 'nd', 3: 'rd' }[count % 10] || 'th';
  return `${count}${suffix}`;
}

// createBuildingCounts says when to show which building of its kind one is (the game's building_counts): for a
// moment, the first time it is on screen while it goes up. It is asked every frame that is drawn; going back in the
// game to before a count was shown shows it again.
export function createBuildingCounts() {
  const shownAt = new Map();
  return {
    at(counts, clip, frame, view) {
      const now = clip.from + frame;
      const out = [];
      let track = null;
      for (const b of counts || []) {
        const key = `${b.player_id}:${b.type}:${b.from_frame}`;
        if (now < shownAt.get(key)) shownAt.delete(key);
        if (now < b.from_frame) continue;
        const since = shownAt.get(key) ?? now;
        if (now >= b.to_frame || now - since >= BUILDING_COUNT_SHOWN) continue;
        if (b.x < view.x || b.x > view.x + view.w || b.y - LIFT < view.y || b.y > view.y + view.h) continue;
        track ||= trackAt(clip.tracks, frame);
        const drawn = (clip.frames.at(frame) || []).find((d) => d.unit && Math.abs(d.x - b.x) <= NEAR && Math.abs(d.y - b.y) <= NEAR && statOf(track, d.unit)?.type === b.type);
        if (!drawn) continue;
        shownAt.set(key, since);
        out.push({ key, slot: clip.slots?.get(Number(b.player_id)), name: b.building, count: b.count, x: b.x, y: b.y - LIFT, seen: drawn.seen, age: (now - since) / BUILDING_COUNT_SHOWN });
      }
      return out;
    },
  };
}
