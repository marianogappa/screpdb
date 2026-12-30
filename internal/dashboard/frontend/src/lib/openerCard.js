import { forEachDot, statOf } from './hdClip.js';

const NEUTRAL = 11;
const RESOURCE_REACH = 12 * 32;
const AWAY = 6 * 32;
const TOWN_HALLS = new Set([106, 131, 132, 133, 154]);

// openerSpot is where a player's opener card sits beside their base: on the side away from its minerals and
// gas, where no worker goes, so the opening plays out uncovered. ax and ay are the card's own offset, as a
// share of its size, that keeps it growing away from the base.
export function openerSpot(clip, point) {
  const track = clip?.tracks?.[0];
  const center = hallNear(clip, track, point) || point;
  let sx = 0;
  let sy = 0;
  let n = 0;
  if (track) {
    forEachDot(track, (tx, ty, tw, th, owner) => {
      if (owner !== NEUTRAL) return;
      const x = (tx + tw / 2) * 32;
      const y = (ty + th / 2) * 32;
      if (Math.hypot(x - center.x, y - center.y) > RESOURCE_REACH) return;
      sx += x;
      sy += y;
      n += 1;
    });
  }
  let dx = n ? center.x - sx / n : 1;
  let dy = n ? center.y - sy / n : 0;
  const len = Math.hypot(dx, dy) || 1;
  dx /= len;
  dy /= len;
  const side = (d) => (d > 0.4 ? 0 : d < -0.4 ? -1 : -0.5);
  return { x: center.x + dx * AWAY, y: center.y + dy * AWAY, ax: side(dx), ay: side(dy) };
}

function hallNear(clip, track, point) {
  let best = null;
  for (const d of clip?.frames?.at(0) || []) {
    if (!d.unit || !TOWN_HALLS.has(statOf(track, d.unit)?.type)) continue;
    const dist = Math.hypot(d.x - point.x, d.y - point.y);
    if (dist < RESOURCE_REACH && (!best || dist < best.dist)) best = { x: d.x, y: d.y, dist };
  }
  return best;
}
