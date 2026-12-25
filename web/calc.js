// Location, sun and band arithmetic. Everything here works with no internet.
const rad = Math.PI / 180;

export function gridToLatLon(grid) {
  const g = (grid || "").trim().toUpperCase();
  if (!/^[A-R]{2}\d{2}([A-X]{2}(\d{2})?)?$/.test(g)) return null;
  const c = i => g.charCodeAt(i);
  let lon = (c(0) - 65) * 20 - 180 + (c(2) - 48) * 2;
  let lat = (c(1) - 65) * 10 - 90 + (c(3) - 48);
  let w = 2, h = 1;
  if (g.length >= 6) { w /= 24; h /= 24; lon += (c(4) - 65) * w; lat += (c(5) - 65) * h; }
  if (g.length === 8) { w /= 10; h /= 10; lon += (c(6) - 48) * w; lat += (c(7) - 48) * h; }
  return { lat: lat + h / 2, lon: lon + w / 2 };
}

export function latLonToGrid(lat, lon, chars = 6) {
  let x = Math.min(Math.max(lon + 180, 0), 359.999999), y = Math.min(Math.max(lat + 90, 0), 179.999999);
  let s = String.fromCharCode(65 + Math.floor(x / 20), 65 + Math.floor(y / 10));
  x %= 20; y %= 10;
  s += Math.floor(x / 2) + "" + Math.floor(y);
  if (chars < 6) return s;
  x = (x % 2) * 12; y = (y % 1) * 24;
  s += String.fromCharCode(97 + Math.floor(x), 97 + Math.floor(y));
  if (chars < 8) return s;
  return s + Math.floor((x % 1) * 10) + Math.floor((y % 1) * 10);
}

export function path(a, b) {
  const p1 = a.lat * rad, p2 = b.lat * rad, dl = (b.lon - a.lon) * rad, dp = p2 - p1;
  const h = Math.sin(dp / 2) ** 2 + Math.cos(p1) * Math.cos(p2) * Math.sin(dl / 2) ** 2;
  const deg = Math.atan2(Math.sin(dl) * Math.cos(p2), Math.cos(p1) * Math.sin(p2) - Math.sin(p1) * Math.cos(p2) * Math.cos(dl)) / rad;
  return { km: 2 * 6371 * Math.asin(Math.min(1, Math.sqrt(h))), deg: (deg + 360) % 360 };
}

// Sunrise and sunset nearest to local noon of the given moment.
// Returns {up, down} as Dates, or {always: "day" | "night"} near the poles.
export function sun(date, lat, lon) {
  const J = 2440587.5 + date / 864e5;
  const n = Math.round(J - 2451545.0009 + lon / 360);
  const noon = 2451545.0009 - lon / 360 + n;
  const M = (357.5291 + 0.98560028 * (noon - 2451545)) % 360;
  const C = 1.9148 * Math.sin(M * rad) + 0.02 * Math.sin(2 * M * rad) + 0.0003 * Math.sin(3 * M * rad);
  const L = (M + C + 282.9372) % 360;
  const transit = noon + 0.0053 * Math.sin(M * rad) - 0.0069 * Math.sin(2 * L * rad);
  const dec = Math.asin(Math.sin(L * rad) * Math.sin(23.44 * rad));
  const x = (Math.sin(-0.833 * rad) - Math.sin(lat * rad) * Math.sin(dec)) / (Math.cos(lat * rad) * Math.cos(dec));
  if (x < -1) return { always: "day" };
  if (x > 1) return { always: "night" };
  const w = Math.acos(x) / rad / 360;
  const at = j => new Date((j - 2440587.5) * 864e5);
  return { up: at(transit - w), down: at(transit + w) };
}

export function isDay(date, lat, lon) {
  const s = sun(date, lat, lon);
  return s.always ? s.always === "day" : date >= s.up && date < s.down;
}

const bands = [["160m", 1.8, 2], ["80m", 3.5, 4], ["60m", 5.06, 5.45], ["40m", 7, 7.3], ["30m", 10.1, 10.15], ["20m", 14, 14.35], ["17m", 18.068, 18.168],
  ["15m", 21, 21.45], ["12m", 24.89, 24.99], ["10m", 28, 29.7], ["6m", 50, 54], ["2m", 144, 148], ["1.25m", 222, 225], ["70cm", 420, 450], ["33cm", 902, 928], ["23cm", 1240, 1300]];
