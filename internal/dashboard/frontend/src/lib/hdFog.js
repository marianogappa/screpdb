import { FOG_BYTES } from './hdClip.js';

export const FOG_SEEN = 0;
export const FOG_EXPLORED = 128;
export const FOG_HIDDEN = 255;

// createFog follows the fog of war of the players in mask (one bit a slot; with several, what any of them sees) through a clip's fog steps (the frames it changed on, as the game
// keeps it). at(steps, frame) brings the map up to the last step at or before frame: forwards it applies each sample's changes, backwards it starts over,
// and it says whether anything was applied. shade holds, per tile, how dark
// the player's screen is there (FOG_SEEN, FOG_EXPLORED or FOG_HIDDEN); sees(x, y) says if a map pixel is in
// the player's sight, and explored(x, y) if the player has ever seen it.
export function createFog(tilesW, tilesH, mask) {
  const n = tilesW * tilesH;
  const visible = new Uint8Array(n);
  const explored = new Uint8Array(n);
  const shade = new Uint8Array(n).fill(FOG_HIDDEN);
  const bit = mask;
  let steps = null;
  let applied = -1;
  let lastFrame = -1;
  const tileAt = (x, y) => {
    const tx = Math.floor(x / 32);
    const ty = Math.floor(y / 32);
    return tx < 0 || ty < 0 || tx >= tilesW || ty >= tilesH ? -1 : ty * tilesW + tx;
  };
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
    at(clipSteps, frame) {
      if (clipSteps !== steps || frame < lastFrame) {
        steps = clipSteps;
        applied = -1;
        visible.fill(0);
        explored.fill(0);
        shade.fill(FOG_HIDDEN);
      }
      lastFrame = frame;
      const from = applied;
      while (applied + 1 < (steps?.length || 0) && steps[applied + 1].frame <= frame) {
        applied += 1;
        apply(steps[applied].fog);
      }
      return applied > from || from < 0;
    },
    sees(x, y) {
      const i = tileAt(x, y);
      return i >= 0 && (visible[i] & bit) !== 0;
    },
    explored(x, y) {
      const i = tileAt(x, y);
      return i >= 0 && (explored[i] & bit) !== 0;
    },
  };
}
