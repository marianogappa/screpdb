import { CARGO_BYTES, FRAME_MS, STAT_BYTES } from './hdClip.js';
import { playKills } from './clipShorten.js';
import { getUpgradeIcon } from './gameAssets.js';

const WORKERS = new Set([7, 41, 64]);
const MUTALISK = 43;
const TERRAN_MECH = new Set([2, 3, 5, 30]);
const CARGO = 'cargo';

// Each play's one total, in the corner of the screen: the deaths its own units caused around the event.
// killers narrows it to kills by those unit types (CARGO: whatever the play's transports carried), victims to
// deaths of those; after counts only from the event's moment (what dies once the Maelstrom lands).
const TOLLS = {
  drop: { killers: CARGO },
  cliff_drop: { killers: CARGO },
  reaver_drop: { killers: new Set([83, 85]) },
  dt_drop: { killers: new Set([61]) },
  ht_drop: { killers: new Set([67, 68]) },
  lurker_drop: { killers: new Set([103]) },
  undetected_cloak: { killers: new Set([61, 103]) },
  hold_lurkers: { killers: new Set([103]) },
  eraser: { killers: new Set([9]), icon: 'irradiate' },
  irradiates: { killers: new Set([9]), icon: 'irradiate' },
  maelstrom: { victims: new Set([MUTALISK]), after: true },
  mine_blast: { killers: new Set([13]) },
  broodlings: { killers: new Set([45]), victims: TERRAN_MECH, icon: 'broodling' },
  zergling_runby: { victims: WORKERS },
  vulture_runby: { victims: WORKERS },
  worker_kills: { victims: WORKERS },
};

const ICONS = { irradiate: 'Irradiate', broodling: 'Spawn Broodlings' };

// tollIcon is the picture a total is counted with, or null for the default skull.
export const tollIcon = (spec) => (spec?.icon ? getUpgradeIcon(ICONS[spec.icon]) : null);

// overlaySpec is what an event's clip overlays, or null: the play's total.
export function overlaySpec(event) {
  const slot = event?.engine?.subject?.slot;
  const toll = TOLLS[event?.type];
  if (slot == null || !toll) return null;
  return { slot: Number(slot), event, ...toll };
}

const overlayKey = (spec) => `${spec.slot}:${spec.event.type}:${spec.event.second}`;

function cargoTypes(clip, slot) {
  const carriers = new Set();
  const types = new Set();
  for (const track of clip.tracks || []) {
    const v = track.stats;
    for (let o = 0; v && o + STAT_BYTES <= v.byteLength; o += STAT_BYTES) if (v.getUint8(o + 4) === slot) carriers.add(v.getUint16(o, true));
  }
  for (const track of clip.tracks || []) {
    const v = track.cargo;
    for (let o = 0; v && o + CARGO_BYTES <= v.byteLength; o += CARGO_BYTES) if (carriers.has(v.getUint16(o, true))) types.add(v.getUint16(o + 2, true));
  }
  return types;
}

// tollFrames are the frames the play's counted victims die at, worked out once per clip.
export function tollFrames(clip, spec) {
  const key = overlayKey(spec);
  if (clip.overlayToll?.key === key) return clip.overlayToll.frames;
  const killers = spec.killers === CARGO ? cargoTypes(clip, spec.slot) : spec.killers;
  const moment = Math.round(((Number(spec.event.second) || 0) * 1000) / FRAME_MS) - (clip.from || 0);
  const frames = playKills(spec.event, clip, spec.slot)
    .filter((d) => (!killers || killers.has(d.killerType)) && (!spec.victims || spec.victims.has(d.type)) && (!spec.after || d.frame >= moment))
    .map((d) => d.frame);
  clip.overlayToll = { key, frames };
  return frames;
}

// tollAt is how many of the play's victims have died by frame.
export function tollAt(clip, spec, frame) {
  if (!spec) return 0;
  let n = 0;
  for (const f of tollFrames(clip, spec)) if (f <= frame) n += 1;
  return n;
}
