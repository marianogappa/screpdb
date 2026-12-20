const ORDINAL_SUBJECT = /^(\d+)(st|nd|rd|th) (.+)$/;
const MATCH_WINDOW = 25;
// Buildings placed shortly after the last step still read as part of the opening.
const TRAILING_SECONDS = 10;

export const stepSubject = (e) => {
  const match = ORDINAL_SUBJECT.exec(String(e.key || ''));
  return String(e.subject || (match ? match[3] : e.key) || '');
};

// matchPlacements pairs each found step whose subject is a building with that building's placement
// nearest its actual second; a step has no placement when it is a unit or nothing was built near then.
export const matchPlacements = (events, buildings) => {
  const used = new Set();
  return events.map((e) => {
    if (!e.found) return -1;
    const subject = stepSubject(e);
    let best = -1;
    let bestGap = Infinity;
    buildings.forEach((b, i) => {
      if (used.has(i) || b.building !== subject) return;
      const gap = Math.abs(b.second - Number(e.actual_second || 0));
      if (gap <= MATCH_WINDOW && gap < bestGap) {
        best = i;
        bestGap = gap;
      }
    });
    if (best >= 0) used.add(best);
    return best;
  });
};

// referenceBand is the window a step is judged against: the progamer window from the build order's
// definition, or the middle half of the player's own games with it.
export const referenceBand = (e, reference) => {
  if (reference === 'player') {
    if (!e.usual_second) return null;
    return { lo: e.usual_low_second || e.usual_second, hi: e.usual_high_second || e.usual_second, mid: e.usual_second };
  }
  if (e.no_expert || e.unmeasured) return null;
  const target = Number(e.target_second) || 0;
  const build = Number(e.build_time_seconds) || 0;
  return {
    lo: target - (Number(e.tolerance_early_seconds) || 0),
    hi: target + (Number(e.tolerance_late_seconds) || 0),
    mid: target,
    done: Number(e.target_built_second) || (build > 0 ? target + build : 0),
  };
};

export const columnVerdict = (column, reference) => {
  if (!column.step) return 'extra';
  const band = referenceBand(column.step, reference);
  if (!band) return column.step.found ? 'unjudged' : 'missing';
  if (!column.step.found) return 'missing';
  const actual = Number(column.step.actual_second) || 0;
  if (actual < band.lo) return 'earlier';
  if (actual > band.hi) return 'later';
  return 'onPace';
};

// buildOrderColumns lays the opening out as it happened: every building the player placed up to just after
// the build order's last step, plus the steps that are not buildings, in time order. A step keeps its
// reference band; buildings no step names share one column per type. With exact (engine) placements,
// a step takes the time of the order that really made its building over the command-read guess.
export const buildOrderColumns = (rawEvents, buildings, exact = false) => {
  const placementOf = matchPlacements(rawEvents, buildings);
  const events = exact
    ? rawEvents.map((e, i) => (placementOf[i] >= 0 ? { ...e, actual_second: buildings[placementOf[i]].second } : e))
    : rawEvents;
  const placed = new Set(placementOf.filter((i) => i >= 0));
  const found = events.filter((e) => e.found).map((e) => Number(e.actual_second) || 0);
  const cutoff = (found.length ? Math.max(...found) : 0) + TRAILING_SECONDS;
  const columns = events.map((e, i) => {
    const building = placementOf[i] >= 0 ? buildings[placementOf[i]] : null;
    return {
      step: e,
      building,
      buildings: building ? [building] : [],
      second: e.found ? Number(e.actual_second) || 0 : Number(e.target_second) || 0,
      order: i,
    };
  });
  const extraByType = new Map();
  buildings.forEach((b, i) => {
    if (placed.has(i) || b.second > cutoff) return;
    const column = extraByType.get(b.building);
    if (column) {
      column.buildings.push(b);
      return;
    }
    const created = { step: null, building: b, buildings: [b], second: b.second, order: events.length + i };
    extraByType.set(b.building, created);
    columns.push(created);
  });
  return columns.sort((a, b) => a.second - b.second || a.order - b.order);
};

