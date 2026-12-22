import { FOG_BYTES } from './hdClip.js';

export const FOG_SEEN = 0;
export const FOG_EXPLORED = 128;
export const FOG_HIDDEN = 255;

// createFog follows one player's fog of war through a clip's samples. at(tracks, frame) brings the map up to
// the last sample at or before frame: forwards it applies each sample's changes, backwards it starts over,
// and it says whether anything was applied. shade holds, per tile, how dark
// the player's screen is there (FOG_SEEN, FOG_EXPLORED or FOG_HIDDEN); sees(x, y) says if a map pixel is in
// the player's sight.
export function createFog(tilesW, tilesH, slot) {
  const n = tilesW * tilesH;
  const visible = new Uint8Array(n);
  const explored = new Uint8Array(n);
  const shade = new Uint8Array(n).fill(FOG_HIDDEN);
  const bit = 1 << slot;
  let tracks = null;
  let applied = -1;
  let lastFrame = -1;
  const shadeOf = (i) => ((visible[i] & bit) ? FOG_SEEN : (explored[i] & bit) ? FOG_EXPLORED : FOG_HIDDEN);
  const apply = (fog) => {
    for (let o = 0; o + FOG_BYTES <= (fog?.length || 0); o += FOG_BYTES) {
      const i = fog[o] | (fog[o + 1] << 8);
      if (i >= n) continue;
      visible[i] = fog[o + 2];
      explored[i] = fog[o + 3];
      shade[i] = shadeOf(i);
    }
  };
  return {
    tilesW,
    tilesH,
    shade,
    at(clipTracks, frame) {
      if (clipTracks !== tracks || frame < lastFrame) {
        tracks = clipTracks;
        applied = -1;
        visible.fill(0);
        explored.fill(0);
        shade.fill(FOG_HIDDEN);
      }
      lastFrame = frame;
      const from = applied;
      while (applied + 1 < (tracks?.length || 0) && tracks[applied + 1].frame <= frame) {
        applied += 1;
        apply(tracks[applied].fog);
      }
      return applied > from || from < 0;
    },
    sees(x, y) {
      const tx = Math.floor(x / 32);
      const ty = Math.floor(y / 32);
      if (tx < 0 || ty < 0 || tx >= tilesW || ty >= tilesH) return false;
      return (visible[ty * tilesW + tx] & bit) !== 0;
    },
  };
}
