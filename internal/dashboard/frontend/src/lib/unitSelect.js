import { FRAME_MS, statOf } from './hdClip.js';

// The game selects up to this many units of one player at once, or a single building.
export const SELECT_MOST = 12;
export const NO_UNITS = [];

const FIRST_BUILDING = 106;
const SPIDER_MINE = 13;
const PLAYERS = 8;

const alone = (stat) => stat.owner >= PLAYERS || stat.type >= FIRST_BUILDING || stat.type === SPIDER_MINE;

const nearest = (list, x, y) => [...list].sort((a, b) => Math.hypot(a.cx - x, a.cy - y) - Math.hypot(b.cx - x, b.cy - y));

// candidatesIn are the units in boxes (hdRender's unitBoxes) the reader can see, with their stats.
function candidatesIn(boxes, track, fogMask) {
  const out = [];
  for (const [unit, b] of boxes) {
    const stat = statOf(track, unit);
    if (!stat || (fogMask && stat.owner < PLAYERS && !(b.seen & fogMask))) continue;
    out.push({ ...b, unit, stat });
  }
  return out;
}

// unitsInBox is what dragging a box over rect ({ x0, y0, x1, y1 }, map pixels) selects, as in the game: the units
// of one player, the watched one (slot prefer) if it has any there, else whoever has most; with no units, the
// building nearest the middle; with no building, the mineral field, geyser or critter there.
export function unitsInBox({ boxes, track, rect, fogMask = 0, prefer = null }) {
  const x = (rect.x0 + rect.x1) / 2;
  const y = (rect.y0 + rect.y1) / 2;
  const here = nearest(
    candidatesIn(boxes, track, fogMask).filter((c) => c.x0 <= rect.x1 && c.x1 >= rect.x0 && c.y0 <= rect.y1 && c.y1 >= rect.y0),
    x,
    y,
  );
  const byOwner = new Map();
  for (const c of here) {
    if (!alone(c.stat)) byOwner.set(c.stat.owner, [...(byOwner.get(c.stat.owner) || []), c.unit]);
  }
  if (byOwner.size) {
    const units = byOwner.get(prefer) || [...byOwner.values()].reduce((most, u) => (u.length > most.length ? u : most));
    return units.slice(0, SELECT_MOST);
  }
  const one = here.find((c) => c.stat.owner === prefer) || here.find((c) => c.stat.owner < PLAYERS) || here[0];
  return one ? [one.unit] : NO_UNITS;
}

// unitsLike is what Ctrl or Cmd and a click on unit selects, as in the game: the units of its type and owner in
// view, those nearest it first. A building is selected alone.
export function unitsLike({ boxes, track, unit, view, fogMask = 0 }) {
  const all = candidatesIn(boxes, track, fogMask);
  const picked = all.find((c) => c.unit === unit);
  if (!picked) return unit ? [unit] : NO_UNITS;
  if (alone(picked.stat)) return [unit];
  const like = all.filter((c) => c.stat.type === picked.stat.type && c.stat.owner === picked.stat.owner
    && c.cx >= view.x && c.cx <= view.x + view.w && c.cy >= view.y && c.cy <= view.y + view.h);
  return nearest(like, picked.cx, picked.cy).slice(0, SELECT_MOST).map((c) => c.unit);
}

// How long the reader's own pick stands in the Observer's view when its camera stays put.
const PICK_LASTS = Math.round(6000 / FRAME_MS);

// observerTakesBack is whether the Observer goes back to showing its own picks: its camera moved on since the
// reader picked something, or that was a while ago. Both are { at, shot }, the game frame and the frame its shot
// began, so a pick lasts as long as the game is paused.
export const observerTakesBack = (picked, now) => now.shot !== picked.shot || Math.abs(now.at - picked.at) >= PICK_LASTS;
