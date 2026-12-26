// A small PDF writer: text, lines and boxes on letter pages, in the Helvetica
// that every PDF reader has. No page or internet needed, so the PC and a phone
// can share it. Units are points, measured from the top left corner.

// Widths of characters 32 to 255 in thousandths of the text size.
const widths = {
  plain: "278 278 355 556 556 889 667 191 333 333 389 584 278 333 278 278 556 556 556 556 556 556 556 556 556 556 278 278 584 584 584 556 1015 667 667 722 722 667 611 778 722 278 500 667 556 833 722 778 667 778 722 667 611 722 667 944 667 667 611 278 278 278 469 556 333 556 556 500 556 556 278 556 556 222 222 500 222 833 556 556 556 556 333 500 278 556 500 722 500 500 500 334 260 334 584 350 556 350 222 556 333 1000 556 556 333 1000 667 333 1000 350 611 350 350 222 222 333 333 350 556 1000 333 1000 500 333 944 350 500 667 278 333 556 556 556 556 260 556 333 737 370 556 584 333 737 552 400 549 333 333 333 576 537 333 333 333 365 556 834 834 834 611 667 667 667 667 667 667 1000 722 667 667 667 667 278 278 278 278 722 722 778 778 778 778 778 584 778 722 722 722 722 667 667 611 556 556 556 556 556 556 889 500 556 556 556 556 278 278 278 278 556 556 556 556 556 556 556 549 611 556 556 556 556 500 556 500".split(" ").map(Number),
  bold: "278 333 474 556 556 889 722 238 333 333 389 584 278 333 278 278 556 556 556 556 556 556 556 556 556 556 333 333 584 584 584 611 975 722 722 722 722 667 611 778 722 278 556 722 611 833 722 778 667 778 722 667 611 722 667 944 667 667 611 333 278 333 584 556 333 556 611 556 611 556 333 611 611 278 278 556 278 889 611 611 611 611 389 556 333 611 556 778 556 556 500 389 280 389 584 350 556 350 278 556 500 1000 556 556 333 1000 667 333 1000 350 611 350 350 278 278 500 500 350 556 1000 333 1000 556 333 944 350 500 667 278 333 556 556 556 556 280 556 333 737 370 556 584 333 737 552 400 549 333 333 333 576 556 333 333 333 365 556 834 834 834 611 722 722 722 722 722 722 1000 722 667 667 667 667 278 278 278 278 722 722 778 778 778 778 778 584 778 722 722 722 722 667 667 611 556 556 556 556 556 556 889 556 556 556 556 556 278 278 278 278 611 611 611 611 611 611 611 549 611 611 611 611 611 556 611 556".split(" ").map(Number),
};
const high = "€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ"; // characters 128 to 159

// bytesOf turns text into the character set of the built-in fonts.
export function bytesOf(s) {
  const out = [];
  for (const c of String(s ?? "").replace(/\t/g, " ").normalize("NFC")) {
    let n = c.codePointAt(0);
    if (n > 126 && n < 160) n = 63; else if (n > 255) { const i = high.indexOf(c); n = i >= 0 ? 128 + i : 0; }
    if (n >= 32) { out.push(n); continue; }
    const plain = c.normalize("NFD").codePointAt(0); // such as ő without its marks
    out.push(plain >= 32 && plain < 127 ? plain : 63);
  }
  return out;
}
export const widthOf = (s, size, bold) => bytesOf(s).reduce((t, n) => t + widths[bold ? "bold" : "plain"][n - 32], 0) * size / 1000;

// wrap breaks text into lines that fit, and cuts words that are too long.
export function wrap(s, width, size, bold) {
  const out = [];
  for (const para of String(s ?? "").replace(/\r\n?/g, "\n").replace(/\s+$/, "").split("\n")) {
    let line = "";
    for (let word of para.split(" ")) {
      const next = line ? line + " " + word : word;
      if (widthOf(next, size, bold) <= width) { line = next; continue; }
      if (line) out.push(line);
      while (widthOf(word, size, bold) > width && word.length > 1) {
        let n = word.length - 1; while (n > 1 && widthOf(word.slice(0, n), size, bold) > width) n--;
        out.push(word.slice(0, n)); word = word.slice(n);
      }
      line = word;
    }
    out.push(line);
  }
  return out;
}

