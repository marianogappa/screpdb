const CELL = 16;

export const pointInPolygon = (poly, x, y) => {
  let inside = false;
  for (let i = 0, j = poly.length - 1; i < poly.length; j = i, i += 1) {
    const [a, b] = [poly[i], poly[j]];
    if ((a.y > y) !== (b.y > y) && x < ((b.x - a.x) * (y - a.y)) / (b.y - a.y) + a.x) inside = !inside;
  }
  return inside;
};

export class Occupancy {
  constructor(width, height) {
    this.cols = Math.ceil(width / CELL);
    this.rows = Math.ceil(height / CELL);
    this.cells = new Float32Array(this.cols * this.rows);
  }

  add(r, weight) {
    const c0 = Math.max(0, Math.floor(r.x / CELL));
    const c1 = Math.min(this.cols - 1, Math.floor((r.x + r.w) / CELL));
    const r0 = Math.max(0, Math.floor(r.y / CELL));
    const r1 = Math.min(this.rows - 1, Math.floor((r.y + r.h) / CELL));
    for (let row = r0; row <= r1; row += 1) {
      const oy = Math.min(r.y + r.h, (row + 1) * CELL) - Math.max(r.y, row * CELL);
      for (let col = c0; col <= c1; col += 1) {
        const ox = Math.min(r.x + r.w, (col + 1) * CELL) - Math.max(r.x, col * CELL);
        if (ox > 0 && oy > 0) this.cells[row * this.cols + col] += (weight * ox * oy) / (CELL * CELL);
      }
    }
  }

  // covered is how much of r is occupied, as a share of its area.
  covered(r) {
    let sum = 0;
    const c0 = Math.max(0, Math.floor(r.x / CELL));
    const c1 = Math.min(this.cols - 1, Math.floor((r.x + r.w - 1) / CELL));
    const r0 = Math.max(0, Math.floor(r.y / CELL));
    const r1 = Math.min(this.rows - 1, Math.floor((r.y + r.h - 1) / CELL));
    for (let row = r0; row <= r1; row += 1) {
      for (let col = c0; col <= c1; col += 1) sum += Math.min(1, this.cells[row * this.cols + col]);
    }
    return sum / Math.max(1, (c1 - c0 + 1) * (r1 - r0 + 1));
  }
}
