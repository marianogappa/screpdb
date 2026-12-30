// Auto-cam: where the camera looks, frame by frame, while the game streams on. Two kinds of camera:
// a player's own (first person), which goes where that player's commands say their screen was, and the
// Observer's, which decides at every moment what is most worth watching, like a broadcast's camera operator.
// Both read the cues each clip carries (parseCameraCues) and keep their state from one stretch to the next.

import { FRAME_MS, STAT_BYTES, cargoOf, forEachDot, selectedAt, statOf, trackAt, worksIn } from './hdClip.js';
import { createFog } from './hdFog.js';
import { OPENING_UNTIL, createOpeningWatch } from './openingScenes.js';
import { ACTION_RANK, TOP_SCENE, createPvzWatch, isPvz } from './pvzScenes.js';
import { createZvzWatch, isZvz, zvzLabels } from './zvzScenes.js';

export const LOOK = { SELECT: 1, TARGET: 2, BUILD: 3, RECALL: 4, ORDER: 5 };
export const OBSERVER = 'observer';

const FPS = 1000 / FRAME_MS;
const sec = (s) => Math.round(s * FPS);

// What a player sees of the map in game: SC:R's 4:3 screen above the console.
export const PLAYER_SCREEN = { w: 640, h: 400 };
// What the game draws, console included: the first person view shows this much, as the viewer has no console.
const GAME_SCREEN = { w: 640, h: 480 };
// The Auto-cam shows a little more than that, so the reader sees what the player is about to.
export const POV_W = 800;
// Recalling the same hotkey twice this quickly centres the player's screen on the group.
export const DOUBLE_TAP = sec(0.6);

const inScreen = (p, c, screen = PLAYER_SCREEN, slack = 0.95) => Math.abs(p.x - c.x) <= (screen.w / 2) * slack && Math.abs(p.y - c.y) <= (screen.h / 2) * slack;
const known = (x, y) => x >= 0 && y >= 0;

// povJumps reads a player's looks as screen moves: a click or a box, a building placed and a double-tapped
// hotkey happen where the player's screen is; an order at a point outside the screen moves it there unless the
// units ordered are on screen (it was given on the minimap), or the point is ground the player has never seen
// (explored(frame, x, y) false): nobody scrolls into the black to click, they ping the minimap. A single hotkey
// recall and an order with no point say nothing: players produce from anywhere. Returns the moves, frame and
// centre, and where the screen ends.
export function povJumps(looks, owner, start = null, explored = null) {
  let at = start ? { ...start.at } : null;
  let recall = start?.recall || null;
  const jumps = [];
  const move = (frame, x, y, why) => {
    at = { x, y };
    jumps.push({ frame, x, y, why });
  };
  for (const l of looks) {
    if (l.owner !== owner) continue;
    const p = { x: l.x, y: l.y };
    switch (l.kind) {
      case LOOK.SELECT:
      case LOOK.BUILD:
        if (!at || !inScreen(p, at)) move(l.frame, p.x, p.y, l.kind === LOOK.BUILD ? 'build' : 'select');
        break;
      case LOOK.RECALL: {
        const doubled = recall && recall.group === l.group && l.frame - recall.frame <= DOUBLE_TAP;
        recall = { group: l.group, frame: l.frame };
        if (doubled) move(l.frame, p.x, p.y, 'double_tap');
        break;
      }
      case LOOK.TARGET: {
        if (at && inScreen(p, at)) break;
        const units = known(l.sx, l.sy) ? { x: l.sx, y: l.sy } : null;
        if (at && units && inScreen(units, at)) break;
        if (explored && !explored(l.frame, p.x, p.y)) break;
        move(l.frame, p.x, p.y, 'target');
        break;
      }
      default:
        break;
    }
  }
  return { jumps, end: { at, recall } };
}

// Replays hold no camera moves: the screen is wherever the player's commands land, and between them it is
// guessed. Pros move the screen with double taps, camera keys and the minimap, all of which cut: a progamer's
// first person video cuts about 26 times a minute and scrolls under 5% of the time. Only a command just past
// the edge of the screen (within SCROLL_REACH) was scrolled to, arriving as the command lands.
const SCROLL_SPEED = 1600 / FPS;
const SCROLL_REACH = PLAYER_SCREEN.w * 0.5;
const CUT_LEAD = sec(0.25);
// In a fight the player gives no commands for this long, they were watching it: centred on their side, with
// some of the other's.
const QUIET = sec(1);
const ATTACK_REACH = 480;
const OTHER_SIDE = 0.35;

const smooth = (t) => t * t * (3 - 2 * t);

// scrollTrack turns screen moves (frame, x, y, w) into a centre per frame of count frames, as a player's screen
// moves: scrolling ahead of a near move so it arrives when the move's command lands, cutting just before a far
// one. Before the first move it holds start, or the first move's place.
export function scrollTrack(jumps, count, start) {
  const out = new Array(count);
  let cur = start ? { ...start } : (jumps[0] ? { x: jumps[0].x, y: jumps[0].y, w: jumps[0].w } : null);
  const legs = [];
  let free = 0;
  for (const j of jumps) {
    const to = { x: j.x, y: j.y, w: j.w ?? cur?.w };
    if (!cur) {
      legs.push({ from: to, to, depart: j.frame, arrive: j.frame });
    } else {
      const d = Math.hypot(to.x - cur.x, to.y - cur.y);
      if (d > SCROLL_REACH || j.why === 'double_tap') {
        const at = Math.max(free, j.frame - CUT_LEAD);
        legs.push({ from: to, to, depart: at, arrive: at });
      } else {
        const arrive = Math.max(free, j.frame);
        legs.push({ from: cur, to, depart: Math.max(free, arrive - Math.round(d / SCROLL_SPEED)), arrive });
      }
    }
    cur = to;
    free = legs[legs.length - 1].arrive;
  }
  let pos = start ? { ...start } : (legs[0] ? { ...legs[0].to } : null);
  let l = 0;
  for (let f = 0; f < count; f += 1) {
    while (l < legs.length && legs[l].arrive <= f) {
      pos = { ...legs[l].to };
      l += 1;
    }
    const leg = legs[l];
    if (leg && f >= leg.depart && leg.arrive > leg.depart) {
      const t = smooth((f - leg.depart) / (leg.arrive - leg.depart));
      pos = { x: leg.from.x + (leg.to.x - leg.from.x) * t, y: leg.from.y + (leg.to.y - leg.from.y) * t, w: leg.to.w };
    }
    out[f] = pos ? { ...pos } : null;
  }
  return out;
}

// sideOf is the middle of a player's units (slot) within ATTACK_REACH of a fight, from the minimap sample at
// frame, or null when none are there; with other set, the other players' units.
function sideOf(tracks, frame, slot, fight, other = false) {
  const track = trackAt(tracks, frame);
  if (!track) return null;
  let x = 0;
  let y = 0;
  let n = 0;
  const reach = ATTACK_REACH + (fight.r || 0);
  forEachDot(track, (tx, ty, tw, th, owner) => {
    if (owner >= 8 || (owner === slot) === other) return;
    const px = (tx + tw / 2) * 32;
    const py = (ty + th / 2) * 32;
    if (Math.hypot(px - fight.x, py - fight.y) > reach) return;
    x += px;
    y += py;
    n += 1;
  });
  return n ? { x: x / n, y: y / n } : null;
}

// attackLooks are where a player watched their fights from when they gave no commands for QUIET: their side of
// each fight they had units in, with OTHER_SIDE of the way to the other's.
export function attackLooks({ looks, slot, fightsPerSecond, tracks, count }) {
  const mine = looks.filter((l) => l.owner === slot).map((l) => l.frame);
  const out = [];
  fightsPerSecond.forEach((fights, s) => {
    const frame = Math.min(count - 1, Math.round(s * FPS));
    const lastLook = mine.reduce((m, f) => (f <= frame && f > m ? f : m), -Infinity);
    if (frame - lastLook < QUIET) return;
    const big = [...fights].filter((f) => f.score >= FIGHT_MIN).sort((a, b) => b.score - a.score);
    for (const f of big) {
      const own = sideOf(tracks, frame, slot, f);
      if (!own) continue;
      const theirs = sideOf(tracks, frame, slot, f, true) || f;
      out.push({ frame, x: own.x + (theirs.x - own.x) * OTHER_SIDE, y: own.y + (theirs.y - own.y) * OTHER_SIDE, why: 'attack' });
      return;
    }
  });
  return out;
}

