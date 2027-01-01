// Keeps a copy of the pages on the phone, so they open with no signal.
// version is made from the files below. "go test ." says what it should be
// after a change, because phones fetch the files again only when it changes.
const version = "0dfe64c4a8";
const files = ["index.html", "app.css", "app.js", "forms.js", "pdf.js", "radio.js", "field.js", "tools.js", "calls.js", "calc.js", "manifest.webmanifest", "icon-180.png", "icon-192.png", "icon-512.png", "../icon.svg", "../fonts/barlow-latin-400-normal.woff2", "../fonts/barlow-latin-600-normal.woff2", "../fonts/barlow-semi-condensed-latin-600-normal.woff2"];
const mine = "ics-forms-", name = mine + version;

// Everything is fetched, or nothing is kept, so old and new files never mix.
self.addEventListener("install", e => e.waitUntil((async () => {
  const c = await caches.open(name);
  await c.addAll(files.map(f => new Request(f, { cache: "reload" })));
  await self.skipWaiting();
})()));
self.addEventListener("activate", e => e.waitUntil((async () => {
  for (const k of await caches.keys()) if (k.startsWith(mine) && k !== name) await caches.delete(k);
  await self.clients.claim();
})()));
self.addEventListener("fetch", e => {
  if (e.request.method !== "GET" || new URL(e.request.url).origin !== location.origin) return;
  e.respondWith((async () => {
    const c = await caches.open(name);
    return await c.match(e.request.mode === "navigate" ? "index.html" : e.request, { ignoreSearch: true }) || fetch(e.request);
  })());
});
