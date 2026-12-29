// The reader's own camera over the map, once they leave the event views: what it may show and how gestures
// move it. Views are map pixels and keep the shape they start with.

export const FREE_SECONDS = 30;
// No closer than the game's own screen: past it the HD art turns soft and the units lose their surroundings.
const CLOSEST_W = 640;
// A moment opened from another tab shows a couple of screens around what was made; near the map's edge the view
// cannot centre on it, so it closes in, down to MOMENT_CLOSEST_W, to keep it near the middle.
const MOMENT_W = 1280;
const MOMENT_CLOSEST_W = 900;
const MOMENT_OFF_CENTRE = 0.2;
const PINCH_SPEED = 0.01;
const WHEEL_SPEED = 0.002;
// A mouse wheel moves in whole notches of tens of pixels on one axis; a trackpad scroll is smooth and small.
const NOTCH = 40;

// clampView keeps view inside the map and between a few screens of units and the whole map.
export function clampView(view, width, height) {
  const aspect = view.w / view.h;
  const w = Math.min(Math.max(view.w, CLOSEST_W), width, height * aspect);
  const h = w / aspect;
  return {
    x: Math.max(0, Math.min(width - w, view.x)),
    y: Math.max(0, Math.min(height - h, view.y)),
    w,
    h,
  };
}

// zoomView scales view by factor about the map point (px, py), which stays under the cursor.
export function zoomView(view, factor, px, py, width, height) {
  const w = view.w * factor;
  const h = view.h * factor;
  return clampView({ x: px - (px - view.x) * factor, y: py - (py - view.y) * factor, w, h }, width, height);
}

export function panView(view, dx, dy, width, height) {
  return clampView({ ...view, x: view.x + dx, y: view.y + dy }, width, height);
}

export const PAN_KEYS = { ArrowUp: [0, -1], ArrowLeft: [-1, 0], ArrowDown: [0, 1], ArrowRight: [1, 0] };

export function panDirection(held) {
  let dx = 0;
  let dy = 0;
  held.forEach((key) => { dx += PAN_KEYS[key][0]; dy += PAN_KEYS[key][1]; });
  return { dx, dy };
}

// wheelIntent reads a wheel event as a zoom (a pinch, which browsers send with ctrlKey, or a mouse wheel) or a
// pan (a trackpad scroll), with the zoom factor it asks for.
export function wheelIntent({ ctrlKey, deltaMode, deltaX, deltaY }) {
  if (ctrlKey) return { zoom: Math.exp(deltaY * PINCH_SPEED) };
  const notched = deltaMode !== 0 || (deltaX === 0 && Number.isInteger(deltaY) && Math.abs(deltaY) >= NOTCH);
  if (notched) return { zoom: Math.exp((deltaMode === 0 ? deltaY : deltaY * NOTCH) * WHEEL_SPEED) };
  return { pan: true };
}

// The clock counts whole seconds, so a view that plays on opens this near to where the clip is.
const CARRY_ON_SECONDS = 1.5;

// freeWindow is the stretch of game a free view plays next from second: FREE_SECONDS, or to the game's end.
export function freeWindow(second, duration) {
  const to = duration > 0 ? Math.min(duration, second + FREE_SECONDS) : second + FREE_SECONDS;
  return { from: second, to: Math.max(second + 1, to) };
}

// stretchFrom and stretchTo are the frames a streamed game is loaded between, size at a time: always the same
// stretches of the game wherever it is opened, so one loaded once is found again. A stretch that starts between
// two of them (end) runs to the next, or the one after when that is too near to load in time.
export const stretchFrom = (frame, size) => Math.floor(frame / size) * size;
export function stretchTo(end, size) {
  const next = stretchFrom(end, size) + size;
  return next - end < size / 3 ? next + size : next;
}

// stretchesAround are the stretches to load ahead of need around the one playing (at, by number): those to come
// first, then those before, no more than most of them.
export function stretchesAround(at, count, most) {
  const out = [];
  for (let i = at + 1; i < count && out.length < most; i += 1) out.push(i);
  for (let i = Math.min(at, count - 1); i >= 0 && out.length < most; i -= 1) out.push(i);
  return out;
}

// isSeek is whether a free view opening at second goes elsewhere in the game, rather than playing on from where
// the last clip is (playing, NaN when none is).
export const isSeek = (second, playing) => !(Math.abs(second - playing) <= CARRY_ON_SECONDS);

// focusView is a view of aspect centred on the map point, or as near as the map's edges let it be.
export function focusView({ x, y }, width, height, aspect = 4 / 3) {
  const at = (w) => clampView({ x: x - w / 2, y: y - w / aspect / 2, w, h: w / aspect }, width, height);
  const offCentre = (v) => Math.max(Math.abs(v.x + v.w / 2 - x) / v.w, Math.abs(v.y + v.h / 2 - y) / v.h);
  let view = at(MOMENT_W);
  while (offCentre(view) > MOMENT_OFF_CENTRE && view.w > MOMENT_CLOSEST_W) view = at(Math.max(MOMENT_CLOSEST_W, view.w * 0.9));
  return view;
}

// openingView is where a free view opens: exactly focus.view when it names one, else centred on focus.
export function openingView(focus, width, height) {
  return focus.view ? clampView(focus.view, width, height) : focusView(focus, width, height);
}

// A player's base as the game opens is shown from far enough out to tell where on the map it is; any other
// moment that is not a fight, from close enough to see it happen.
const BASE_W = 1600;
export const QUIET_W = 1280;

// baseView is a view of aspect, viewW wide, around a point, slid inside the map rather than centred at its edge.
export function baseView({ x, y }, width, height, viewW = BASE_W, aspect = 4 / 3) {
  return clampView({ x: x - viewW / 2, y: y - viewW / aspect / 2, w: viewW, h: viewW / aspect }, width, height);
}

// freeDetailsWindow is what the details read while free play streams on from start: the stretch now playing
// and the one after, so moving into it never waits.
export function freeDetailsWindow(start, now, duration) {
  const into = Number.isFinite(now) ? Math.floor((now - start) / FREE_SECONDS) * FREE_SECONDS : 0;
  const from = Math.max(0, start + into);
  const to = duration > 0 ? Math.min(duration, from + FREE_SECONDS * 2) : from + FREE_SECONDS * 2;
  return { from, to: Math.max(from + 1, to) };
}

// zoomOut grows a view about its centre, kept inside the map, so a title can find room beside the event.
const zoomOut = (view, factor, width, height) => {
  const w = Math.min(width, view.w * factor);
  const h = Math.min(height, view.h * factor);
  const x = Math.max(0, Math.min(width - w, view.x + view.w / 2 - w / 2));
  const y = Math.max(0, Math.min(height - h, view.y + view.h / 2 - h / 2));
  return { x, y, w, h };
};

// A title sits in the screen's top left corner: the view zooms out a little and sits higher than the event, so the
// title covers the room above it, not the event.
const TITLE_ROOM_ZOOM = 1.2;
export const TITLE_ROOM_SHARE = 0.12;

// roomForTitle is region from further out, moved up to leave a title room above it, but never so far that the bottom
// of the region is lost: a base at the map's bottom edge has its minerals there.
export function roomForTitle(region, width, height) {
  const v = zoomOut(region, TITLE_ROOM_ZOOM, width, height);
  const lowest = region.y + region.h - v.h;
  return { ...v, y: Math.max(0, Math.min(height - v.h, Math.max(lowest, v.y - v.h * TITLE_ROOM_SHARE))) };
}