export const bandNames = bands.map(b => b[0]);
export const bandOf = mhz => (bands.find(b => mhz >= b[1] && mhz <= b[2]) || [""])[0];
// The row of the band-condition report that covers a band.
export const reportRow = band => ({ "80m": "80m-40m", "60m": "80m-40m", "40m": "80m-40m", "30m": "30m-20m", "20m": "30m-20m", "17m": "17m-15m", "15m": "17m-15m", "12m": "12m-10m", "10m": "12m-10m" })[band];

// Where on Earth the sun is overhead.
export function sunPoint(date) {
  const n = date / 864e5 - 10957.5, L = (280.46 + .9856474 * n) % 360, M = (357.528 + .9856003 * n) * rad;
  const l = (L + 1.915 * Math.sin(M) + .02 * Math.sin(2 * M)) * rad, e = 23.439 * rad;
  const ra = Math.atan2(Math.cos(e) * Math.sin(l), Math.cos(l)) / rad, sidereal = (280.46061837 + 360.98564736629 * n) % 360;
  return { lat: Math.asin(Math.sin(e) * Math.sin(l)) / rad, lon: ((ra - sidereal) % 360 + 540) % 360 - 180 };
}

// Wire lengths in feet, from the usual 468 divided by MHz for a half wave.
export function wire(mhz) {
  if (!(mhz >= 0.1 && mhz <= 3000)) return null;
  const half = 468 / mhz;
  return { half, leg: half / 2, quarter: half / 2 };
}
export function feetInches(ft) {
  let i = Math.round(ft * 24) / 2; // to the half inch
  const f = Math.floor(i / 12); i -= f * 12;
  const n = `${Math.floor(i)}${i % 1 ? "½" : ""}`.replace("0½", "½");
  return [f ? `${f} ft` : "", i || !f ? `${n} in` : ""].filter(Boolean).join(" ");
}
// How much of a battery's rated capacity can be used.
export const batteries = [["lfp", "LiFePO4 (lithium iron)", .9], ["ion", "Lithium-ion", .9], ["agm", "Sealed lead-acid, AGM or gel", .5]];
// Hours from amp-hours, the usable part, amps on receive and transmit, and the
// part of the time (0 to 1) spent transmitting.
export function batteryHours(ah, usable, rx, tx, duty) {
  const amps = rx * (1 - duty) + tx * duty;
  return ah > 0 && rx > 0 && tx > 0 && duty >= 0 && duty <= 1 ? { amps, hours: ah * usable / amps } : null;
}

// Ohm's law: any two of volts, amps, ohms and watts give the other two.
export function ohmsLaw({ v, a, r, w }) {
  const has = x => x > 0 && isFinite(x);
  if ([v, a, r, w].filter(has).length !== 2) return null;
  if (!has(v)) v = has(a) ? (has(r) ? a * r : w / a) : Math.sqrt(w * r);
  if (!has(a)) a = has(r) ? v / r : w / v;
  return { v, a, r: v / a, w: v * a };
}
export const wavelength = mhz => mhz > 0 && isFinite(mhz) ? 299.792458 / mhz : null; // meters, in free space
// Ohms of a coil or capacitor, and where the two resonate.
export const coilOhms = (mhz, uh) => 2 * Math.PI * mhz * uh;
export const capOhms = (mhz, pf) => 1e6 / (2 * Math.PI * mhz * pf);
export const resonance = (uh, pf) => 1000 / (2 * Math.PI * Math.sqrt(uh * pf)); // MHz
export function resistors(text) {
  const all = text.trim().split(/[\s,;]+/).map(Number);
  if (all.length < 2 || !all.every(x => x > 0 && isFinite(x))) return null;
  return { series: all.reduce((t, x) => t + x, 0), parallel: 1 / all.reduce((t, x) => t + 1 / x, 0) };
}
// A number with its unit, such as 4.7 kΩ or 25 mA, to three figures.
export function withUnit(x, unit) {
  const [k, m] = [[1e6, "M"], [1e3, "k"], [1, ""], [1e-3, "m"], [1e-6, "µ"]].find(([k]) => x >= k * .9995) || [1e-6, "µ"];
  return `${Number((x / k).toPrecision(3))} ${m}${unit}`;
}