// glide turns screen moves (frame, x, y) into a centre per frame of count frames: short moves pan quickly,
// long ones cut. Before the first move it holds start, or the first move's place.
export function glide(jumps, count, start, easeSeconds, panLimit) {
  const out = new Array(count);
  let target = start || (jumps[0] ? { x: jumps[0].x, y: jumps[0].y, w: jumps[0].w } : null);
  let cur = target ? { ...target } : null;
  const k = 1 - Math.exp(-FRAME_MS / 1000 / easeSeconds);
  let j = 0;
  for (let f = 0; f < count; f += 1) {
    while (j < jumps.length && jumps[j].frame <= f) {
      const next = jumps[j];
      target = { x: next.x, y: next.y, w: next.w ?? target?.w };
      if (!cur || Math.hypot(next.x - cur.x, next.y - cur.y) > panLimit) cur = { ...target };
      j += 1;
    }
    if (cur && target) {
      cur = { x: cur.x + (target.x - cur.x) * k, y: cur.y + (target.y - cur.y) * k, w: (cur.w ?? target.w) + ((target.w ?? cur.w) - (cur.w ?? target.w)) * k };
    }
    out[f] = cur ? { ...cur } : null;
  }
  return out;
}

// ---- The Observer ----

// Shots are counted per patch of HEAT_CELL map pixels and per second; patches this close are one fight.
const HEAT_CELL = 128;
const FIGHT_JOIN = 2.5 * HEAT_CELL;
// One fight from one second to the next moves less than this.
const FIGHT_TRACK = 520;
const DEATH_REACH = 420;
// What makes a second of fighting worth watching: shots in flight (average per frame) and what died.
const SHOT_WEIGHT = 10;
const VALUE_WEIGHT = 0.1;
const WORKER_BONUS = 15;
// Melee units fire nothing, so theirs are the fights where units keep dying at their hands: at least MELEE_MIN from
// a second before to a second after, each worth MELEE_WEIGHT.
const MELEE = new Set([7, 37, 39, 40, 41, 61, 64, 65]);
const MELEE_MIN = 2;
const MELEE_WEIGHT = 12;
export const FIGHT_MIN = 25;
// The Observer stays on a shot at least this long, never cutting away sooner unless something far bigger starts.
export const MIN_DWELL = sec(7);
const SWITCH_RATIO = 3;
const URGENT_RATIO = 6;
// Shooting that nobody answers, like Vultures at an empty base, counts this much next to a fight with two sides,
// and gives way to any that is bigger then.
const UNCONTESTED = 0.5;
const URGENT_DWELL = sec(3);
// It leaves a player's macro for a fight once it has shown it this long.
const MACRO_INTERRUPT = sec(1.5);
// News waits this long for the camera to get to its units, and is told if the game is played from up to this long
// after that.
const NEWS_WAITS = sec(4);
const NEWS_LATE = sec(2);
// A player's first unit of a kind is looked for this long after it is due, and labelled this long.
const FIRST_LOOKED = sec(3);
const FIRST_LABELLED = sec(2.5);
const FIRST_WAITS = sec(8);
// When nothing fights it tours the players' bases as a broadcast observer does, who holds a spot about 1.5s
// (2.5s at the 75th percentile) and clicks a building about 12 times a minute: each spot this long, then the
// next player's.
export const PLAYER_DWELL = sec(2.5);
// A building it showed is not shown again this soon.
const REVISIT = sec(20);
// In a fight it clicks the unit taking the most damage, again this often.
const FIGHT_PICK = sec(3);
const PICK_CHECK = sec(0.5);
// A fight that stops is watched this much longer, for its aftermath.
const AFTERMATH = sec(1.5);
// It arrives at a fight this early, so the reader sees it start.
const LEAD = sec(1.5);
// The Observer never comes closer than the viewer's usual view, and backs out to show a whole fight: both
// armies, with room around them so a unit at the edge of the shot is not cut off from what it fights.
export const OBSERVER_CLOSEST_W = 960;
const FIGHT_W_MIN = OBSERVER_CLOSEST_W;
const FIGHT_W_MAX = 2400;
// That whole view is only a glance, held this long as the fight starts; then it watches from a little farther
// out than the viewer's usual view, centred between the armies.
const FIGHT_OVERVIEW = sec(1.2);
const FIGHT_W_CLOSE = 1150;
// A fight is widened to every unit this close to it, whichever side.
const FIGHT_SIDES = 480;
// A fight is framed for where it goes over the next seconds, and reframed only once it spills out of the shot,
// so the camera holds still as a broadcast's does.
const FRAME_AHEAD = 4;
const SPILL = 0.9;
const FIGHT_PAD = 280;
const OBSERVER_EASE_S = 0.5;
const OBSERVER_PAN_SCREENS = 1.6;
// A player shot re-centres only once the player's screen strays this far out of it.
const PLAYER_STRAY = 0.5;
const WORKERS = new Set([7, 41, 64]);
// Command Center, Hatchery, Nexus: an expansion going up.
const TOWN_HALLS = new Set([106, 131, 154]);
const BASES = new Set([...TOWN_HALLS, 132, 133]);
// Tech shown only once it is about to finish.
const TECH_DONE = 0.85;
// Not an army: workers, Overlords, Larvae, Eggs.
const NOT_ARMY = new Set([7, 41, 64, 42, 35, 36]);
const FIRST_BUILDING = 106;
// Not a side in a fight: Larvae, Eggs, Overlords, Spider Mines.
const BYSTANDERS = new Set([35, 36, 42, 13]);
// Bunker, Sunken Colony, Photon Cannon; and Missile Turret and Spore Colony, which only answer flyers.
const DEFENCES = new Set([125, 146, 162]);
const AIR_DEFENCES = new Set([124, 144]);
const FLYERS = new Set([8, 9, 11, 12, 43, 44, 47, 58, 60, 62, 69, 70, 71, 72, 73]);
// Dropship, Shuttle.
const TRANSPORTS = new Set([11, 69]);
// An army or a scout on its way is followed this long before a look at a building someone starts.
const MARCH_PEEK = sec(4);
const MARCH_MIN = 2;
const MARCH_FAR = 640;
const MARCH_NEAR = 800;
const MARCH_ARRIVED = 320;
const MARCH_LONGEST = sec(20);
const MARCH_LEAD = 0.3;
// Looking ahead of an army never pushes it farther from the shot's middle than this share of the shot.
const MARCH_LEAD_MOST = 0.25;
const MARCH_W_MAX = FIGHT_W_CLOSE;
const DROP_LONGEST = sec(40);
// Far from the enemy a drop on its way is only worth a glance, and an army is left once neither player looks at it:
// the trip says nothing more until they near the enemy. One not seen for this long is on a new trip.
const TRIP_GLANCE = sec(5);
const TRIP_NEARING = 1100;
const TRIP_OVER = sec(15);
// A transport that turned away from the enemy is going home until it is sent this near them again.
const TRIP_BACK = 500;
// Workers and Overlords sent to find the enemy, watched in the game's first minutes.
const SCOUTS = new Set([7, 41, 64, 42]);
const SCOUT_UNTIL = sec(300);
const SCOUT_HOME = 900;
const SCOUT_NEAR = 1200;
const SCOUT_LEAD = 0.35;
// A scout is only worth a glance, and only on the move: one parked over the enemy's base says nothing new. A worker,
// which the enemy chases around, is worth another after a while.
const SCOUT_GLANCE = sec(5);
const SCOUT_AGAIN = sec(20);
const SCOUT_MOVING = 12;
// A building going up in the shot is clicked once, this long, to say what it is, this long after the shot starts.
const BUILD_PICK = sec(2.5);
const BUILD_PICK_AFTER = sec(3);
// Depots, Pylons and gas say less of a build order than the rest.
const PLAIN_BUILDINGS = new Set([109, 110, 149, 156, 157]);
// A player spotting something that changes the game (a Carrier switch) is shown from this long before to this long
// after, whatever else goes on, with this much of the way from what was seen to who saw it.
const SIGHT_LEAD = sec(0.7);
const SIGHT_HOLD = sec(5);
const SIGHT_LOOKED = sec(2);
const SIGHT_REACH = 700;
const SIGHT_LEAN = 0.3;
// A nuke is watched from the Ghost's laser dot to this long after the last of it is seen, whatever else goes on: its
// blast's aftermath, or the dot gone out with the Ghost.
const NUKE_DOT = 233;
const NUKE_MISSILE = 316;
const NUKE_BLAST = 318;
const NUKE_IMAGES = [NUKE_DOT, NUKE_MISSILE, NUKE_BLAST];
const NUKE_HOLD = sec(2.5);
// The missile falls on its target from straight above it, from this far.
const NUKE_FALL = 340;
const NUKE_ASIDE = 64;
const GHOST = 1;
const GHOST_REACH = 14 * 32;
const DROP_AFTER = sec(4);
const DROP_LEAD = 0.15;

