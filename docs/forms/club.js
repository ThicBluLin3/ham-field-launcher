// Club files on the phone: reading one safely, and adding or removing what is
// in it. The rules are those of club.go in the PC program. Nothing here touches
// the page.
const format = "lets-play-radio-club", version = 1;
export const clubSize = 256 * 1024;
const shape = {
  file: ["format", "version", "id", "name", "by", "about", "link", "made", "channels", "checklists", "setups"],
  channel: ["name", "freq", "tone", "note", "club"], list: ["name", "items"], setup: ["radio", "box", "set", "note"],
};
// plain drops line breaks, and the invisible characters that can make text look
// like something else.
const plain = s => s.replace(/\s/gu, " ").replace(/[\p{Cc}\p{Cf}\ufffd]/gu, "").replace(/ +/g, " ").trim();

// readClub trusts nothing in the file, and refuses one with anything unknown.
export function readClub(source) {
  const no = why => { throw new Error(why); }, odd = () => no("That club file holds something it should not, so it was not opened.");
  if (new Blob([source]).size > clubSize) no("That file is too large to be a club file.");
  let c; try { c = JSON.parse(source.replace(/^\ufeff/, "")); } catch { }
  if (!c || c.format !== format) no("That is not a club file.");
  if (c.version > version) no("That club file was made with a newer version. Open this page again while you are online, then try once more.");
  const known = (o, keys) => { if (!o || typeof o !== "object" || Array.isArray(o) || Object.keys(o).some(k => !keys.includes(k))) odd(); return o; };
  const text = (what, v, most) => { if (typeof (v ??= "") !== "string") odd(); v = plain(v); if ([...v].length > most) no(`The club file was not opened, because ${what} is too long.`); return v; };
  const many = (what, v, most) => { if (!Array.isArray(v ??= [])) odd(); if (v.length > most) no(`The club file was not opened, because it has too many ${what}.`); return v; };
  known(c, shape.file);
  if (!/^[a-z0-9]{8,40}$/.test(c.id)) no("The club file has no proper id.");
  const out = { id: c.id, name: text("the club's name", c.name, 80), by: text("the maker's name", c.by, 80), about: text("the description", c.about, 600), link: text("the link", c.link, 300), made: /^\d{4}-\d\d-\d\d$/.test(c.made) ? c.made : "" };
  if (!out.name) no("The club's name is missing.");
  if (out.link) { let u; try { u = new URL(out.link); } catch { } if (u?.protocol !== "https:" || u.username || u.password) no("The club's link must start with https://."); }
  out.channels = many("channels", c.channels, 500).map(x => { known(x, shape.channel); return { name: text("a channel's name", x.name, 80), freq: text("a channel's frequency", x.freq, 40), tone: text("a channel's tone", x.tone, 40), note: text("a channel's note", x.note, 200) }; });
  if (out.channels.some(x => !x.name || !x.freq)) no("A channel in the club file has no name or frequency.");
  out.checklists = many("checklists", c.checklists, 20).map(x => { known(x, shape.list); return { name: text("a checklist's name", x.name, 80), items: many("lines in a checklist", x.items, 100).map(t => text("a line in a checklist", t, 200)).filter(Boolean) }; });
  if (out.checklists.some(x => !x.name || !x.items.length)) no("A checklist in the club file has no name or is empty.");
  out.setups = many("radio setups", c.setups, 40).map(x => known(x, shape.setup)).length; // for the PC program only
  if (!out.channels.length && !out.checklists.length) no(out.setups ? "This club file only has radio setups, which are for the PC program." : "The club file is empty.");
  return out;
}

// all is { clubs, channels, lists }. What a club added carries the club's id.
const own = (all, c) => all.channels.some(x => !x.club && x.name.toLowerCase() === c.name.toLowerCase() && x.freq === c.freq && x.tone === c.tone);
export const already = (all, f) => f.channels.filter(c => own(all, c)).length;
export function withoutClub(all, id) {
  return { clubs: all.clubs.filter(c => c.id !== id), channels: all.channels.filter(c => c.club !== id), lists: all.lists.filter(l => l.club !== id) };
}
// withClub puts a file in, in place of the same club's older one. The user's
// own entries stay, and so do the checks on lines that did not change.
export function withClub(all, f, newId) {
  const old = all.lists.filter(l => l.club === f.id), next = withoutClub(all, f.id);
  if (next.clubs.length >= 20) throw new Error("There are already 20 club files. Remove one first.");
  const { id, name, by, about, link, made } = f;
  next.clubs.push({ id, name, by, about, link, made });
  next.channels.push(...f.channels.filter(c => !own(next, c)).map(c => ({ ...c, club: id })));
  next.lists.push(...f.checklists.map(l => {
    const was = old.find(o => o.name === l.name), done = new Set(was?.items.filter((_, i) => was.done[i]));
    return { id: was?.id || newId(), name: l.name, items: l.items, done: l.items.map(t => done.has(t)), club: id };
  }));
  return next;
}

// The lists everyone starts with, as in the PC program.
export const starters = [
  ["RACES", "Activation confirmed by the served agency or EC", "ID badge and vest", "Radio, mic, spare handheld", "Antennas, coax, adapters", "Batteries charged, power supply, fuses", "Laptop charged, USB cables, sound interface", "PC clock checked", "ICS-213, ICS-214 and ICS-309 forms, pens", "Local frequency list loaded", "Winlink and flmsg message tested before leaving", "Water, food, medication, weather gear", "Check in with net control"],
  ["POTA", "Park reference checked on pota.app", "Park open, permit and hours checked", "Radio, mic or key", "Antenna, mast, coax, ground stakes", "Battery charged", "Laptop charged, clock checked", "Activation scheduled or spotted", "Paper log as backup", "Water, sun and bug protection", "Site left clean"],
];