export const COLUMN_BUDGET = 10;
const GAS = new Set(['Refinery', 'Extractor', 'Assimilator']);
const DEFENSE = new Set(['Bunker', 'Missile Turret', 'Photon Cannon', 'Creep Colony', 'Sunken Colony', 'Spore Colony']);
const SUPPLY = new Set(['Supply Depot', 'Pylon']);

// What a building says about the opening: tech and production are the decisions, supply the least of them.
const extraRank = (column) => {
  const type = column.building.building;
  if (SUPPLY.has(type)) return 3;
  if (DEFENSE.has(type)) return 2;
  if (GAS.has(type)) return 1;
  return 0;
};

// budgetColumns keeps every step and as many of the other buildings as fit, most telling first; the rest
// fold into one trailing column so a long opening reads at a glance.
export const budgetColumns = (columns, budget = COLUMN_BUDGET) => {
  if (columns.length <= budget) return { shown: columns, folded: [] };
  const steps = columns.filter((c) => c.step);
  const room = Math.max(0, budget - steps.length - 1);
  const keep = new Set(
    columns
      .filter((c) => !c.step)
      .sort((a, b) => extraRank(a) - extraRank(b) || a.second - b.second)
      .slice(0, room),
  );
  return {
    shown: columns.filter((c) => c.step || keep.has(c)),
    folded: columns.filter((c) => !c.step && !keep.has(c)),
  };
};

const TILE = 32;
const START_MARGIN_TILES = 4;
const MARGIN_TILES = 6;

// frameCrop takes in the start location and the buildings shown, so a building placed after the opening
// does not widen the view; a proxy within it still does, which is the point.
export const frameCrop = (start, buildings, mapWidth, mapHeight) => {
  const rects = [
    ...(start ? [{ x: start.x - START_MARGIN_TILES * TILE, y: start.y - START_MARGIN_TILES * TILE, w: start.w + 2 * START_MARGIN_TILES * TILE, h: start.h + 2 * START_MARGIN_TILES * TILE }] : []),
    ...buildings.map((b) => b.footprint),
  ];
  if (rects.length === 0 || !mapWidth || !mapHeight) return null;
  const clamp = (v, hi) => Math.max(0, Math.min(hi, v));
  const x0 = clamp(Math.min(...rects.map((r) => r.x)) - MARGIN_TILES * TILE, mapWidth);
  const y0 = clamp(Math.min(...rects.map((r) => r.y)) - MARGIN_TILES * TILE, mapHeight);
  const x1 = clamp(Math.max(...rects.map((r) => r.x + r.w)) + MARGIN_TILES * TILE, mapWidth);
  const y1 = clamp(Math.max(...rects.map((r) => r.y + r.h)) + MARGIN_TILES * TILE, mapHeight);
  return { x: x0, y: y0, w: x1 - x0, h: y1 - y0 };
};

const SNAP_REACH = 12 * TILE;

// snapToEngine moves each placement onto the player's building the engine actually has there, or the
// nearest one of that type when the command's spot never held it; the engine knows where buildings stood.
export const snapToEngine = (buildings, snapshot, playerId) => {
  const real = (snapshot?.buildings || [])
    .filter((b) => b.player_id === playerId)
    .map((b) => ({ type: b.unit_type, footprint: { x: b.x - b.w / 2, y: b.y - b.h / 2, w: b.w, h: b.h } }));
  if (real.length === 0) return buildings;
  const used = new Set();
  const same = (a, b) => a.x === b.x && a.y === b.y;
  buildings.forEach((b) => {
    const i = real.findIndex((r, k) => !used.has(k) && r.type === b.building && same(r.footprint, b.footprint));
    if (i >= 0) used.add(i);
  });
  return buildings.map((b) => {
    if (real.some((r) => r.type === b.building && same(r.footprint, b.footprint))) return b;
    let best = -1;
    let bestDist = SNAP_REACH;
    real.forEach((r, k) => {
      if (used.has(k) || r.type !== b.building) return;
      const d = Math.hypot(r.footprint.x - b.footprint.x, r.footprint.y - b.footprint.y);
      if (d <= bestDist) {
        best = k;
        bestDist = d;
      }
    });
    if (best < 0) return b;
    used.add(best);
    return { ...b, footprint: real[best].footprint };
  });
};
