// Reads the HD2 anims the dashboard serves (internal/hdart Encode) and turns them into WebGL textures.
// The DXT blocks go to the GPU as they are where the browser supports S3TC, and are decoded here otherwise.

import { createByteCache } from './byteCache.js';

const DXT1 = 1;

// ART_VERSION tells the browser's cache an image's art is now picked differently.
const ART_VERSION = '2';

// Enough for what one clip after another shares; a long game's art is about 70 MB, and the browser's cache has it all.
const ART_KEPT_BYTES = 48e6;
const anims = createByteCache(ART_KEPT_BYTES, (anim) => anim?.bytes || 0);

export function fetchAnim(imageId) {
  return anims.load(imageId, () => fetch(`/api/custom/hd/anim/${imageId}?v=${ART_VERSION}`)
    .then((r) => (r.ok ? r.arrayBuffer() : null))
    .then((buf) => (buf ? parseAnim(buf) : null))
    .catch(() => null));
}

export function parseAnim(buf) {
  const v = new DataView(buf);
  const magic = String.fromCharCode(v.getUint8(0), v.getUint8(1), v.getUint8(2), v.getUint8(3));
  if (magic !== 'HDA1') return null;
  const grpW = v.getUint16(4, true);
  const grpH = v.getUint16(6, true);
  const texW = v.getUint16(8, true);
  const texH = v.getUint16(10, true);
  const count = v.getUint16(12, true);
  const diffuseFormat = v.getUint8(14);
  const teamFormat = v.getUint8(15);
  let o = 18;
  const frames = new Array(count);
  for (let i = 0; i < count; i += 1, o += 12) {
    frames[i] = {
      x: v.getUint16(o, true), y: v.getUint16(o + 2, true), w: v.getUint16(o + 4, true), h: v.getUint16(o + 6, true),
      xOff: v.getInt16(o + 8, true), yOff: v.getInt16(o + 10, true),
    };
  }
  const diffuseLen = v.getUint32(o, true);
  const diffuse = new Uint8Array(buf, o + 4, diffuseLen);
  o += 4 + diffuseLen;
  const teamLen = v.getUint32(o, true);
  const team = teamLen ? new Uint8Array(buf, o + 4, teamLen) : null;
  return { bytes: buf.byteLength, grpW, grpH, texW, texH, frames, diffuse, diffuseFormat, team, teamFormat };
}

export function uploadAnim(gl, anim) {
  const s3tc = gl.getExtension('WEBGL_compressed_texture_s3tc');
  const make = (blocks, format) => {
    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    if (s3tc) {
      const internal = format === DXT1 ? s3tc.COMPRESSED_RGBA_S3TC_DXT1_EXT : s3tc.COMPRESSED_RGBA_S3TC_DXT5_EXT;
      gl.compressedTexImage2D(gl.TEXTURE_2D, 0, internal, anim.texW, anim.texH, 0, blocks);
    } else {
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, anim.texW, anim.texH, 0, gl.RGBA, gl.UNSIGNED_BYTE, decodeDXT(blocks, anim.texW, anim.texH, format));
    }
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    return tex;
  };
  return {
    diffuse: make(anim.diffuse, anim.diffuseFormat),
    team: anim.team ? make(anim.team, anim.teamFormat) : null,
  };
}

const rgb565 = (c) => [((c >> 11) & 31) * 255 / 31, ((c >> 5) & 63) * 255 / 63, (c & 31) * 255 / 31];

export function decodeDXT(blocks, w, h, format) {
  const out = new Uint8Array(w * h * 4);
  const blockSize = format === DXT1 ? 8 : 16;
  const colorAt = format === DXT1 ? 0 : 8;
  const palette = [[0, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0]];
  const alpha = new Array(8);
  let b = 0;
  for (let by = 0; by < h; by += 4) {
    for (let bx = 0; bx < w; bx += 4, b += blockSize) {
      const c0 = blocks[b + colorAt] | (blocks[b + colorAt + 1] << 8);
      const c1 = blocks[b + colorAt + 2] | (blocks[b + colorAt + 3] << 8);
      const p0 = rgb565(c0);
      const p1 = rgb565(c1);
      const opaque = format !== DXT1 || c0 > c1;
      for (let k = 0; k < 3; k += 1) {
        palette[0][k] = p0[k];
        palette[1][k] = p1[k];
        palette[2][k] = opaque ? (2 * p0[k] + p1[k]) / 3 : (p0[k] + p1[k]) / 2;
        palette[3][k] = opaque ? (p0[k] + 2 * p1[k]) / 3 : 0;
      }
      palette[0][3] = 255; palette[1][3] = 255; palette[2][3] = 255; palette[3][3] = opaque ? 255 : 0;
      if (format !== DXT1) {
        const a0 = blocks[b];
        const a1 = blocks[b + 1];
        alpha[0] = a0; alpha[1] = a1;
        for (let i = 1; i < 7; i += 1) {
          if (a0 > a1) alpha[i + 1] = ((7 - i) * a0 + i * a1) / 7;
          else if (i < 5) alpha[i + 1] = ((5 - i) * a0 + i * a1) / 5;
        }
        if (a0 <= a1) { alpha[6] = 0; alpha[7] = 255; }
      }
      const bits = blocks[b + colorAt + 4] | (blocks[b + colorAt + 5] << 8) | (blocks[b + colorAt + 6] << 16) | (blocks[b + colorAt + 7] << 24);
      for (let py = 0; py < 4; py += 1) {
        for (let px = 0; px < 4; px += 1) {
          const i = py * 4 + px;
          const c = palette[(bits >>> (2 * i)) & 3];
          const d = ((by + py) * w + bx + px) * 4;
          out[d] = c[0]; out[d + 1] = c[1]; out[d + 2] = c[2];
          if (format === DXT1) {
            out[d + 3] = c[3];
          } else {
            const bit = 3 * i;
            const byte = 2 + (bit >> 3);
            const word = blocks[b + byte] | (blocks[b + byte + 1] << 8);
            out[d + 3] = alpha[(word >> (bit & 7)) & 7];
          }
        }
      }
    }
  }
  return out;
}
