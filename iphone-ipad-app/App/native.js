// What the app adds to the pages. It runs before them. The app puts saved, what
// it kept from last time, and mails, whether Apple's Mail is set up, before it.
(() => {
  const ask = (what, more) => webkit.messageHandlers.lpr.postMessage({ what, ...more });

  // The app's own files hold what is saved. The pages work from localStorage,
  // so that is filled from the files first, and each change is passed on.
  const mine = k => String(k).startsWith("ics.");
  for (const k of Object.keys(localStorage)) if (mine(k) && !(k in saved)) localStorage.removeItem(k);
  for (const k in saved) localStorage.setItem(k, saved[k]);
  const { setItem, removeItem } = Storage.prototype;
  const pass = (key, value) => ask("save", { key, value }).catch(() => native.failed?.());
  Storage.prototype.setItem = function (k, v) { setItem.call(this, k, v); if (this === localStorage && mine(k)) pass(String(k), String(v)); };
  Storage.prototype.removeItem = function (k) { removeItem.call(this, k); if (this === localStorage && mine(k)) pass(String(k), null); };

  // The phone asks once whether the app may know where it is, not twice.
  Object.defineProperty(navigator, "geolocation", { value: {
    getCurrentPosition: (yes, no) => ask("locate").then(p => p.lat == null ? no?.({ code: p.code }) : yes({ coords: { latitude: p.lat, longitude: p.lon } }), () => no?.({ code: 2 })),
  } });

  const pack = async file => ({ name: file.name, type: file.type, data: await new Promise((yes, no) => { const r = new FileReader(); r.onload = () => yes(r.result.slice(r.result.indexOf(",") + 1)); r.onerror = no; r.readAsDataURL(file); }) });

  const native = window.lprNative = {
    mails,
    at: at => { ask("at", { at }); },
    show: async file => { await ask("show", { file: await pack(file) }); },
    save: async file => ask("export", { file: await pack(file) }),
    share: async file => { if (!await ask("share", { file: await pack(file) })) throw new DOMException("Not shared", "AbortError"); },
    mail: async m => ask("mail", { ...m, file: m.file && await pack(m.file) }),
    about: `<p class="small dim">Let's Play Radio is free and open source. <a href="https://github.com/ThicBluLin3/ham-field-launcher" target="_blank" rel="noopener noreferrer">Source code and license</a>. <a href="https://letsplayradio.com/privacy.html" target="_blank" rel="noopener noreferrer">Privacy policy</a>. It is an independent project, which POTA and the FCC don't run or endorse.</p>`,
  };
})();
