// Wheel events closer together than this are one gesture, a trackpad's glide included.
const GESTURE_GAP_MS = 200;
// A scroll right after the page settled on the map is still about the page.
const SETTLE_MS = 800;
// The view changes on a scroll made after the hint could be read, and while it is still remembered.
const HINT_READ_MS = 500;
const HINT_LASTS_MS = 3500;

// createScrollGuard decides, a whole gesture at a time, whom a scroll over the map is for: 'page' (left to the
// browser), 'map', or 'held' (nobody: scrolling the map would take the reader out of the view they are watching, so
// the first try only says so). The page comes first until the map sits in the window (docked). An event is { at (ms),
// dx, dy, pinch, docked, pageUp and pageDown (whether the page can still go that way), manual (the reader moves the
// camera already), zooms (it would only zoom the view, not leave it) }.
export function createScrollGuard() {
  let last = -Infinity;
  let owner = '';
  let pageAt = -Infinity;
  let hintAt = -Infinity;

  const ownerOf = ({ at, dx, dy, docked, pageUp, pageDown, manual, zooms }) => {
    const vertical = Math.abs(dy) >= Math.abs(dx);
    if (!docked && vertical && (dy < 0 ? pageUp : pageDown)) return 'page';
    if (manual) return 'map';
    if (at - pageAt < SETTLE_MS) return 'page';
    if (zooms) return 'map';
    if (vertical && dy < 0 && pageUp) return 'page';
    const sinceHint = at - hintAt;
    if (sinceHint >= HINT_READ_MS && sinceHint <= HINT_LASTS_MS) {
      hintAt = -Infinity;
      return 'map';
    }
    if (sinceHint > HINT_LASTS_MS) hintAt = at;
    return 'held';
  };

  return (e) => {
    if (e.pinch) return 'map';
    if (!owner || e.at - last >= GESTURE_GAP_MS) owner = ownerOf(e);
    last = e.at;
    if (owner === 'page') pageAt = e.at;
    return owner;
  };
}