// fightSeconds clusters each second's heat into fights: centre, bounds and score, with the value that died
// near it.
export function fightSeconds(heat, deaths, count) {
  const seconds = Math.ceil(count / FPS);
  const bySecond = Array.from({ length: seconds }, () => []);
  for (const h of heat) {
    const s = Math.floor(h.frame / FPS);
    if (s >= 0 && s < seconds) bySecond[s].push(h);
  }
  return bySecond.map((cells, s) => {
    const fights = [];
    const sorted = [...cells].sort((a, b) => b.shots - a.shots);
    for (const c of sorted) {
      const f = fights.find((x) => Math.hypot(x.x - c.x, x.y - c.y) <= FIGHT_JOIN + x.r);
      if (f) {
        const n = f.shots + c.shots;
        f.x = (f.x * f.shots + c.x * c.shots) / n;
        f.y = (f.y * f.shots + c.y * c.shots) / n;
        f.shots = n;
        f.x0 = Math.min(f.x0, c.x - HEAT_CELL / 2);
        f.y0 = Math.min(f.y0, c.y - HEAT_CELL / 2);
        f.x1 = Math.max(f.x1, c.x + HEAT_CELL / 2);
        f.y1 = Math.max(f.y1, c.y + HEAT_CELL / 2);
        f.r = Math.max(f.x1 - f.x0, f.y1 - f.y0) / 2;
      } else {
        fights.push({ x: c.x, y: c.y, shots: c.shots, x0: c.x - HEAT_CELL / 2, y0: c.y - HEAT_CELL / 2, x1: c.x + HEAT_CELL / 2, y1: c.y + HEAT_CELL / 2, r: HEAT_CELL / 2 });
      }
    }
    const melee = deaths.filter((d) => MELEE.has(d.killerType) && d.killer >= 0 && d.killer !== d.owner && Math.abs(Math.floor(d.frame / FPS) - s) <= 1);
    for (const d of melee) {
      if (fights.some((f) => Math.hypot(d.x - f.x, d.y - f.y) <= DEATH_REACH + f.r)) continue;
      const near = melee.filter((o) => Math.hypot(o.x - d.x, o.y - d.y) <= DEATH_REACH);
      if (near.length < MELEE_MIN) continue;
      const xs = near.map((o) => o.x);
      const ys = near.map((o) => o.y);
      const box = { x0: Math.min(...xs) - HEAT_CELL / 2, y0: Math.min(...ys) - HEAT_CELL / 2, x1: Math.max(...xs) + HEAT_CELL / 2, y1: Math.max(...ys) + HEAT_CELL / 2 };
      fights.push({ ...middleOf(near), ...box, shots: 0, r: Math.max(box.x1 - box.x0, box.y1 - box.y0) / 2 });
    }
    for (const f of fights) {
      const slain = melee.filter((d) => Math.hypot(d.x - f.x, d.y - f.y) <= DEATH_REACH + f.r).length;
      f.value = 0;
      f.workers = 0;
      for (const d of deaths) {
        if (Math.floor(d.frame / FPS) !== s) continue;
        if (Math.hypot(d.x - f.x, d.y - f.y) > DEATH_REACH + f.r) continue;
        f.value += d.value;
        if (WORKERS.has(d.type)) f.workers += 1;
      }
      f.score = Math.max((f.shots / FPS) * SHOT_WEIGHT, slain >= MELEE_MIN ? slain * MELEE_WEIGHT : 0) + f.value * VALUE_WEIGHT + f.workers * WORKER_BONUS;
      f.second = s;
    }
    return fights.filter((f) => f.score > 0);
  });
}

// engagements links each second's fights into fights that last: the same fight a second later is the one
// nearest that has moved less than FIGHT_TRACK. Each engagement has its seconds and its peak.
export function engagements(perSecond, nextId = 1) {
  const all = [];
  let open = [];
  perSecond.forEach((fights, s) => {
    const still = [];
    for (const f of [...fights].sort((a, b) => b.score - a.score)) {
      let best = null;
      let bestGap = FIGHT_TRACK;
      for (const e of open) {
        if (still.includes(e)) continue;
        const last = e.seconds[e.seconds.length - 1];
        const gap = Math.hypot(last.x - f.x, last.y - f.y);
        if (gap < bestGap && s - last.second <= 2) {
          best = e;
          bestGap = gap;
        }
      }
      if (!best) {
        best = { id: nextId, seconds: [], peak: 0 };
        nextId += 1;
        all.push(best);
      }
      best.seconds.push(f);
      best.peak = Math.max(best.peak, f.score);
      still.push(best);
    }
    open = [...still, ...open.filter((e) => !still.includes(e) && s - e.seconds[e.seconds.length - 1].second <= 2)];
  });
  return { list: all, nextId };
}

// widenIn(clip, count) grows a fight's box to the units of every side within FIGHT_SIDES of it.
export const widenIn = (clip, count) => (f, second) => {
  const track = trackAt(clip.tracks, Math.min(count - 1, Math.round(second * FPS)));
  if (!track) return f;
  const box = { ...f };
  forEachDot(track, (tx, ty, tw, th, owner) => {
    if (owner >= 8) return;
    const x = (tx + tw / 2) * 32;
    const y = (ty + th / 2) * 32;
    if (x < f.x0 - FIGHT_SIDES || x > f.x1 + FIGHT_SIDES || y < f.y0 - FIGHT_SIDES || y > f.y1 + FIGHT_SIDES) return;
    box.x0 = Math.min(box.x0, x);
    box.y0 = Math.min(box.y0, y);
    box.x1 = Math.max(box.x1, x);
    box.y1 = Math.max(box.y1, y);
  });
  return box;
};

const fightAt = (e, s) => e.seconds.find((f) => f.second === s) || null;
const scoreAt = (e, s) => fightAt(e, s)?.score || 0;
const fightWidth = (f) => Math.min(FIGHT_W_MAX, Math.max(FIGHT_W_MIN, Math.max(f.x1 - f.x0, (f.y1 - f.y0) * (4 / 3)) + 2 * FIGHT_PAD));

// framing is the shot of an engagement from second s: the box around where it fights over FRAME_AHEAD seconds,
// widened (widen(box, second)) to the armies on both sides.
export function framing(e, s, widen = null) {
  const ahead = e.seconds.filter((f) => f.second >= s && f.second <= s + FRAME_AHEAD);
  const first = ahead[0] || e.seconds.find((f) => f.second > s) || e.seconds[e.seconds.length - 1];
  const box = (ahead.length ? ahead : [first]).map((f) => (widen ? widen(f, f.second) : f)).reduce((b, f) => ({
    x0: Math.min(b.x0, f.x0), y0: Math.min(b.y0, f.y0), x1: Math.max(b.x1, f.x1), y1: Math.max(b.y1, f.y1),
  }), { x0: Infinity, y0: Infinity, x1: -Infinity, y1: -Infinity });
  return { x: (box.x0 + box.x1) / 2, y: (box.y0 + box.y1) / 2, w: fightWidth(box), score: first.score, value: first.value, box };
}

// spills is a fight second whose box is no longer inside the shot.
const spills = (f, shot) => {
  const hw = (shot.w / 2) * SPILL;
  const hh = ((shot.w * 0.75) / 2) * SPILL;
  return f.x0 < shot.x - hw || f.x1 > shot.x + hw || f.y0 < shot.y - hh || f.y1 > shot.y + hh;
};

// onwards is the shot on screen as the stretch of count frames after it counts time.
const onwards = (cur, count) => ({
  ...cur,
  since: cur.since - count,
  ...(cur.glance ? { glance: { ...cur.glance, until: cur.glance.until - count } } : {}),
  ...(cur.at ? { at: { ...cur.at, second: cur.at.second - count / FPS } } : {}),
});

