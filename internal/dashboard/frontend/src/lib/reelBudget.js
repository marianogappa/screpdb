import { wentWrong } from './clipShorten.js';

// A game reel is a summary, so it is held to a length: each clip has a place by how much it tells of the game,
// repeats of the same kind of play give way first, and what room is left goes to the plays worth seeing longer.

// The longest a clip runs by default, how long the reel's spare room may make it, and the shortest a fight
// kept in a crowded reel is cut to.
export const CLIP_SECONDS = 15;
const GROWN_SECONDS = 30;
// Room still left after that goes to the fights, up to this long.
const FIGHT_GROWN_SECONDS = 45;
const SQUEEZED_SECONDS = 6;
const BREAK_SHARE = 0.5;
// Not worth growing a clip by less.
export const LEAST_GROWTH = 1.5;

const LIMIT_SHORTEST = 45;
const LIMIT_PER_MINUTE = 10;
const LIMIT_USUAL = 120;
const LIMIT_LONG_BASE = 30;
const LIMIT_LONG_PER_MINUTE = 4;
const LIMIT_LONGEST = 150;

// reelLimit is the longest a game's reel runs, in seconds: 2:00 from 12 minutes on, growing again past 22 and a half
// to 2:30 at half an hour.
export function reelLimit(gameSeconds) {
  const minutes = (Number(gameSeconds) || 0) / 60;
  const usual = Math.max(LIMIT_SHORTEST, Math.min(LIMIT_USUAL, LIMIT_PER_MINUTE * minutes));
  return Math.min(LIMIT_LONGEST, Math.max(usual, LIMIT_LONG_BASE + LIMIT_LONG_PER_MINUTE * minutes));
}

const FAMILIES = {
  drops: ['drop', 'cliff_drop', 'dt_drop', 'reaver_drop', 'ht_drop', 'lurker_drop', 'elevator'],
  harass: ['worker_kills', 'muta_arrival', 'muta_flock', 'undefended_air_harass', 'vulture_runby', 'zergling_runby', 'overlord_hunt'],
};
const FAMILY_OF = new Map(Object.entries(FAMILIES).flatMap(([family, types]) => types.map((type) => [type, family])));

const KEPT = 1000;
const BASE_FALLS = 10;
const STORY = 4;
const EXPANSION = 3;
const MINOR = 1;
const FIGHT = 2;
const FIGHT_SIZE = 6;
// Each further play of a family counts this much of the one before it.
const REPEAT = 0.65;

const traded = (event) => (Number(event.outcome?.killed) || 0) + (Number(event.outcome?.lost) || 0);

// An attack that went wrong this soon before its player left is why they left.
const LAST_STAND_SECONDS = 120;

// lastStand is the attack that cost the last player to leave the most, still at its peak shortly before
// leaving, or null.
function lastStand(events) {
  const left = events.filter((e) => e.type === 'leave_game').pop();
  if (!left?.actor) return null;
  const failed = events.filter((e) => {
    const before = left.second - Math.max(e.second, Number(e.engine?.action_end_second) || 0, Number(e.engine?.snapshot_second) || 0);
    return e.actor?.player_id === left.actor.player_id && traded(e) > 0 && wentWrong(e) && e.second <= left.second && before <= LAST_STAND_SECONDS;
  });
  return failed.reduce((worst, e) => (!worst || e.outcome.lost >= worst.outcome.lost ? e : worst), null);
}

// clipWeights is how much each event tells of the game. Where the players start, the turning point, the
// attack whose failure made a player leave and the ending always stay (KEPT); a base falling comes before any fight, a fight counts by what died in it.
export function clipWeights(events) {
  const most = Math.max(1, ...events.map(traded));
  const expanded = new Set();
  const stand = lastStand(events);
  const weights = events.map((event) => {
    if (event.type === 'player_start' || event.type === 'leave_game' || event.why || event === stand) return KEPT;
    if (event.type === 'expansion') {
      const player = event.actor?.player_id;
      const first = !expanded.has(player);
      expanded.add(player);
      return first ? EXPANSION : MINOR;
    }
    if (event.type === 'long_supply_block') return MINOR;
    const size = traded(event) / most;
    if (event.outcome?.town_hall) return BASE_FALLS + FIGHT_SIZE * size;
    return event.outcome ? FIGHT + FIGHT_SIZE * size : STORY;
  });
  const seen = new Map();
  const order = events.map((_, i) => i).sort((a, b) => weights[b] - weights[a] || a - b);
  for (const i of order) {
    if (weights[i] === KEPT) continue;
    const family = weights[i] >= BASE_FALLS ? 'bases' : FAMILY_OF.get(events[i].type) || events[i].type;
    const before = seen.get(family) || 0;
    seen.set(family, before + 1);
    weights[i] = family === 'bases' ? Math.max(BASE_FALLS, weights[i]) : weights[i] * REPEAT ** before;
  }
  return weights;
}

// budgetReel chooses which clips a reel of at most limit seconds plays, and how long each is. A clip is its
// event, the seconds of its usual cut and of its whole length (full); overlap is what each transition saves.
// The fight that broke a ZvZ says how long it takes to see one side overpower the other (needs), and gets that
// before the rest: less telling clips give way, and it never takes more than its share of the reel.
export function budgetReel(clips, limit, overlap = 0) {
  const weights = clipWeights(clips.map((c) => c.event));
  const needed = clips.map((c) => (c.event.why_breaks && c.needs ? Math.min(c.needs, FIGHT_GROWN_SECONDS, limit * BREAK_SHARE) : 0));
  const seconds = clips.map((c, i) => Math.max(needed[i], Math.min(c.seconds, CLIP_SECONDS)));
  const kept = clips.map(() => true);
  const total = () => {
    const on = seconds.filter((_, i) => kept[i]);
    return on.reduce((a, b) => a + b, 0) - overlap * Math.max(0, on.length - 1);
  };
  const spare = (i) => Math.max(0, seconds[i] - Math.max(needed[i], SQUEEZED_SECONDS));
  const squeezable = () => seconds.reduce((sum, _, i) => sum + (kept[i] ? spare(i) : 0), 0);
  const least = (below) => {
    let at = -1;
    weights.forEach((w, i) => { if (kept[i] && w < below && (at < 0 || w <= weights[at])) at = i; });
    return at;
  };
  const byWeight = clips.map((_, i) => i).sort((a, b) => weights[b] - weights[a] || a - b);
  for (let i = least(BASE_FALLS); i >= 0 && total() > limit; i = least(BASE_FALLS)) kept[i] = false;
  for (let i = least(KEPT); i >= 0 && total() - squeezable() > limit; i = least(KEPT)) kept[i] = false;
  for (const i of byWeight) {
    if (!kept[i] && total() + seconds[i] - overlap <= limit) kept[i] = true;
  }
  const over = total() - limit;
  if (over > 0) {
    const share = Math.min(1, over / Math.max(over, squeezable()));
    seconds.forEach((s, i) => { if (kept[i]) seconds[i] = s - spare(i) * share; });
  }
  const grow = (most, wants) => {
    for (const i of byWeight) {
      if (!kept[i] || !wants(clips[i].event)) continue;
      const more = Math.min(limit - total(), most - seconds[i], clips[i].full - seconds[i]);
      if (more >= LEAST_GROWTH) seconds[i] += more;
    }
  };
  grow(GROWN_SECONDS, () => true);
  grow(FIGHT_GROWN_SECONDS, (event) => traded(event) > 0);
  return clips.map((_, i) => ({ skip: !kept[i], seconds: seconds[i] }));
}
