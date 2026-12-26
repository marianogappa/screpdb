import { secondAt, statOf, trackAt } from './hdClip.js';

const round = (view) => ({ x: Math.round(view.x), y: Math.round(view.y), w: Math.round(view.w), h: Math.round(view.h) });

// sceneOf is what the viewer shows (stage, as HdClipPlayer tells it) when a note is taken: { second, camera, units },
// the units being those the reader selected or, with none, what the viewer had selected.
export function sceneOf(stage, selected) {
  const { clip, frame, camera, autoPicks } = stage || {};
  if (!clip) return null;
  const track = trackAt(clip.tracks, frame);
  const units = (selected?.length ? selected : autoPicks || []).map((unit) => {
    const stat = statOf(track, unit);
    return stat ? { unit, type: clip.unitTypes?.get(stat.type)?.name || '', slot: stat.owner } : null;
  }).filter(Boolean);
  return { second: Math.round(secondAt(clip.from + frame) * 100) / 100, camera: camera ? round(camera) : null, units };
}

export const newNoteId = () => `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;

export const bySecond = (notes) => [...notes].sort((a, b) => (a.second || 0) - (b.second || 0));
