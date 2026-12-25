// Radar pictures drawn over the map. Each picture is cut into squares, and
// only the squares in view are loaded.
import { SpotMap } from "./map.js";
const TILE = 256;
export const stamp = d => d.toISOString().replace(/\D/g, "").slice(0, 12);

export class RadarMap extends SpotMap {
  constructor(canvas, view, opts) { super(canvas, view, opts); this.at = null; this.tiles = new Map(); }
  // Which time to show. The squares for it load when it is drawn.
  show(at) { if (at !== this.at) { this.at = at; this.draw(); } }
  squares() {
    const z = Math.max(3, Math.min(8, Math.round(Math.log2(this.v.k / TILE)))), n = 2 ** z, { v, w, h } = this, out = [];
    const x0 = Math.floor((v.x - w / 2 / v.k) * n), x1 = Math.floor((v.x + w / 2 / v.k) * n), y0 = Math.max(0, Math.floor((v.y - h / 2 / v.k) * n)), y1 = Math.min(n - 1, Math.floor((v.y + h / 2 / v.k) * n));
    for (let y = y0; y <= y1; y++) for (let x = x0; x <= x1; x++) out.push({ z, n, x, y, wx: (x % n + n) % n });
    // Radar covers the contiguous US, so squares wholly elsewhere are skipped.
    return out.filter(t => { const a = t.wx / n, b = (t.wx + 1) / n; return b > .145 && a < .325 && (t.y + 1) / n > .33 && t.y / n < .445; });
  }
  tile(at, t) {
    const id = `${at}/${t.z}/${t.wx}/${t.y}`; let o = this.tiles.get(id);
    if (!o) {
      o = { img: new Image(), ok: false, bad: false }; this.tiles.set(id, o);
      if (this.tiles.size > 900) this.tiles.delete(this.tiles.keys().next().value);
      o.img.onload = () => { o.ok = true; this.draw(); this.o.loaded?.(); }; o.img.onerror = () => { o.bad = true; this.o.loaded?.(); }; o.img.src = "/api/radar/tile/" + id;
    }
    return o;
  }
  retry() { for (const [k, o] of this.tiles) if (o.bad) this.tiles.delete(k); this.draw(); }
  // How a picture is getting on, for the view as it is now.
  state(at) { const l = this.squares().map(t => this.tile(at, t)); return { done: l.every(o => o.ok || o.bad), any: l.some(o => o.ok), bad: l.filter(o => o.bad).length, all: l.length }; }
  over(g) {
    if (!this.at) return; const { v, w, h } = this;
    const red = document.documentElement.dataset.theme === "red"; g.globalAlpha = red ? .9 : .75; g.imageSmoothingEnabled = v.k / TILE > 2 ** 8;
    for (const t of this.squares()) {
      const o = this.tile(this.at, t); if (!o.ok) continue;
      const s = v.k / t.n, x = w / 2 + (t.x / t.n - v.x) * v.k, y = h / 2 + (t.y / t.n - v.y) * v.k, X = Math.round(x), Y = Math.round(y);
      g.drawImage(red ? o.red ||= inRed(o.img) : o.img, X, Y, Math.round(x + s) - X, Math.round(y + s) - Y);
    }
    g.globalAlpha = 1; g.imageSmoothingEnabled = true;
  }
}

// For the red screen: the same picture in shades of red, where brighter means
// heavier. The usual colors would spoil night vision, and light rain in green
// would vanish behind a red filter.
function inRed(img) {
  const c = document.createElement("canvas"); c.width = img.width; c.height = img.height;
  const g = c.getContext("2d", { willReadFrequently: true }); g.drawImage(img, 0, 0); const d = g.getImageData(0, 0, c.width, c.height), p = d.data;
  for (let i = 0; i < p.length; i += 4) {
    if (!p[i + 3]) continue; const [r, v, b] = [p[i], p[i + 1], p[i + 2]], hi = Math.max(r, v, b);
    const s = hi - Math.min(r, v, b) < 40 ? (hi > 230 ? 1 : .2) : b > r && b >= v ? .32 : v > r * 1.3 ? .48 : v > r * .75 ? .66 : b < r * .5 ? .85 : 1;
    p[i] = 255 * s; p[i + 1] = 80 * s * s; p[i + 2] = 60 * s * s;
  }
  g.putImageData(d, 0, 0); return c;
}