// observerShots decides, second by second, what the Observer shows: the biggest fight, arriving at it LEAD
// early, staying at least MIN_DWELL on any shot and switching fights only for a much bigger one; with no fight,
// an army on its way to the enemy (marchAt(frame)), followed as it goes, for that is how fights start; with
// neither, each player in turn: what spots(slot, frame) picks, or where that player is looking. povs maps each
// player's slot to their centre per frame. What sightAt(frame) gives comes before all of it, unless the fight on
// screen shows it already; when it holds, even then. Returns the shots and the state to go on from: a fight on screen
// goes on in the next stretch (uncontested(fight second) says which have one side only), whose engagements are numbered anew, as the one nearest where it was.
export function observerShots({ count, fights, povs, players, state = null, spots = null, widen = null, marchAt = null, sightAt = null, pending = null, uncontested = () => false }) {
  const seconds = Math.ceil(count / FPS);
  const { list } = fights;
  let cur = state?.cur || null;
  let turn = state?.turn || 0;
  const shots = [];
  const begin = (frame, shot) => {
    for (let i = shots.length - 1; i >= 0 && shots[i].frame > frame; i -= 1) shots.splice(i, 1);
    cur = { ...shot, since: frame };
    shots.push({ frame, ...shot });
    if (shot.kind === 'fight' && shot.w > FIGHT_W_CLOSE) {
      cur.w = FIGHT_W_CLOSE;
      cur.glance = { until: frame + FIGHT_OVERVIEW, w: shot.w };
      if (cur.glance.until < count) shots.push({ ...shot, frame: cur.glance.until, w: FIGHT_W_CLOSE, follow: true });
    }
  };
  if (state && cur?.kind === 'fight') {
    const carried = { kind: 'fight', id: cur.id, x: cur.x, y: cur.y, w: cur.w, follow: true };
    if (cur.glance?.until > 0) shots.push({ ...carried, frame: 0, w: cur.glance.w });
    shots.push({ ...carried, frame: Math.max(0, cur.glance?.until || 0) });
    let nearest = FIGHT_TRACK;
    let id = null;
    for (const e of cur.at ? list : []) {
      const gap = Math.hypot(e.seconds[0].x - cur.at.x, e.seconds[0].y - cur.at.y);
      if (e.seconds[0].second > 2 || gap >= nearest) continue;
      nearest = gap;
      id = e.id;
    }
    cur = { ...cur, id };
  }
  const alone = new Map();
  const weightOf = (e, s) => {
    const f = e.seconds.findLast((x) => x.second <= s + 1) || e.seconds[0];
    if (!alone.has(f)) alone.set(f, uncontested(f));
    return alone.get(f) ? UNCONTESTED : 1;
  };
  const bestFight = (s) => {
    let best = null;
    for (const e of list) {
      const now = scoreAt(e, s);
      const soon = Math.max(...Array.from({ length: Math.ceil(LEAD / FPS) + 1 }, (_, i) => scoreAt(e, s + i)));
      const score = Math.max(now, soon * 0.8);
      if (score < FIGHT_MIN) continue;
      const worth = score * weightOf(e, s);
      if (worth > (best?.worth ?? 0)) best = { e, score, worth };
    }
    return best;
  };
  const workShot = (spot) => ({ kind: 'player', slot: spot.slot, x: spot.x, y: spot.y, w: OBSERVER_CLOSEST_W, pick: spot.unit });
  const playerShot = (frame) => {
    const slots = players.filter((p) => povs.has(p));
    if (!slots.length) return null;
    const started = pending?.(frame);
    if (started) return workShot(started);
    const slot = slots[turn % slots.length];
    turn += 1;
    const spot = spots?.(slot, frame);
    if (spot) return { kind: 'player', slot, x: spot.x, y: spot.y, w: OBSERVER_CLOSEST_W, pick: spot.unit, pov: Boolean(spot.pov) };
    const at = povs.get(slot)[Math.min(frame, count - 1)];
    return at ? { kind: 'player', slot, x: at.x, y: at.y, w: OBSERVER_CLOSEST_W } : null;
  };
  const engagementOf = (id) => list.find((e) => e.id === id);
  for (let s = 0; s < seconds; s += 1) {
    const frame = Math.min(count - 1, Math.round(s * FPS));
    const dwell = cur ? frame - cur.since : Infinity;
    const best = bestFight(s);
    const sight = sightAt?.(frame);
    if (sight && cur?.id === sight.id) {
      cur = { ...cur, x: sight.x, y: sight.y };
      shots.push({ frame, kind: cur.kind, id: sight.id, slot: sight.slot, x: sight.x, y: sight.y, w: cur.w, follow: true });
      continue;
    }
    if (sight && (sight.holds || !(cur?.kind === 'fight' && inScreen(sight.at, cur, { w: cur.w, h: cur.w * 0.75 }, SPILL)))) {
      begin(frame, { kind: sight.kind || 'sighting', id: sight.id, slot: sight.slot, x: sight.x, y: sight.y, w: OBSERVER_CLOSEST_W, pick: sight.unit });
      continue;
    }
    if (cur?.kind === 'fight') {
      const e = engagementOf(cur.id);
      const seen = e?.seconds.findLast((f) => f.second <= s + 1);
      if (seen) cur = { ...cur, at: { x: seen.x, y: seen.y, second: seen.second } };
      const lastActive = cur.at?.second ?? -Infinity;
      const mine = e ? Math.max(scoreAt(e, s), scoreAt(e, s + 1)) : 0;
      const over = (s - lastActive) * FPS >= AFTERMATH;
      const weight = e ? weightOf(e, s) : 1;
      const ratio = best && weight < weightOf(best.e, s) ? 1 : SWITCH_RATIO;
      if (best && best.e.id !== cur.id && ((dwell >= MIN_DWELL && best.score > ratio * Math.max(mine * weight, FIGHT_MIN)) || (dwell >= URGENT_DWELL && best.score > URGENT_RATIO * Math.max(mine, FIGHT_MIN)))) {
        const f = framing(best.e, s, widen);
        begin(frame, { kind: 'fight', id: best.e.id, x: f.x, y: f.y, w: f.w, score: Math.round(best.score), value: f.value });
        continue;
      }
      if (!over) {
        const f = e && fightAt(e, s);
        if (f && frame >= (cur.glance?.until ?? 0) && spills(f, cur)) {
          const shot = framing(e, s, widen);
          cur = { ...cur, x: shot.x, y: shot.y, w: Math.min(FIGHT_W_CLOSE, Math.max(shot.w, cur.w)) };
          shots.push({ frame, kind: 'fight', id: e.id, x: cur.x, y: cur.y, w: cur.w, score: Math.round(f.score), value: f.value, follow: true });
        }
        continue;
      }
      if (dwell < (best ? URGENT_DWELL : MIN_DWELL)) continue;
      if (best) {
        const f = framing(best.e, s, widen);
        begin(frame, { kind: 'fight', id: best.e.id, x: f.x, y: f.y, w: f.w, score: Math.round(best.score), value: f.value });
      } else {
        const m = marchAt?.(frame);
        const p = m ? { kind: 'march', ...m } : playerShot(frame);
        if (p) begin(frame, p);
      }
      continue;
    }
    if (best && (!cur || dwell >= MACRO_INTERRUPT)) {
      const f = framing(best.e, s, widen);
      begin(frame, { kind: 'fight', id: best.e.id, x: f.x, y: f.y, w: f.w, score: Math.round(best.score), value: f.value });
      continue;
    }
    const m = marchAt?.(frame);
    const missed = m && !m.drop && !(m.rank >= ACTION_RANK) && cur?.kind === 'march' && dwell >= MARCH_PEEK ? pending?.(frame) : null;
    if (missed) {
      begin(frame, workShot(missed));
      continue;
    }
    if (m && cur?.kind === 'march' && cur.id === m.id) {
      cur = { ...cur, x: m.x, y: m.y, w: m.w };
      shots.push({ frame, kind: 'march', id: m.id, slot: m.slot, x: m.x, y: m.y, w: m.w, follow: true });
      continue;
    }
    const action = m?.rank >= ACTION_RANK && m.rank > (cur?.rank || 0) && (m.rank > TOP_SCENE || !(cur?.rank >= ACTION_RANK));
    const leaveMarch = cur?.kind === 'march' && (m || !cur.drop) && dwell >= (action ? MACRO_INTERRUPT : cur.brief ?? MIN_DWELL);
    if (m && (!cur || (m.drop && !cur.drop && cur.kind !== 'player') || leaveMarch || (cur.kind !== 'march' && dwell >= MACRO_INTERRUPT))) {
      begin(frame, { kind: 'march', ...m });
      continue;
    }
    if (!cur || dwell >= PLAYER_DWELL) {
      const p = playerShot(frame);
      if (p) begin(frame, p);
      continue;
    }
    if (cur.kind === 'player' && (cur.pov || !cur.pick)) {
      const at = povs.get(cur.slot)?.[frame];
      const screen = { w: cur.w, h: cur.w * 0.75 };
      if (at && !inScreen(at, cur, screen, 1 + PLAYER_STRAY)) {
        cur = { ...cur, x: at.x, y: at.y };
        shots.push({ frame, kind: 'player', slot: cur.slot, x: at.x, y: at.y, w: cur.w, follow: true });
      }
    }
  }
  shots.sort((a, b) => a.frame - b.frame);
  return { shots, end: { cur: cur ? onwards(cur, count) : null, turn } };
}

