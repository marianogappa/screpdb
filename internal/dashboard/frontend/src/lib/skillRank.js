// spreadShares places players on a submetric strip against each other: the worst at 0, the best at 1 and the
// rest in proportion between them, so two close players stay close and a standout stands apart. Players who
// all sit together go to the middle.
export function spreadShares(positions) {
  if (!positions.length) return [];
  const lo = Math.min(...positions);
  const hi = Math.max(...positions);
  if (hi - lo < 1e-9) return positions.map(() => 0.5);
  return positions.map((p) => (p - lo) / (hi - lo));
}

// A tug bar reaches its end at this gap, in tiers: a wider gap is already as clear a lead as a metric shows.
const TUG_FULL_GAP = 1.5;

// tugOf is how far a two player bar reaches from the middle, as a share of the strip, and toward which side:
// toward the player ahead, in proportion to their lead.
export function tugOf(leftPosition, rightPosition) {
  const gap = rightPosition - leftPosition;
  return { side: gap >= 0 ? 'right' : 'left', share: Math.min(1, Math.abs(gap) / TUG_FULL_GAP) / 2 };
}

// divergeOf sets three or more players against each other on one submetric: each bar grows from the game's
// average, as a signed share of its half, on the tug's scale so a lead reads the same in a 1v1 and a team game.
// top marks whoever is ahead of everyone else, unless all sit together.
export function divergeOf(positions) {
  if (!positions.length) return [];
  const mean = positions.reduce((s, p) => s + p, 0) / positions.length;
  const hi = Math.max(...positions);
  const spread = hi - Math.min(...positions);
  return positions.map((p) => ({
    share: Math.max(-1, Math.min(1, (p - mean) / (TUG_FULL_GAP / 2))),
    top: spread > 1e-9 && hi - p < 1e-9,
  }));
}
