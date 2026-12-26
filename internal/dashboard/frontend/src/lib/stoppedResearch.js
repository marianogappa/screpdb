import { FRAME_MS } from './hdClip.js';

// How long it says so.
export const STOPPED_SHOWN = Math.round(3000 / FRAME_MS);

// stoppedResearch is the research (the game's cancelled_research) that a player just cancelled or lost with its
// building, where the building stands or stood in view. Only its player knows of it, so only their fog shows it.
export function stoppedResearch(list, clip, frame, view) {
  const now = clip.from + frame;
  const out = [];
  for (const r of list || []) {
    if (now < r.frame || now >= r.frame + STOPPED_SHOWN) continue;
    if (r.x < view.x || r.x > view.x + view.w || r.y < view.y || r.y > view.y + view.h) continue;
    const slot = clip.slots?.get(Number(r.player_id));
    out.push({ kind: r.destroyed ? 'lost' : 'cancelled', key: `${r.player_id}:${r.research}:${r.frame}`, slot, name: r.research, count: r.level, level: r.level, x: r.x, y: r.y, seen: 1 << slot, age: (now - r.frame) / STOPPED_SHOWN });
  }
  return out;
}