export class PDF {
  constructor(title, wide) { this.title = title; this.w = wide ? 792 : 612; this.h = wide ? 612 : 792; this.pages = []; }
  page() { this.pages.push([]); }
  add(s, page = this.pages.length - 1) { this.pages[page].push(s); }
  text(s, x, y, size, bold, page) {
    const b = bytesOf(s); if (!b.length) return;
    this.add(`BT /${bold ? "B" : "R"} ${size} Tf ${n2(x)} ${n2(this.h - y)} Td <${b.map(n => n.toString(16).padStart(2, "0")).join("")}> Tj ET`, page);
  }
  box(x, y, w, h, fill) { this.add(fill ? `${fill} g ${n2(x)} ${n2(this.h - y - h)} ${n2(w)} ${n2(h)} re f 0 g` : `0.7 w ${n2(x)} ${n2(this.h - y - h)} ${n2(w)} ${n2(h)} re S`); }
  // bytes makes the finished file.
  bytes() {
    const obj = [], n = this.pages.length, utf16 = s => "FEFF" + [...Array(s.length)].map((_, i) => s.charCodeAt(i).toString(16).padStart(4, "0")).join("");
    obj.push(`<</Type/Catalog/Pages 2 0 R/Lang(en-US)/ViewerPreferences<</DisplayDocTitle true>>>>`);
    obj.push(`<</Type/Pages/Count ${n}/Kids[${this.pages.map((_, i) => `${6 + i * 2} 0 R`).join(" ")}]>>`);
    for (const f of ["Helvetica", "Helvetica-Bold"]) obj.push(`<</Type/Font/Subtype/Type1/BaseFont/${f}/Encoding/WinAnsiEncoding>>`);
    obj.push(`<</Title<${utf16(this.title)}>/Producer(Let's Play Radio)>>`);
    this.pages.forEach((p, i) => {
      const s = p.join("\n");
      obj.push(`<</Type/Page/Parent 2 0 R/MediaBox[0 0 ${this.w} ${this.h}]/Resources<</Font<</R 3 0 R/B 4 0 R>>>>/Contents ${7 + i * 2} 0 R>>`);
      obj.push(`<</Length ${s.length}>>stream\n${s}\nendstream`);
    });
    let out = "%PDF-1.4\n"; const at = [];
    obj.forEach((o, i) => { at.push(out.length); out += `${i + 1} 0 obj\n${o}\nendobj\n`; });
    const x = out.length;
    out += `xref\n0 ${obj.length + 1}\n0000000000 65535 f \n${at.map(a => String(a).padStart(10, "0") + " 00000 n \n").join("")}trailer<</Size ${obj.length + 1}/Root 1 0 R/Info 5 0 R>>\nstartxref\n${x}\n%%EOF\n`;
    return Uint8Array.from(out, c => c.charCodeAt(0)); // everything above is plain ASCII
  }
}
const n2 = n => Math.round(n * 100) / 100;