// createAutoCam is the camera for one way of watching (pov: OBSERVER or a player's id) over one game, whose
// players are playerIds; each clip says which slot each player is in. Its
// centres(clip) gives the camera per frame of a clip, {x, y, w} in map pixels, going on from the clip before
// when they follow on. sightings() are the moments a player first sees something that matters: { second, player,
// types, label }, types being the unit types seen. shotAt(frame) is what the camera was showing at a game frame and why.
export function createAutoCam({ pov, playerIds, mapWidth = 0, mapHeight = 0, sightings = () => [], news = () => [] }) {
  let last = null;
  const history = [];
  const povStates = new Map();
  let observerState = null;
  let lastCentre = null;
  let fightIds = 1;
  let pvz = createPvzWatch(OBSERVER_CLOSEST_W);
  let zvz = createZvzWatch(OBSERVER_CLOSEST_W);
  let opening = createOpeningWatch(OBSERVER_CLOSEST_W);
  const glanced = new Map();
  const trips = new Map();
  const clickedBuilds = new Set();
  let zvzSlots = null;
  const spireEnds = new Map();
  const picks = [];
  const sights = new Map();
  let nukes = [];
  const firsts = new Map();
  const told = new Map();
  const visited = new Map();
  // A building looks like any other while it goes up, so the first of each kind a player starts is clicked.
  const shownKinds = new Set();
  const reset = () => {
    povStates.clear();
    observerState = null;
    lastCentre = null;
    history.length = 0;
    picks.length = 0;
    sights.clear();
    nukes = [];
    visited.clear();
    pvz = createPvzWatch(OBSERVER_CLOSEST_W);
    zvz = createZvzWatch(OBSERVER_CLOSEST_W);
    opening = createOpeningWatch(OBSERVER_CLOSEST_W);
    glanced.clear();
    trips.clear();
    clickedBuilds.clear();
  };
  // A player's spot is what they are doing: an expansion going up, tech about to finish, or else where they
  // look, with what they have selected clicked.
  const spotsIn = (clip, povs, watch, catchUp) => (slot, frame) => {
    const work = workSpot(clip, slot, frame) || (catchUp && clip.from + frame <= OPENING_UNTIL ? missedSpot(clip, slot, frame) : null);
    if (work) return work;
    const found = watch?.spotAt(unitsAt(clip, frame), slot, clip.from + frame);
    if (found) return found;
    const pov = povs.get(slot)?.[frame];
    if (!pov) return null;
    const at = unitsDrawn(clip, frame);
    const unit = selectedAt(clip.selections, slot, frame).find((u) => at.has(u)) || 0;
    return { x: pov.x, y: pov.y, unit, pov: true };
  };
  const workSpot = (clip, slot, frame, tech = true) => {
    const track = trackAt(clip.tracks, frame);
    if (!track) return null;
    const at = unitsDrawn(clip, frame);
    const now = clip.from + frame;
    let best = null;
    for (const w of worksIn(track)) {
      if (now - (visited.get(w.unit) ?? -Infinity) < REVISIT) continue;
      const stat = statOf(track, w.unit);
      const d = at.get(w.unit);
      if (!d || stat?.owner !== slot) continue;
      const firstOfKind = w.kind === 'build' && !shownKinds.has(`${slot}:${stat.type}`);
      const score = w.kind === 'build' && TOWN_HALLS.has(stat.type) ? 3
        : tech && (w.kind === 'research' || w.kind === 'upgrade') && w.done >= TECH_DONE ? 2 + w.done
          : firstOfKind ? 2.5 : 0;
      if (score && (!best || score > best.score)) best = { x: d.x, y: d.y, unit: w.unit, score, kind: `${slot}:${stat.type}` };
    }
    if (!best) return null;
    visited.set(best.unit, now);
    shownKinds.add(best.kind);
    return best;
  };
  // missedSpot is a building of a kind of slot's that went up while the camera was elsewhere, or null.
  const missedSpot = (clip, slot, frame) => {
    const missed = unitsAt(clip, frame).filter((u) => u.owner === slot && u.type >= FIRST_BUILDING && !BASES.has(u.type) && !shownKinds.has(`${slot}:${u.type}`));
    const u = missed.find((x) => !PLAIN_BUILDINGS.has(x.type)) || missed[0];
    if (!u) return null;
    visited.set(u.unit, clip.from + frame);
    shownKinds.add(`${slot}:${u.type}`);
    return { x: u.x, y: u.y, unit: u.unit };
  };
  // glanceOf lets a player's scouts through one glance at a time, while they move.
  const scoutKey = (s) => `${s.owner}:${WORKERS.has(s.type)}`;
  const glanceOf = (clip, count) => (s, frame) => {
    const now = clip.from + frame;
    const seen = glanced.get(scoutKey(s));
    if (seen && now - seen.since < SCOUT_GLANCE) return seen.unit === s.unit;
    if (seen && (!WORKERS.has(s.type) || now - seen.since < SCOUT_AGAIN)) return false;
    const other = frame >= sec(1) ? frame - sec(1) : Math.min(count - 1, frame + sec(1));
    const d = unitsDrawn(clip, other).get(s.unit);
    return Boolean(d) && Math.hypot(d.x - s.x, d.y - s.y) >= SCOUT_MOVING;
  };
  // tripIn is whether an army or a drop on its way, middled at c, is worth watching at a frame.
  const tripIn = (clip, povs) => (m, c, frame) => {
    const now = clip.from + frame;
    const theirs = unitsAt(clip, frame).filter((u) => u.type >= FIRST_BUILDING && u.owner !== m.slot);
    const farFrom = (p) => Math.min(Infinity, ...theirs.map((b) => Math.hypot(b.x - p.x, b.y - p.y)));
    const far = farFrom(c);
    const goal = farFrom({ x: m.tx, y: m.ty });
    const turnsAway = m.drop && far <= TRIP_NEARING && goal > TRIP_NEARING;
    const key = Math.min(...m.units);
    const known = trips.get(key);
    const trip = known && now - known.last < TRIP_OVER ? known : { since: now, seen: now };
    trip.leaving = turnsAway || (trip.leaving && goal > TRIP_BACK);
    const shot = { ...c, w: OBSERVER_CLOSEST_W };
    if ([...povs.values()].some((track) => track[frame] && inShot(track[frame], shot))) trip.seen = now;
    trip.last = now;
    trips.set(key, trip);
    if (trip.leaving) return false;
    return far <= TRIP_NEARING || now - (m.drop ? trip.since : Math.max(trip.since, trip.seen)) < TRIP_GLANCE;
  };
  // buildToClick is a building going up in a shot that has not been clicked yet, or 0.
  const buildToClick = (clip, frame, shot) => {
    const work = workOnAt(clip, frame);
    const u = unitsAt(clip, frame).find((x) => x.type >= FIRST_BUILDING && !clickedBuilds.has(x.unit) && inShot(x, shot) && work(x.unit)?.kind === 'build');
    if (!u) return 0;
    clickedBuilds.add(u.unit);
    shownKinds.add(`${u.owner}:${u.type}`);
    return u.unit;
  };
  // uncontestedIn is whether only one player has anything that could fight, or a worker to lose, around a fight.
  const uncontestedIn = (clip, count) => (f) => {
    const near = unitsAt(clip, Math.min(count - 1, Math.round(f.second * FPS))).filter((u) => u.x >= f.x0 - FIGHT_SIDES && u.x <= f.x1 + FIGHT_SIDES && u.y >= f.y0 - FIGHT_SIDES && u.y <= f.y1 + FIGHT_SIDES);
    const flown = near.some((u) => FLYERS.has(u.type));
    const fights = (u) => (u.type < FIRST_BUILDING ? !BYSTANDERS.has(u.type) : DEFENCES.has(u.type) || (flown && AIR_DEFENCES.has(u.type)));
    return new Set(near.filter(fights).map((u) => u.owner)).size < 2;
  };
  // The Observer always has something in the shot clicked: what the shot is about, in a fight the unit hurt the
  // most, and, once that dies or leaves the shot, whatever stands nearest its middle.
  const notePicks = (clip, shots, count, carried, clickBuilds) => {
    const cuts = shots.filter((x) => !x.follow);
    if (carried && cuts[0]?.frame !== 0) cuts.unshift({ ...carried, frame: 0, pick: picks[picks.length - 1]?.unit });
    cuts.forEach((shot, i) => {
      const until = i + 1 < cuts.length ? cuts[i + 1].frame : count;
      let unit = shot.pick || 0;
      let clicked = shot === cuts[0] && carried && shot.frame === 0 ? 0 : -Infinity;
      let noted = false;
      let building = 0;
      let buildingUntil = 0;
      for (let f = shot.frame; f < until; f += PICK_CHECK) {
        const box = shots.findLast((x) => x.frame <= f && x.frame >= shot.frame) || shot;
        if (shot.kind === 'fight' && f - clicked >= FIGHT_PICK) {
          unit = mostHurt(clip, f, box, count) || unit;
          clicked = f;
        }
        if (building && f >= buildingUntil) {
          building = 0;
          unit = shot.pick || 0;
          clicked = -Infinity;
        }
        if (clickBuilds && !building && shot.kind !== 'player' && clip.from + f <= OPENING_UNTIL && f - shot.frame >= BUILD_PICK_AFTER) {
          building = buildToClick(clip, f, box);
          buildingUntil = f + BUILD_PICK;
        }
        if (building) unit = building;
        if (!standsIn(clip, f, box, unit)) unit = standIn(clip, f, box, shot.kind === 'player' ? shot.slot : null);
        if (noted && picks[picks.length - 1].unit === unit) continue;
        picks.push({ frame: clip.from + f, unit });
        noted = true;
      }
    });
  };
  // findFirsts finds the units the news is about as they come out.
  const findFirsts = (clip, count, latest) => {
    for (const n of latest) {
      const id = `${n.slot}:${n.type}`;
      if (n.kind !== 'unit' || firsts.has(id)) continue;
      const until = Math.min(count, n.frame - clip.from + FIRST_LOOKED);
      for (let f = Math.max(0, n.frame - clip.from - FPS); f < until; f += 2) {
        const out = unitsAt(clip, Math.round(f)).find((u) => u.owner === n.slot && u.type === n.type);
        if (!out) continue;
        firsts.set(id, { unit: out.unit, label: n.label, from: clip.from + Math.round(f) });
        break;
      }
    }
  };
  // sightsIn follows the sightings a clip plays: sightAt(frame) is the one on then, or null.
  const sightsIn = (clip, count) => {
    const on = [];
    for (const s of sightings()) {
      const at = Math.round(s.second * FPS) - clip.from;
      if (at + SIGHT_HOLD <= 0 || at - SIGHT_LEAD >= count) continue;
      const id = `sighting:${s.second}`;
      const slot = clip.slots?.get(Number(s.player));
      if (!sights.has(id) && slot != null) {
        const unit = firstSeen(clip, Math.max(0, at), Math.min(count, at + SIGHT_LOOKED), slot, s.types);
        if (unit) sights.set(id, { id, unit, slot, label: s.label, from: clip.from + at - SIGHT_LEAD, seen: clip.from + at, until: clip.from + at + SIGHT_HOLD });
      }
      if (sights.has(id)) on.push(sights.get(id));
    }
    return (frame) => {
      const s = on.find((x) => clip.from + frame >= x.from && clip.from + frame < x.until);
      const d = s && unitsDrawn(clip, frame).get(s.unit);
      if (!d) return null;
      const by = nearestOf(clip, frame, d, s.slot);
      return { id: s.id, unit: s.unit, slot: s.slot, at: { x: d.x, y: d.y }, x: by ? d.x + (by.x - d.x) * SIGHT_LEAN : d.x, y: by ? d.y + (by.y - d.y) * SIGHT_LEAN : d.y };
    };
  };
  // nukesIn follows the nukes a clip plays, by what the game draws of them: nukeAt(frame) is the first still going,
  // framed on its target with some of the way to the Ghost, or null.
  const nukesIn = (clip) => {
    if (NUKE_IMAGES.some((id) => clip.images?.includes(id))) {
      for (let f = 0; f < clip.frames.length; f += 1) {
        const now = clip.from + f;
        for (const d of clip.frames.at(f)) {
          if (!NUKE_IMAGES.includes(d.image)) continue;
          const nuke = nukes.find((n) => now <= n.last + NUKE_HOLD && (d.image === NUKE_DOT
            ? d.owner === n.slot && d.x === n.x && d.y === n.y
            : Math.abs(d.x - n.x) <= NUKE_ASIDE && d.y >= n.y - NUKE_FALL && d.y <= n.y + NUKE_ASIDE));
          if (nuke) {
            nuke.last = Math.max(nuke.last, now);
            continue;
          }
          if (d.image !== NUKE_DOT) continue;
          let ghost = null;
          for (const u of unitsAt(clip, f)) {
            const dist = Math.hypot(u.x - d.x, u.y - d.y);
            if (u.owner === d.owner && u.type === GHOST && dist <= (ghost?.dist ?? GHOST_REACH)) ghost = { ...u, dist };
          }
          nukes.push({ slot: d.owner, x: d.x, y: d.y, from: now, last: now, unit: ghost?.unit || 0, view: ghost ? { x: d.x + (ghost.x - d.x) * SIGHT_LEAN, y: d.y + (ghost.y - d.y) * SIGHT_LEAN } : { x: d.x, y: d.y } });
        }
      }
    }
    return (frame) => {
      const now = clip.from + frame;
      const n = nukes.find((x) => now >= x.from && now < x.last + NUKE_HOLD);
      return n ? { id: `nuke:${n.from}:${n.x}:${n.y}`, kind: 'nuke', holds: true, unit: n.unit, slot: n.slot, at: { x: n.x, y: n.y }, ...n.view } : null;
    };
  };
  const povTrack = (clip, slot, fightsPerSecond) => {
    const st = povStates.get(slot) || null;
    const count = clip.frames.length;
    const { jumps, end } = povJumps(clip.looks || [], slot, st, exploredBy(clip, slot));
    const watched = attackLooks({ looks: clip.looks || [], slot, fightsPerSecond, tracks: clip.tracks || [], count });
    const moves = [...jumps, ...watched].sort((a, b) => a.frame - b.frame).map((j) => ({ ...j, w: POV_W }));
    const track = scrollTrack(moves, count, st?.at ? { ...st.at, w: POV_W } : null);
    const last = track[count - 1];
    povStates.set(slot, { ...end, at: last ? { x: last.x, y: last.y } : end.at });
    return track;
  };
  // A player who gives no command in a stretch says nothing about where they look, but the camera must still stand
  // somewhere: at their base, else their units, else a base nobody owns, as theirs is once they leave the game,
  // else any base, else the middle of the map.
  const restingAt = (clip, slot = null) => {
    let at = { x: mapWidth / 2, y: mapHeight / 2 };
    let least = 4;
    eachUnit(clip, 0, (st, d) => {
      const base = BASES.has(st.type);
      const rank = st.owner === slot ? (base ? 0 : 1) : base ? (st.owner >= 8 ? 2 : 3) : 4;
      if (rank >= least) return;
      least = rank;
      at = d;
    });
    return { x: at.x, y: at.y, w: POV_W };
  };
  const exploredBy = (clip, slot) => {
    if (!mapWidth || !mapHeight || !clip.fog?.length) return null;
    const fog = createFog(Math.ceil(mapWidth / 32), Math.ceil(mapHeight / 32), 1 << slot);
    return (frame, x, y) => {
      fog.at(clip.fog, frame);
      return fog.explored(x, y);
    };
  };
  const centres = (clip) => {
    const count = clip.frames.length;
    const follows = last && clip.from >= last.from && clip.from <= last.end + 1;
    if (!follows) reset();
    last = { from: clip.from, end: clip.from + count - 1 };
    const slotOf = (id) => clip.slots?.get(Number(id));
    if (pov !== OBSERVER) {
      const slot = slotOf(pov);
      const track = slot == null ? [] : povTrack(clip, slot, fightSeconds(clip.heat || [], clip.deaths || [], count));
      return fill(track, count, restingAt(clip, slot)).map((c) => ({ ...c, screen: true }));
    }
    const listed = playerIds.map(slotOf).filter((slot) => slot != null);
    const slots = listed.length ? listed : [...new Set((clip.looks || []).map((l) => l.owner))];
    const perSecond = fightSeconds(clip.heat || [], clip.deaths || [], count);
    const povs = new Map(slots.map((slot) => [slot, fill(povTrack(clip, slot, perSecond), count)]));
    const fights = engagements(perSecond, fightIds);
    fightIds = fights.nextId;
    const latest = news().map((n) => ({ ...n, frame: Math.round(n.second * FPS), slot: slotOf(n.player) }));
    findFirsts(clip, count, latest);
    const starting = unitsAt(clip, 0);
    const watch = isPvz(starting, slots) ? pvz : null;
    zvzSlots = isZvz(starting, slots) ? slots : null;
    const inOpening = !watch && !zvzSlots && slots.length === 2;
    const allowed = glanceOf(clip, count);
    const scouts = scoutsIn(clip, slots, zvzSlots ? null : allowed);
    const glancing = (frame) => {
      const s = scouts(frame);
      const now = clip.from + frame;
      if (s && !(now - glanced.get(s.key)?.since < SCOUT_GLANCE)) glanced.set(s.key, { unit: s.pick, since: now });
      return s;
    };
    const marchAt = orElse(
      marchesIn(clip, slots, count, tripIn(clip, povs)),
      zvzSlots ? (frame) => zvz.sceneAt(movingAt(clip, frame, count), clip.from + frame, latest, workOnAt(clip, frame))
        : watch ? (frame) => watch.sceneAt(unitsAt(clip, frame), clip.from + frame, latest)
          : inOpening ? (frame) => opening.sceneAt(movingAt(clip, frame, count), slots, clip.from + frame, workOnAt(clip, frame)) : null,
      zvzSlots ? (frame) => zvz.glanceAt(scouts(frame), clip.from + frame) : glancing,
    );
    // While an army or a scout is followed, a building someone starts is still worth a look.
    const pending = watch && ((frame) => {
      for (const slot of slots) {
        const spot = workSpot(clip, slot, frame, false);
        if (spot) return { ...spot, slot };
      }
      return null;
    });
    const { shots, end } = observerShots({ count, fights, povs, players: slots, state: observerState, spots: spotsIn(clip, povs, watch, inOpening), widen: widenIn(clip, count), marchAt, pending, uncontested: uncontestedIn(clip, count), sightAt: orFirst(nukesIn(clip), sightsIn(clip, count)) });
    notePicks(clip, shots, count, observerState?.cur, inOpening);
    observerState = end;
    const idOf = new Map([...(clip.slots || new Map())].map(([id, slot]) => [slot, id]));
    shots.forEach((x) => history.push({ ...x, frame: clip.from + x.frame, player: x.slot != null ? idOf.get(x.slot) : undefined }));
    const track = fill(glide(shots, count, lastCentre, OBSERVER_EASE_S, OBSERVER_CLOSEST_W * OBSERVER_PAN_SCREENS), count, lastCentre || restingAt(clip)).map((c) => ({ ...c, closest: OBSERVER_CLOSEST_W }));
    lastCentre = track[count - 1] || lastCentre;
    return track;
  };
  const shotAt = (frame) => {
    let found = null;
    for (const s of history) {
      if (s.frame > frame) break;
      if (!s.follow) found = s;
    }
    return found;
  };
  const pickAt = (frame) => {
    let unit = 0;
    for (const p of picks) {
      if (p.frame > frame) break;
      unit = p.unit;
    }
    return unit;
  };
  // sightingAt is what the Observer calls out at a game frame: the unit just spotted and what to say over it.
  const sightingAt = (frame) => {
    const s = [...sights.values()].find((x) => frame >= x.seen && frame < x.until);
    return s ? { unit: s.unit, label: s.label } : null;
  };
  // newsAt lists the upgrades that just finished at a game frame, to say on screen, and firstsAt the units just out
  // that are a player's first, to label from when each is first in view ({ x, y, w, h }, map pixels).
  const firstsAt = (frame, clip, view) => [...firsts.values()].flatMap((x) => {
    if (frame < x.from || frame >= x.from + FIRST_WAITS + FIRST_LABELLED) return [];
    const d = clip.frames.at(frame - clip.from)?.find((o) => o.unit === x.unit);
    if (!d || d.x < view.x || d.x > view.x + view.w || d.y < view.y || d.y > view.y + view.h) return [];
    if (x.seen == null) x.seen = frame;
    return frame < x.seen + FIRST_LABELLED ? [{ ...x, x: d.x, y: d.y, saw: d.seen }] : [];
  });
  // labelsAt is what to say over the units in view of a ZvZ at a game frame, see zvzLabels.
  const labelsAt = (frame, clip, view) => {
    if (!zvzSlots) return [];
    const at = frame - clip.from;
    const inView = (u) => u.x >= view.x && u.x <= view.x + view.w && u.y >= view.y && u.y <= view.y + view.h;
    const latest = news().map((n) => ({ ...n, frame: Math.round(n.second * FPS), slot: clip.slots?.get(Number(n.player)) }));
    return zvzLabels({ units: unitsAt(clip, at), slots: zvzSlots, now: frame, news: latest, workOn: workOnAt(clip, at), inView, ends: spireEnds });
  };
  const newsAt = (frame, clip, view) => news().filter((n) => {
    const since = frame - Math.round(n.second * FPS);
    if (n.kind === 'unit' || since < 0 || since >= NEWS_WAITS + NEWS_LATE) return false;
    const slot = clip.slots?.get(Number(n.player));
    if (!(told.get(n.name) <= frame)) {
      const shown = since >= NEWS_WAITS || unitsAt(clip, frame - clip.from).some((u) => u.owner === slot && u.type === n.type
        && u.x >= view.x && u.x <= view.x + view.w && u.y >= view.y && u.y <= view.y + view.h);
      if (!shown) return false;
      told.set(n.name, frame);
    }
    return frame < told.get(n.name) + NEWS_LATE;
  });
  return { pov, centres, shotAt, sightingAt, newsAt, firstsAt, labelsAt, pickAt, recentShots: (frame, n = 6) => history.filter((s) => !s.follow && s.frame <= frame).slice(-n) };
}

