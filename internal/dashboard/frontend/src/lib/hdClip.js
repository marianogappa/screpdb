// Reads a game clip (internal/dashboard encodeClip): per frame, the images the game draws, back to front.

export const FRAME_MS = 42;
const DRAW_BYTES = 12;

export async function fetchClip(replayId, { from, to, view }) {
  const params = new URLSearchParams({
    from: String(from), to: String(to),
    x: String(Math.round(view.x)), y: String(Math.round(view.y)), w: String(Math.round(view.w)), h: String(Math.round(view.h)),
  });
  const r = await fetch(`/api/custom/games/${encodeURIComponent(replayId)}/clip?${params}`);
  if (!r.ok) throw new Error((await r.text()) || 'clip unavailable');
  return parseClip(await r.arrayBuffer());
}

export function parseClip(buf) {
  const v = new DataView(buf);
  const magic = String.fromCharCode(v.getUint8(0), v.getUint8(1), v.getUint8(2), v.getUint8(3));
  if (magic !== 'CLP1') throw new Error('not a clip');
  const from = v.getUint32(4, true);
  const count = v.getUint16(8, true);
  let o = 12 + 16;
  const colors = [];
  for (let i = 0; i < 12; i += 1, o += 4) {
    const c = v.getUint32(o, true);
    colors.push([((c >> 16) & 255) / 255, ((c >> 8) & 255) / 255, (c & 255) / 255]);
  }
  const frames = [];
  const images = new Set();
  for (let f = 0; f < count; f += 1) {
    const n = v.getUint16(o, true);
    o += 2;
    const draws = new Array(n);
    for (let i = 0; i < n; i += 1, o += DRAW_BYTES) {
      const image = v.getUint16(o, true);
      images.add(image);
      draws[i] = {
        image,
        frame: v.getUint16(o + 2, true),
        x: v.getInt16(o + 4, true),
        y: v.getInt16(o + 6, true),
        flipped: (v.getUint8(o + 8) & 1) !== 0,
        modifier: v.getUint8(o + 9),
        modData: v.getUint8(o + 10),
        owner: v.getUint8(o + 11),
      };
    }
    frames.push(draws);
  }
  return { from, frames, colors, images: [...images] };
}

// Modes the clip shader knows; see drawMode.
export const MODE = { NORMAL: 0, SHADOW: 1, CLOAK: 2, HALLUCINATION: 3, GLOW: 4, WARP: 5, SKIP: -1 };

// drawMode maps images.dat's draw functions to the shader's modes. Selection circles and health bars are
// the interface's, not the game's.
export function drawMode(modifier) {
  switch (modifier) {
    case 2: case 3: case 4: case 5: case 6: case 7: return MODE.CLOAK;
    case 9: case 17: return MODE.GLOW;
    case 10: return MODE.SHADOW;
    case 11: case 13: return MODE.SKIP;
    case 12: return MODE.WARP;
    case 16: return MODE.HALLUCINATION;
    default: return MODE.NORMAL;
  }
}