// Sheet lays a form out on pages: boxes with a small label above the value, and
// tables that go on to the next page with their heading repeated.
const pad = 3, small = 7, lead = 1.2;
export class Sheet {
  // head draws the top of every page. tail is the row at the foot of every page.
  constructor(title, { wide, footer, head, tail }) {
    this.pdf = new PDF(title, wide); this.footer = footer; this.head = head; this.tail = tail;
    this.x = 36; this.w = this.pdf.w - 72;
    this.start();
  }
  get bottom() { return this.pdf.h - 48 - (this.tail ? this.height(this.tail) : 0); }
  get room() { return this.bottom - this.y; }
  start() { this.pdf.page(); this.y = 34; this.head(this); this.top = this.y; }
  next() { if (this.tail) this.row(this.tail); this.start(); }
  // A cell is { w: share of the width, label, value, size, bold, min }.
  lines(c, total) { return wrap(c.value, this.w * c.w / total - pad * 2, c.size || 10, c.bold); }
  height(cells) {
    const total = cells.reduce((t, c) => t + c.w, 0);
    return Math.max(...cells.map(c => Math.max(c.min || 0, (c.label ? this.labels(c, total).length * small * lead : 0) + this.lines(c, total).length * (c.size || 10) * lead + pad * 2)));
  }
  labels(c, total) { return wrap(c.label, this.w * c.w / total - pad * 2, small, true); }
  row(cells) {
    const h = this.height(cells), total = cells.reduce((t, c) => t + c.w, 0); let x = this.x;
    for (const c of cells) {
      const w = this.w * c.w / total, size = c.size || 10; let y = this.y + pad;
      this.pdf.box(x, this.y, w, h);
      if (c.label) for (const l of this.labels(c, total)) { this.pdf.text(l, x + pad, y + small * .85, small, true); y += small * lead; }
      for (const l of this.lines(c, total)) { this.pdf.text(l, x + pad, y + size * .88, size, c.bold); y += size * lead; }
      x += w;
    }
    this.y += h;
  }
  // block is one wide box of running text, at least min high.
  block(label, value, min) {
    const size = 10; let lines = wrap(value, this.w - pad * 2, size), more = "";
    const extra = small * lead + pad * 2;
    for (;;) {
      if (this.room < Math.min(min, 60) || this.room < extra + size * lead) this.next();
      const fit = Math.max(1, Math.floor((this.room - extra) / (size * lead))), now = lines.slice(0, fit); lines = lines.slice(fit);
      const h = Math.min(this.room, Math.max(more ? 0 : min, extra + now.length * size * lead));
      this.pdf.box(this.x, this.y, this.w, h); this.pdf.text(label + more, this.x + pad, this.y + pad + small * .85, small, true);
      now.forEach((l, i) => this.pdf.text(l, this.x + pad, this.y + pad + small * lead + size * .88 + i * size * lead, size));
      this.y += h; if (!lines.length) return; more = " (continued)"; this.next();
    }
  }
  // table takes columns { name, w } and rows of text. fill adds empty lines to
  // write on: a number of lines in all, or "page" for the rest of the page.
  table(title, cols, rows, { size = 9, fill = "page", keep = 0 } = {}) {
    const total = cols.reduce((t, c) => t + c.w, 0), wide = cols.map(c => this.w * c.w / total);
    const names = cols.map((c, i) => wrap(c.name, wide[i] - pad * 2, small, true)), headH = Math.max(...names.map(n => n.length)) * small * lead + pad * 2;
    const line = size * lead, one = line + pad * 2;
    const heading = more => {
      if (title) { this.pdf.box(this.x, this.y, this.w, 13, .9); this.pdf.box(this.x, this.y, this.w, 13); this.pdf.text(title + (more ? " (continued)" : ""), this.x + pad, this.y + 9.3, 8, true); this.y += 13; }
      let x = this.x; names.forEach((n, i) => { this.pdf.box(x, this.y, wide[i], headH); n.forEach((l, j) => this.pdf.text(l, x + pad, this.y + pad + small * .85 + j * small * lead, small, true)); x += wide[i]; });
      this.y += headH;
    };
    const draw = cells => { const h = Math.max(...cells.map(c => c.length), 1) * line + pad * 2; let x = this.x; cells.forEach((c, i) => { this.pdf.box(x, this.y, wide[i], h); c.forEach((l, j) => this.pdf.text(l, x + pad, this.y + pad + size * .88 + j * line, size)); x += wide[i]; }); this.y += h; };
    if (this.room < 13 + headH + one * 2) this.next();
    heading(false);
    for (const r of rows) {
      let cells = r.map((v, i) => wrap(v, wide[i] - pad * 2, size)), n = Math.max(...cells.map(c => c.length));
      if (n * line + pad * 2 > this.room && this.y > this.top + 13 + headH + 1) { this.next(); heading(true); }
      for (;;) { // a row longer than a page is cut into pieces
        const fit = Math.max(1, Math.floor((this.room - pad * 2) / line));
        draw(cells.map(c => c.slice(0, fit))); if (n <= fit) break;
        cells = cells.map(c => c.slice(fit)); n -= fit; this.next(); heading(true);
      }
    }
    const blank = cols.map(() => []);
    if (fill === "page") while (this.room - keep >= one) draw(blank);
    else for (let i = rows.length; i < fill && this.room - keep >= one; i++) draw(blank);
  }
  done() {
    if (this.tail) this.row(this.tail);
    const n = this.pdf.pages.length;
    for (let i = 0; i < n; i++) this.pdf.text(this.footer(i + 1, n), this.x, this.pdf.h - 30, 8, true, i);
    return this.pdf.bytes();
  }
}