// marchesIn finds the armies the players send at the enemy in a clip: an order to a point far from the units
// given it and near the enemy's units, by at least MARCH_MIN fighting units or a transport. marchAt(frame) is
// the one under way then, framed around its units and some of the way ahead, or null once it arrives. worth(march,
// middle, frame) says which are worth it.
export function marchesIn(clip, slots, count, worth = null) {
  const marches = [];
  for (const l of clip.looks || []) {
    if (l.kind !== LOOK.TARGET || !slots.includes(l.owner)) continue;
    const track = trackAt(clip.tracks, l.frame);
    if (!track) continue;
    const at = unitsDrawn(clip, l.frame);
    const units = selectedAt(clip.selections, l.owner, l.frame).filter((u) => {
      const t = statOf(track, u)?.type;
      return t != null && at.has(u) && !NOT_ARMY.has(t);
    });
    const loaded = units.filter((u) => TRANSPORTS.has(statOf(track, u).type) && cargoOf(track, u).length);
    const drop = loaded.length > 0;
    if (units.length < MARCH_MIN && !drop) continue;
    const c = middleOf(units.map((u) => at.get(u)));
    if (Math.hypot(l.x - c.x, l.y - c.y) < MARCH_FAR) continue;
    if (!drop) {
      let enemy = false;
      forEachDot(track, (tx, ty, tw, th, owner) => {
        if (owner < 8 && owner !== l.owner && Math.hypot((tx + tw / 2) * 32 - l.x, (ty + th / 2) * 32 - l.y) < MARCH_NEAR) enemy = true;
      });
      if (!enemy) continue;
    }
    let id = `${clip.from}:${l.frame}:${l.owner}`;
    for (const m of marches) {
      if (m.until <= l.frame || !m.units.some((u) => units.includes(u))) continue;
      m.until = l.frame;
      if (m.drop && drop) id = m.id;
    }
    marches.push({ id, slot: l.owner, units: drop ? loaded : units, drop, tx: l.x, ty: l.y, frame: l.frame, until: Math.min(count, l.frame + (drop ? DROP_LONGEST : MARCH_LONGEST)) });
  }
  // A drop's camera stays a few seconds past the unload, on the ground where the cargo lands.
  const unloadedAt = new Map();
  const dropOver = (m, frame) => {
    const key = `${m.id}:${m.frame}`;
    if (!unloadedAt.has(key)) {
      let f = m.frame;
      for (; f < m.until; f += 6) {
        const track = trackAt(clip.tracks, f);
        if (!m.units.some((u) => cargoOf(track, u).length)) break;
      }
      unloadedAt.set(key, f < m.until ? f : Infinity);
    }
    return frame >= unloadedAt.get(key) + DROP_AFTER;
  };
  return (frame) => {
    let best = null;
    for (const m of marches) {
      if (frame < m.frame || frame >= m.until) continue;
      if (best?.drop && !m.drop) continue;
      const at = unitsDrawn(clip, frame);
      const here = m.units.map((u) => at.get(u)).filter(Boolean);
      if (!here.length || (best && best.drop === m.drop && here.length <= best.n)) continue;
      const c = middleOf(here);
      if (m.drop ? dropOver(m, frame) : Math.hypot(m.tx - c.x, m.ty - c.y) < MARCH_ARRIVED) continue;
      if (worth && !worth(m, c, frame)) continue;
      const spread = Math.max(...here.map((d) => Math.max(Math.abs(d.x - c.x) * 2, Math.abs(d.y - c.y) * (8 / 3))));
      const w = Math.min(MARCH_W_MAX, Math.max(OBSERVER_CLOSEST_W, spread + 2 * FIGHT_PAD));
      const away = Math.hypot(m.tx - c.x, m.ty - c.y);
      const lead = Math.min(m.drop ? DROP_LEAD : MARCH_LEAD, (w * 0.75 * MARCH_LEAD_MOST) / Math.max(1, away));
      best = { id: m.id, slot: m.slot, drop: m.drop, n: here.length, pick: m.units.find((u) => at.has(u)) || 0, x: c.x + (m.tx - c.x) * lead, y: c.y + (m.ty - c.y) * lead, w };
    }
    return best;
  };
}

