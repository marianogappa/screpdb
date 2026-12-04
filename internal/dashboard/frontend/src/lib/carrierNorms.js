// Ladder TvP Carrier games (2026-12-04 corpus, Terran not already 40 supply ahead): median seconds from the
// Fleet Beacon to the first sighting, then from the sighting to the first Goliath and to the attack. None of
// the three moves with MMR, so there is one reference lane.
export const CARRIER_REACTION_NORMS = {
  games: 303,
  bands: [{ key: 'typical', seen: 82, goliath: 28, charge: 182 }],
};
