import { engagements, fightSeconds, framing, widenIn } from './autoCam.js';
import { FRAME_MS, framedActions } from './hdClip.js';

const FPS = 1000 / FRAME_MS;
// A battle's fighting is this close to where its event says it is.
const BATTLE_REACH = 640;
// A lull keeps the camera on the fighting that comes within this many seconds.
const COMING = 4;
// Wider than this the units are too small to follow: a bigger battle is watched from between its armies.
const WIDEST = 1500;

const apart = (f, box) => Math.max(box.x - f.x, f.x - box.x - box.w, box.y - f.y, f.y - box.y - box.h, 0);

// battleActions is the box around a battle, both armies with it, on each frame of its clip, or null when the clip
// has no fighting near focus.
function battleActions(clip, focus) {
  const count = clip.frames.length;
  const perSecond = fightSeconds(clip.heat || [], clip.deaths || [], count).map((fights) => fights.filter((f) => apart(f, focus) <= BATTLE_REACH));
  const { list } = engagements(perSecond);
  const widen = widenIn(clip, count);
  const boxes = perSecond.map((_, s) => {
    let best = null;
    for (const e of list) {
      const score = Math.max(0, ...e.seconds.filter((f) => f.second >= s && f.second <= s + COMING).map((f) => f.score));
      if (score > (best?.score ?? 0)) best = { e, score };
    }
    if (!best) return null;
    const { x, y, box } = framing(best.e, s, widen);
    const w = Math.min(WIDEST, box.x1 - box.x0);
    const h = Math.min(WIDEST * 0.75, box.y1 - box.y0);
    return { x: x - w / 2, y: y - h / 2, w, h };
  });
  if (!boxes.some(Boolean)) return null;
  return Array.from({ length: count }, (_, i) => boxes[Math.min(boxes.length - 1, Math.floor(i / FPS))]);
}

// eventActions is what the camera frames on each frame of an event's clip: shape is its clipFraming, focus where its
// fight is and fall a town hall going down (framedActions).
export function eventActions(clip, shape, focus, fall = null) {
  const battle = shape?.battle && focus ? battleActions(clip, focus) : null;
  return framedActions(battle || clip.actions, clip.from, shape, fall);
}