const orFirst = (a, b) => (frame) => a(frame) || b(frame);

// orElse is what to follow at a frame: a drop, then a scene, then an army on its way, then a scout.
const orElse = (marchAt, sceneAt, scoutAt) => (frame) => {
  const march = marchAt(frame);
  if (march?.drop) return march;
  return sceneAt?.(frame) || march || scoutAt(frame);
};

// scoutsIn finds, early in a game, the worker or Overlord a player sent away from home that is nearing the
// enemy's units: it is about to find where they are, or meet the other side's scout. scoutAt(frame) frames it
// with some of the way to the enemy, or is null. allowed(scout, frame) says which are still worth it.
export function scoutsIn(clip, slots, allowed = null) {
  return (frame) => {
    if (clip.from + frame > SCOUT_UNTIL) return null;
    const track = trackAt(clip.tracks, frame);
    if (!track) return null;
    const at = unitsDrawn(clip, frame);
    const halls = [];
    const scouts = [];
    for (const [unit, d] of at) {
      const st = statOf(track, unit);
      if (!st || !slots.includes(st.owner)) continue;
      if (TOWN_HALLS.has(st.type)) halls.push({ owner: st.owner, x: d.x, y: d.y });
      else if (SCOUTS.has(st.type)) scouts.push({ unit, type: st.type, owner: st.owner, x: d.x, y: d.y });
    }
    const enemies = [];
    forEachDot(track, (tx, ty, tw, th, owner) => {
      if (owner < 8) enemies.push({ owner, x: (tx + tw / 2) * 32, y: (ty + th / 2) * 32 });
    });
    let best = null;
    for (const s of scouts) {
      const home = Math.min(Infinity, ...halls.filter((h) => h.owner === s.owner).map((h) => Math.hypot(h.x - s.x, h.y - s.y)));
      if (home < SCOUT_HOME || (allowed && !allowed(s, frame))) continue;
      let near = null;
      for (const e of enemies) {
        if (e.owner === s.owner) continue;
        const dist = Math.hypot(e.x - s.x, e.y - s.y);
        if (dist < SCOUT_NEAR && (!near || dist < near.dist)) near = { ...e, dist };
      }
      if (near && (!best || near.dist < best.dist)) best = { ...s, dist: near.dist, ex: near.x, ey: near.y };
    }
    if (!best) return null;
    return { id: `scout:${best.unit}`, slot: best.owner, key: `${best.owner}:${WORKERS.has(best.type)}`, scout: true, drop: false, n: 1, pick: best.unit, x: best.x + (best.ex - best.x) * SCOUT_LEAD, y: best.y + (best.ey - best.y) * SCOUT_LEAD, w: OBSERVER_CLOSEST_W };
  };
}

const middleOf = (points) => ({ x: points.reduce((a, p) => a + p.x, 0) / points.length, y: points.reduce((a, p) => a + p.y, 0) / points.length });

// unitsDrawn maps each unit drawn on a clip's frame to its first draw, where it stands.
function unitsDrawn(clip, frame) {
  const at = new Map();
  for (const d of clip.frames.at(frame) || []) if (d.unit && !at.has(d.unit)) at.set(d.unit, d);
  return at;
}

const inShot = (d, shot) => Math.abs(d.x - shot.x) <= shot.w / 2 && Math.abs(d.y - shot.y) <= (shot.w * 0.75) / 2;

// standsIn is whether a unit is alive and in a shot.
function standsIn(clip, frame, shot, unit) {
  if (!unit || !statOf(trackAt(clip.tracks, frame), unit)) return false;
  const d = unitsDrawn(clip, frame).get(unit);
  return Boolean(d) && inShot(d, shot);
}

// eachUnit calls fn(stat, draw) for each unit a clip draws at frame.
function eachUnit(clip, frame, fn) {
  const track = trackAt(clip.tracks, frame);
  const at = unitsDrawn(clip, frame);
  const v = track?.stats;
  for (let o = 0; v && o + STAT_BYTES <= v.byteLength; o += STAT_BYTES) {
    const unit = v.getUint16(o, true);
    const d = at.get(unit);
    if (d) fn({ unit, type: v.getUint16(o + 2, true), owner: v.getUint8(o + 4) }, d);
  }
}

// workOnAt gives what a unit is busy with at frame, with the frames since that sample (age), or undefined.
const workOnAt = (clip, frame) => {
  const track = trackAt(clip.tracks, frame);
  const works = new Map(worksIn(track).map((w) => [w.unit, { ...w, age: frame - track.frame }]));
  return (unit) => works.get(unit);
};

// movingAt is unitsAt with how far each unit gets in a second (dx, dy), measured back from frame, or ahead as a
// clip starts.
const movingAt = (clip, frame, count) => {
  const other = frame >= sec(1) ? frame - sec(1) : Math.min(count - 1, frame + sec(1));
  const was = unitsDrawn(clip, other);
  const way = other < frame ? 1 : -1;
  return unitsAt(clip, frame).map((u) => {
    const d = was.get(u.unit) || u;
    return { ...u, dx: (u.x - d.x) * way, dy: (u.y - d.y) * way };
  });
};

// unitsAt lists the players' units a clip draws at frame.
function unitsAt(clip, frame) {
  const out = [];
  eachUnit(clip, frame, (st, d) => { if (st.owner < 8) out.push({ ...st, x: d.x, y: d.y, seen: d.seen }); });
  return out;
}

// standIn is the unit to click when the shot has none of its own: the one nearest its middle, slot's before
// others', fighting units before the rest, or 0.
function standIn(clip, frame, shot, slot) {
  let best = 0;
  let least = Infinity;
  eachUnit(clip, frame, (st, d) => {
    if (st.owner >= 8 || !inShot(d, shot)) return;
    const rank = (slot != null && st.owner !== slot ? 2 : 0) + (NOT_ARMY.has(st.type) || st.type >= FIRST_BUILDING ? 1 : 0);
    const dist = rank * 1e5 + Math.hypot(d.x - shot.x, d.y - shot.y);
    if (dist >= least) return;
    least = dist;
    best = st.unit;
  });
  return best;
}

// firstSeen is the first unit of types that slot's player sees between two frames, or 0.
function firstSeen(clip, from, to, slot, types) {
  for (let f = from; f < to; f += 4) {
    let found = 0;
    eachUnit(clip, f, (st, d) => {
      if (!found && st.owner !== slot && types.includes(st.type) && d.seen & (1 << slot)) found = st.unit;
    });
    if (found) return found;
  }
  return 0;
}

// nearestOf is where slot's unit nearest to a point stands, or null when none is within SIGHT_REACH.
function nearestOf(clip, frame, p, slot) {
  let best = null;
  let least = SIGHT_REACH;
  eachUnit(clip, frame, (st, d) => {
    const dist = Math.hypot(d.x - p.x, d.y - p.y);
    if (st.owner !== slot || dist >= least) return;
    least = dist;
    best = d;
  });
  return best;
}

// mostHurt is the unit in a shot that loses the most hit points and shields over the next moment, or 0.
function mostHurt(clip, frame, shot, count) {
  const now = trackAt(clip.tracks, frame);
  const later = trackAt(clip.tracks, Math.min(count - 1, frame + sec(1.5)));
  if (!now || !later || now === later) return 0;
  let best = 0;
  let most = 0;
  for (const [unit, d] of unitsDrawn(clip, frame)) {
    if (!inShot(d, shot)) continue;
    const a = statOf(now, unit);
    const b = a && statOf(later, unit);
    if (!b) continue;
    const loss = a.hp + a.shields - b.hp - b.shields;
    if (loss > most) {
      most = loss;
      best = unit;
    }
  }
  return best;
}

// fill gives the frames before the camera knows where to look the first place it looks, or resting if it never does.
function fill(track, count, resting = null) {
  const first = track.find(Boolean) || resting;
  const out = new Array(count);
  let prev = first;
  for (let i = 0; i < count; i += 1) {
    prev = track[i] || prev;
    out[i] = prev;
  }
  return out;
}

// The closest any camera comes, in map pixels wide: twice as close as the viewer's usual 960, as the game's
// HD art turns soft beyond it.
export const CLOSEST_VIEW_W = 480;

// autoViews turns camera centres into views of aspect, zoom times as wide, kept inside the map. A player's own
// screen (screen set) never zooms, as the game cannot: it shows the game's screen whole, whatever the aspect.
export function autoViews(centres, aspect, zoom, mapWidth, mapHeight) {
  return centres.map((c) => {
    if (!c) return null;
    const wanted = c.screen ? Math.max(GAME_SCREEN.w, GAME_SCREEN.h * aspect) : Math.max(c.closest || CLOSEST_VIEW_W, c.w * zoom);
    const w = Math.min(mapWidth, mapHeight * aspect, wanted);
    const h = w / aspect;
    return {
      x: Math.max(0, Math.min(mapWidth - w, c.x - w / 2)),
      y: Math.max(0, Math.min(mapHeight - h, c.y - h / 2)),
      w,
      h,
    };
  });
}
