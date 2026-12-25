// The Radio setup page: a radio and a sound interface in, the steps to connect
// them out. Menu numbers and names come from the pages in `source`. A setting
// that was not confirmed goes in `look`, described by what it does, never
// guessed. Set `tested` to a short note once a ham has tried it on the air.
//
// Radio: id, brand, name, jack (see jacks), hf, mode, set (menu, value),
// look (to find in the manual), cable, note, source, tested.
const L = (name, url) => ({ name, url });
const src = {
  masters: L("Masters Communications: radios with a data jack", "https://www.masterscommunications.com/products/radio-adapter/faq/radios-with-mini-din6.html"),
  dralevels: L("Masters Communications: sound levels", "https://www.masterscommunications.com/products/radio-adapter/faq/setting-audio-levels.html"),
  draptt: L("Masters Communications: push-to-talk", "https://www.masterscommunications.com/products/radio-adapter/faq/hardware-ptt.html"),
  digirig: L("Digirig: getting started", "https://digirig.net/getting-started-with-digirig-mobile/"),
  lite: L("Digirig Lite manual", "https://digirig.net/digirig-lite-setup-manual/"),
  ht: L("Digirig: low-cost handhelds", "https://digirig.net/vhf-uhf-digital-modes-with-budget-hts/"),
  signalink: L("Tigertronics (SignaLink)", "https://www.tigertronics.com/"),
  scu: L("DXLab: Yaesu SCU-17", "https://dxlabsuite.com/dxlabwiki/YaesuSCU-17"),
  rb: L("RIGblaster Advantage software setup", "https://www.westmountainradio.com/pdf/RB_Advantage_Software_Configuration.pdf"),
  aioc: L("AIOC project page", "https://github.com/skuep/AIOC"),
  kenwood: L("DXLab: Kenwood radios with USB sound", "https://dxlabsuite.com/dxlabwiki/ConnectingKenwoodUSB"),
};
const wiki = (name, page) => L("fldigi wiki: " + name, "https://sourceforge.net/p/fldigi/wiki/" + page);

const icomLook = ["DATA MOD (the sound source in data mode): USB", "USB SEND, if it is listed: Off", "CI-V USB baud rate: note it, because flrig must match", "CI-V USB Echo Back: note On or Off, because flrig's Echo box must match"];
const yaesuLook = ["The sound source in data mode: REAR or USB, not MIC", "CAT RATE: note it, because flrig must match", "CAT RTS: Off", "The low and high cut filters in data mode: Off, or as wide as they go"];
const packetLook = ["Data or packet speed: 1200", "Data band: the side of the radio you will use for data", "The radio's own APRS or packet modem: Off"];
const jackLook = ["Data mode input: the rear data jack, not the microphone", "VOX: Off", "Speech processor or compression: Off"];

export const rigs = [
  { id: "ic7300", brand: "Icom", name: "IC-7300", jack: "usb", hf: true, mode: "USB-D", source: [wiki("IC-7300", "7300_howto/")],
    set: [["SET > Connectors > DATA MOD", "USB"], ["DATA OFF MOD", "MIC, ACC"], ["USB MOD Level", "About 30%"], ["ACC/USB Output Select", "AF"], ["ACC/USB AF Output Level", "About 40%"], ["ACC/USB AF SQL", "OFF"], ["USB SEND", "OFF"], ["USB Serial Function", "CI-V"], ["CI-V Address", "94h"], ["CI-V Transceive", "OFF"], ["CI-V USB Port", "Unlink from [REMOTE]"], ["CI-V USB Baud Rate", "19200"], ["CI-V USB Echo Back", "ON"]], baud: "19200", echo: true },
  { id: "ic705", brand: "Icom", name: "IC-705", jack: "usb", hf: true, mode: "USB-D", source: [wiki("IC-705", "IC-705%20Setup/")], look: icomLook, note: "The IC-705 makes two COM ports, and one of them is for GPS. If flrig cannot connect on the first, try the other." },
  { id: "ic7100", brand: "Icom", name: "IC-7100", jack: "usb", hf: true, mode: "USB-D", source: [wiki("IC-7100", "7100_howto/")],
    set: [["SET > Connectors > DATA MOD", "USB"], ["DATA OFF MOD", "MIC (or ACC)"], ["USB MOD Level", "50%"], ["ACC/USB Output Select", "AF"], ["ACC/USB AF Output Level", "Start at 50%"], ["ACC/USB AF SQL", "OFF"], ["CI-V Baud Rate", "19200"], ["CI-V Address", "88h"], ["CI-V Transceive", "OFF"], ["USB2 Function", "OFF"]], baud: "19200" },
  { id: "ic7610", brand: "Icom", name: "IC-7610", jack: "usb", hf: true, mode: "USB-D", look: icomLook },
  { id: "ic706", brand: "Icom", name: "IC-706MKIIG, IC-703, IC-7000 or IC-746PRO", jack: "din6", hf: true, mode: "USB, or USB-D if it has it", look: jackLook, source: [src.masters], icom: true },
  { id: "id880", brand: "Icom", name: "IC-2820H or ID-880H", jack: "din6", mode: "FM", look: packetLook, source: [src.masters], icom: true },

  { id: "ft991a", brand: "Yaesu", name: "FT-991A", jack: "usb", hf: true, mode: "DATA-U", source: [wiki("FT-991A", "FT991A_howto/")],
    set: [["031 CAT RATE", "38400"], ["032 CAT TOT", "10 msec"], ["033 CAT RTS", "ENABLE"], ["062 DATA MODE", "OTHERS"], ["064 OTHER DISP", "1500 Hz"], ["065 OTHER SHIFT", "1500 Hz"], ["066 DATA LCUT FREQ", "300 Hz"], ["068 DATA HCUT FREQ", "3600 Hz"], ["070 DATA IN SELECT", "REAR"], ["071 DATA PTT SELECT", "DAKY"], ["072 DATA PORT SELECT", "USB"]], baud: "38400" },
  { id: "ftdx10", brand: "Yaesu", name: "FTDX10", jack: "usb", hf: true, mode: "DATA-U", source: [L("FTDX10 settings by VE3SMA", "https://www.qsl.net/ve3sma/FTDX10%20FT8%20Settings%20Jan%202%202022v0.3.pdf")],
    set: [["OPERATION > GENERAL > CAT RATE", "38400 bps"], ["OPERATION > GENERAL > CAT RTS", "OFF"], ["RADIO SETTING > MODE PSK/DATA > DATA MOD SOURCE", "REAR"], ["REAR SELECT", "USB"], ["RPORT GAIN", "Start low, near 30"], ["RPTT SELECT", "RTS"], ["DATA SHIFT (SSB)", "1500 Hz"], ["LCUT FREQ and HCUT FREQ", "OFF"]], baud: "38400", rts: true },
  { id: "ft710", brand: "Yaesu", name: "FT-710", jack: "usb", hf: true, mode: "DATA-U", look: yaesuLook },
  { id: "ftdx101", brand: "Yaesu", name: "FTDX101", jack: "usb", hf: true, mode: "DATA-U", look: yaesuLook },
  { id: "ft991", brand: "Yaesu", name: "FT-991 (without the A)", jack: "usb", hf: true, mode: "DATA-U", look: yaesuLook },
  { id: "ft891", brand: "Yaesu", name: "FT-891", jack: "din6", hf: true, mode: "DATA-U", source: [L("Digirig: FT-891 setup", "https://digirig.net/digirig-dr-891-setup-manual/")], note: "The FT-891's own USB socket carries control only, no sound. That is why it needs a sound interface on the data jack as well.",
    set: [["05-06 CAT RATE", "9600"], ["05-07 CAT TOT", "1000 msec"], ["05-08 CAT RTS", "DISABLE"], ["07-12 PC KEYING", "OFF"], ["08-01 DATA MODE", "OTHERS"], ["08-05 and 08-07 (low and high cut)", "OFF"], ["08-09 DATA IN SELECT", "REAR"], ["08-10 DATA PTT SELECT", "DAKY"], ["08-11 DATA OUT LEVEL", "50"], ["08-12 DATA BFO", "USB"], ["16-03 HF PWR", "40 W or less"]] },
  { id: "ft818", brand: "Yaesu", name: "FT-818", jack: "din6", hf: true, mode: "DIG", source: [L("Winlink portable: FT-818", "https://winlink-portable.readthedocs.io/en/latest/818nd/"), src.masters], set: [["14 CAT RATE", "38400"], ["25 DIG MIC", "Start at 50, adjust later"], ["26 DIG MODE", "USER-U"], ["40 PKT RATE", "1200"]] },
  { id: "ft817", brand: "Yaesu", name: "FT-817", jack: "din6", hf: true, mode: "DIG", source: [src.masters], look: ["DIG MODE: USER-U (upper sideband)", "DIG MIC (how strong the PC's sound goes in): the middle to start", "PKT RATE: 1200"] },
  { id: "ft857", brand: "Yaesu", name: "FT-857", jack: "din6", hf: true, mode: "DIG", source: [L("FT-857 manual, digital modes", "https://www.manualslib.com/manual/266440/Yaesu-Ft-857.html?page=67"), src.masters], set: [["073 PKT RATE", "1200"]], look: ["DIG MODE: USER-U (upper sideband)", "DIG GAIN (how strong the PC's sound goes in): the middle to start"] },
  { id: "ft897", brand: "Yaesu", name: "FT-897", jack: "din6", hf: true, mode: "DIG", source: [src.masters], look: ["DIG MODE: USER-U (upper sideband)", "DIG GAIN (how strong the PC's sound goes in): the middle to start", "PKT RATE: 1200"] },
  { id: "ft450", brand: "Yaesu", name: "FT-450 or FT-950", jack: "din6", hf: true, mode: "The data mode on upper sideband", source: [src.masters], look: jackLook },
  { id: "ftm150", brand: "Yaesu", name: "FTM-150", jack: "din10", mode: "FM", source: [src.masters], set: [["45 DATA BAND", "MAIN, or the side you will use"], ["46 DATA SPEED", "1200 bps"], ["11 TOT (longest transmission)", "3 min is fine for most messages"]] },
  { id: "ftm100", brand: "Yaesu", name: "FTM-100D", jack: "din10", mode: "FM", source: [src.masters], look: [...packetLook, "Squelch: open"] },
  { id: "ftm300", brand: "Yaesu", name: "FTM-200D, 300D, 400D, 500D or 6000", jack: "din10", mode: "FM", source: [src.masters], look: packetLook },
  { id: "ft8900", brand: "Yaesu", name: "FT-7800, 7900, 8800 or 8900", jack: "din6", mode: "FM", source: [src.masters], look: packetLook },

  { id: "ts590sg", brand: "Kenwood", name: "TS-590SG", jack: "usb", hf: true, mode: "USB with DATA on", source: [src.kenwood], set: [["Menu 69", "USB (use the sound from the USB cable)"], ["Menu 71", "USB input level: the middle to start"], ["Menu 72", "USB output level: the middle to start"]], look: ["USB port speed: note it, because flrig must match"] },
  { id: "ts590s", brand: "Kenwood", name: "TS-590S", jack: "usb", hf: true, mode: "USB with DATA on", source: [src.kenwood], set: [["Menu 63", "USB (use the sound from the USB cable)"], ["Menu 64", "USB input level: the middle to start"], ["Menu 65", "USB output level: the middle to start"]], look: ["USB port speed: note it, because flrig must match"] },
  { id: "ts890", brand: "Kenwood", name: "TS-890S", jack: "usb", hf: true, mode: "USB with DATA on", source: [src.kenwood], set: [["Menu 7-07", "USB input level: the middle to start"], ["Menu 7-08", "USB output level: the middle to start"]], look: ["The sound source in data mode: USB", "USB port speed: note it, because flrig must match"] },
  { id: "ts480", brand: "Kenwood", name: "TS-480", jack: "din6", hf: true, mode: "USB", source: [src.masters], look: jackLook },
  { id: "tmv71", brand: "Kenwood", name: "TM-V71A", jack: "din6", mode: "FM", source: [L("TM-V71A manual, data terminal", "https://www.manualsdir.com/manuals/162075/kenwood-tm-v71e-tm-v71a.html?page=91"), src.masters], set: [["517 DAT.BND", "A or B, the side you will use"]], look: ["Data speed: 1200"] },
  { id: "tmd710", brand: "Kenwood", name: "TM-D710, D700, V7 or G707", jack: "din6", mode: "FM", source: [src.masters], look: packetLook },

  { id: "g90", brand: "Xiegu", name: "G90", jack: "own", hf: true, mode: "U-D", source: [L("G90 for digital modes, by H. Samarasekara", "https://hmdsamarasekara.github.io/posts/xiegu-g90-digital-modes/")], set: [["Input source", "LINE"], ["AUX IN volume", "8"], ["AUX OUT volume", "15"], ["Power", "10 to 15 W"], ["Compression and preamp", "OFF"]] },
  { id: "kx3", brand: "Elecraft", name: "KX3 or KX2", jack: "own", hf: true, mode: "DATA A", source: [L("KX3 with fldigi, Digirig forum", "https://forum.digirig.net/t/elecraft-kx3-with-digirig-mobile-using-fldigi-ver-4-1-23/999")], set: [["Data mode", "DATA A"], ["Power", "5 W or less"]] },

  { id: "uv5r", brand: "Handhelds", name: "Baofeng UV-5R, or another with the two-pin Kenwood plug", jack: "k1", mode: "FM", source: [src.ht], look: ["VOX: Off, unless your interface needs it", "Battery saver: Off, so the start of a message is not lost", "Roger beep and other tones: Off"] },
  { id: "ht", brand: "Handhelds", name: "Handheld with another plug", jack: "own", mode: "FM", look: ["VOX: Off, unless your interface needs it", "Battery saver: Off, so the start of a message is not lost", "Roger beep and other tones: Off"] },

  { id: "xusb", brand: "Not listed", name: "HF radio with sound and control on one USB cable", jack: "usb", hf: true, mode: "The data mode on upper sideband (often USB-D or DATA-U)", look: ["The sound source in data mode: USB, not the microphone", "USB, CAT or CI-V baud rate: note it, because flrig must match", "VOX and speech processor: Off"] },
  { id: "xhf", brand: "Not listed", name: "Another HF radio", jack: "ask", hf: true, mode: "The data mode on upper sideband, or USB", look: jackLook },
  { id: "xfm", brand: "Not listed", name: "Another car or desk radio for 2 m and 70 cm", jack: "ask", mode: "FM", look: packetLook },
];

// Interface: id, name, about, ptt (cm108, rts, dtr, auto, none), sound (its
// names in Windows), driver, cable, level, fits (jacks), source.
export const boxes = [
  { id: "dra", name: "Masters Communications DRA-50, DRA-50M or DRA-36M", about: "Small board with a round 6-pin socket", ptt: "cm108", sound: "USB PnP Sound Device or USB Audio Device", fits: ["din6", "din10", "ask"], level: "The two small screws on the board set the levels: R12 for receive and R14 for transmit on the DRA-50 and 50M.", source: [src.masters, src.draptt, src.dralevels] },
  { id: "digirig", name: "Digirig Mobile", about: "Has a COM port as well as sound", ptt: "rts", sound: "USB PnP Sound Device or USB Audio Device", port: "Silicon Labs CP210x USB to UART Bridge", driver: "If no COM port shows, install the CP210x driver from Silicon Labs.", level: "Start with both Windows levels between 20 and 50%, and turn off AGC for the interface's microphone.", source: [src.digirig] },
  { id: "lite", name: "Digirig Lite", about: "Sound and push-to-talk, no COM port", ptt: "cm108", sound: "USB Audio Device", level: "Start with both Windows levels at 50%, and turn off AGC for the interface's microphone.", source: [src.lite] },
  { id: "signalink", name: "SignaLink USB", about: "Box with TX, RX and DLY knobs", ptt: "auto", sound: "USB Audio CODEC", cable: "The SignaLink also needs its jumpers or plug-in module set for your radio. Do this before you connect it. Tigertronics lists the right one for each model.", level: "Set the SignaLink's playback volume in Windows to 100%, then use its TX and RX knobs. Start with TX low and RX near the middle, and DLY fully down.", source: [src.signalink] },
  { id: "scu17", name: "Yaesu SCU-17", about: "Yaesu's own USB interface", ptt: "rts", sound: "USB Audio CODEC", port: "Silicon Labs Standard COM Port", portNote: "It makes two COM ports. The Enhanced one is for control, and the Standard one is for push-to-talk.", driver: "Install Yaesu's virtual COM port driver before you plug it in.", yaesu: true, source: [src.scu] },
  { id: "rigblaster", name: "RIGblaster Advantage", about: "By West Mountain Radio", ptt: "rts", sound: "RIGblaster Advantage Audio", port: "the RIGblaster's COM port", source: [src.rb] },
  { id: "aioc", name: "AIOC (All-In-One Cable)", about: "Small plug for handhelds", ptt: "dtr", sound: "its own name, which appears when you plug it in", port: "the COM port that appears when you plug it in", fits: ["k1"], source: [src.aioc] },
  { id: "other", name: "Another one, or I'm not sure", about: "The guide shows how to find out", ptt: "ask", sound: "a new name that appears when you plug it in" },
  { id: "none", name: "I don't have one", about: "See what to get, and what you can do now", ptt: "none" },
];

export const findRig = id => rigs.find(r => r.id === id), findBox = id => boxes.find(b => b.id === id);
// Radios with sound over USB need nothing else.
export const needsBox = r => !!r && r.jack !== "usb";
// Why this interface does not suit this radio, or "".
export function mismatch(r, b) {
  if (b.fits && !b.fits.includes(r.jack)) return b.id === "aioc" ? "The AIOC plugs straight into handhelds with the two-pin Kenwood plug. It does not fit this radio." : "The DRA boards are made for radios with a round data jack. This radio doesn't have one, so you would need a cable made for it. Ask Masters Communications before you buy or build one.";
  if (b.yaesu && r.brand !== "Yaesu") return "The SCU-17 is made for Yaesu radios. It may not have a cable for this one.";
  return "";
}

const socket = {
  din6: "This radio has a round 6-pin data jack (mini-DIN) on the back. You need a cable from it to your interface.",
  din10: "This radio has a round 10-pin data jack on the back. You need a cable from it to your interface.",
  k1: "This radio uses the two-pin Kenwood plug, for a speaker and a microphone. You need the matching cable for your interface.",
  own: "This radio has its own kind of sockets, so buy the cable that the interface's maker lists for your exact model.",
  ask: "Look on the back of the radio for a round data jack, and check its name in the manual. Buy the cable that the interface's maker lists for your exact model.",
};

// The setup guide. Each step: id, title, text (paragraphs), set (menu, value),
// look (things to find in the manual), links, warn.
export function setup(rigID, boxID) {
  const r = findRig(rigID); if (!r) return null;
  const need = needsBox(r), b = need ? findBox(boxID) : null; if (need && !b) return null;
  const out = [], step = (id, title, text, more = {}) => out.push({ id, title, text: [].concat(text).filter(Boolean), ...more });
  const none = b?.id === "none", ptt = need ? b.ptt : "cat", bad = need && mismatch(r, b), dev = need ? b.sound : "USB Audio CODEC";

  if (bad && b.id === "aioc") {
    step("cable", "Choose another interface", ["Choose a different interface above, or \"I don't have one\" to see what works with this radio."], { warn: bad });
    return { steps: out, fix: [], links: r.source || [], tested: "" };
  }
  if (none) {
    const pick = r.jack === "k1" ? "For handhelds, a Digirig or an AIOC cable is the simplest choice."
      : r.jack === "din6" || r.jack === "din10" ? `A DRA board from Masters Communications (${r.icom ? "they suggest the DRA-36M for Icom" : "the DRA-50M"}), a Digirig or a SignaLink can all work with it.` : "A Digirig or a SignaLink can work with many radios.";
    step("buy", "Choose a sound interface", [r.note, "A sound interface is a small box between the radio and the PC. It carries the sound both ways and presses push-to-talk for you.", pick + " Check that its maker sells a cable for your exact radio before you order.", "Come back and choose your interface above when you have it. The guide will then show the rest."], { links: [src.digirig, src.signalink, ...(["din6", "din10"].includes(r.jack) ? [src.masters] : [])] });
  } else if (need) step("cable", "Get the right cable", [r.note, socket[r.jack],
    b.id === "dra" && r.jack === "din10" ? "Masters Communications lists two ways: their DIN6-164 cable, or Yaesu's CT-164 adapter with a normal 6-pin cable." : "",
    b.id === "dra" && r.jack === "din6" ? (r.icom ? "Masters Communications recommends the DRA-36M for Icom radios. A plain 6-pin cable connects it." : "A plain 6-pin mini-DIN cable is enough.") : "",
    b.id === "dra" && !r.icom && !r.hf && !bad ? "On the DRA-50 and 50M, set jumper JU7 to A for 1200. It comes set to B, for 9600, and it must match the radio's data speed." : "",
    b.id === "digirig" && r.jack === "k1" ? "Digirig sells a cable with this plug. Revision 1.6 and later carries push-to-talk on the sound socket, so it needs no changes." : "", b.cable,
    b.id === "other" ? "To find out which interface you have, look for a name on the box or board. Then choose it above if it is listed." : "",
    "Turn the radio off before you connect the cable."], { warn: bad });
  else step("driver", "Install the USB driver", [r.note, `Look on ${r.brand === "Not listed" ? "the radio maker" : r.brand}'s website for a USB driver for this radio. Install it before you plug the radio in.`, "Then connect one USB cable from the radio to the PC, and turn the radio on. That cable carries both sound and control."]);

  if (none) {
    step("ear", "Try it now without a cable", ["You can start today. Set the radio's speaker beside the PC's microphone, and fldigi will show the text it hears.", "To send, hold the radio's microphone near the PC's speaker, press the radio's push-to-talk by hand, and then start sending in fldigi. Let go when the tones stop. It works best in a quiet room with a wide mode such as MT63-2KL."]);
    step("fldigi", "Set up fldigi to listen", ["In fldigi, open Configure, Config Dialog, Soundcard, Devices. Tick PortAudio, then choose the PC's own microphone for Capture and its speakers for Playback. Press Save."]);
    return finish();
  }

  step("menus", "Set the radio's menus", [r.set ? "Write down the old values first, so you can go back." : "The menu numbers for this radio have not been checked, so they are not shown here. Look for these settings in its manual, and write down the old values first.", `Then set the radio's mode to: ${r.mode}.`],
    { set: r.set || [], look: r.look || [] });

  step("plug", need ? "Plug the interface into the PC" : "Check that Windows sees the radio", [b?.driver,
    `Right-click the Start button and open Device Manager. Under "Sound, video and game controllers" you should see ${dev}.` + (ptt === "cat" ? ` Under "Ports (COM & LPT)", note the radio's COM number, such as COM5.` : ["rts", "dtr"].includes(ptt) ? ` Under "Ports (COM & LPT)", find ${b.port} and note its COM number, such as COM5.` : ""), b?.portNote,
    "Windows may start using the radio as its speaker, and that would put PC sounds on the air. Open Settings, System, Sound, and set output and input back to your normal speakers and microphone."]);

  if (ptt === "cat") step("flrig", "Let flrig control the radio", ["In flrig, open Config, Setup, Transceiver. Choose your radio's model and its COM port" + (r.baud ? `, and set the baud rate to ${r.baud}` : ", and the baud rate you noted in the radio's menu") + ". Press Init. The radio's frequency should appear in flrig." + (r.echo ? " Tick Echo, to match the radio's Echo Back setting." : ""),
    "Set push-to-talk (PTT) to use CAT." + (r.rts ? " If the radio does not transmit that way later, use RTS on the same port instead, because this radio's menu above is set for it." : ""), "Leave flrig open whenever you use fldigi."], { program: "flrig" });

  step("sound", "Choose the sound device in fldigi", ["Start fldigi" + (need ? " after you plug in the interface" : "") + ". Open Configure, Config Dialog, Soundcard, Devices.", `Tick PortAudio. For both Capture and Playback, choose ${dev}. Then press Save.`], { program: "fldigi" });

  const rig = "In fldigi, open Configure, Config Dialog, Rig Control";
  step("ptt", "Set push-to-talk in fldigi", ptt === "cat" ? [`${rig}, flrig. Tick "Enable flrig xcvr control with fldigi as client", and press Save. flrig then switches the radio to transmit for you.`]
    : ptt === "cm108" ? [`${rig}, C-Media PTT. Tick "Use C-Media PTT", choose the interface, and choose GPIO-3. Press Select, then Save.`, "Leave everything on the Hardware PTT page off. This interface does not use it."]
    : ptt === "rts" ? [`${rig}, Hardware PTT. Tick "Use serial port PTT" (or "Use separate serial port PTT"), choose the COM port you noted, and tick Use RTS only. Press Initialize, then Save.`]
    : ptt === "dtr" ? [`${rig}, Hardware PTT. Tick "Use serial port PTT" (or "Use separate serial port PTT"), choose the COM port you noted, and tick Use DTR only. Press Initialize, then Save.`]
    : ptt === "auto" ? ["There is nothing to set. The SignaLink hears the sound from fldigi and switches the radio to transmit by itself.", "Leave every push-to-talk choice in fldigi off, and keep the radio's own VOX off."]
    : [`${rig}. Which page to use depends on your interface:`, "If a COM port appeared when you plugged it in, use Hardware PTT with that port. Try RTS first, and then DTR.", "If only a sound device appeared, try C-Media PTT with GPIO-3.", "If it has a knob for delay, it probably switches by itself, and there is nothing to set."]);

  step("receive", "Set the receive level", [b?.level, "Tune to a signal, or open the squelch so you hear noise. In fldigi, the waterfall should show it as speckles, and the small diamond at the bottom right should be green. If the diamond is red, turn the level down. If it is black, turn it up.",
    r.jack === "k1" || b?.id !== "signalink" && ["own"].includes(r.jack) && !r.hf ? "On a handheld, the volume knob sets this level. Mark its position once it is right." : ""]);

  step("send", "Make a safe first test", ["You need a license to transmit. Connect a dummy load, or an antenna on a clear frequency at the lowest power. Listen first, and give your callsign.",
    "In fldigi, press Tune. The radio should switch to transmit and send one steady tone. Press Tune again to stop. If it stays on, turn the radio off.",
    r.hf ? "Raise the sound level slowly until the radio's ALC meter just starts to move, then turn it back a little. For long digital messages, use about half the radio's full power or less, so that it stays cool."
      : "On FM, too much sound is the usual mistake. Have a friend listen, and turn the level down until your tones sound clean and no louder than a normal voice."]);

  step("others", "Use the same choices in other programs", [`WSJT-X and Winlink's VARA ask for the same two things. For sound, choose ${dev}.` + (ptt === "cat" ? " For push-to-talk, choose CAT with your radio's model, COM port and baud rate. Only one program can use the COM port at a time, so close flrig first." : ptt === "rts" ? " For push-to-talk, choose RTS and the COM port you noted." : ptt === "dtr" ? " For push-to-talk, choose DTR and the COM port you noted." : ptt === "auto" ? " For push-to-talk, choose VOX, or leave it off." : ptt === "cm108" ? " For push-to-talk, look for C-Media or CM108. Not every program has it, so check the interface maker's page." : " For push-to-talk, use what worked in fldigi."), "Run only one of these programs at a time."]);
  return finish();

  function finish() {
    const fix = none ? [["fldigi shows no text", "Move the radio closer, turn its volume up, and check that fldigi is on the same mode as the sender."]] : [
      ["The waterfall stays empty", `Check that Capture is set to ${dev}. If you plugged it in after fldigi started, close fldigi and open it again.`],
      ["The radio never transmits", ptt === "cat" ? "Look at flrig first. If it does not show the radio's frequency, check the COM port and the baud rate." : ptt === "auto" ? "Turn up the SignaLink's TX knob and its Windows volume. Its PTT light should come on." : "Check the push-to-talk step, and that no other program is using the interface."],
      ["The radio transmits but sends no tone", `Check that Playback is set to ${dev}, and that the radio takes its sound from ${need ? "the data jack" : "USB"}, not the microphone.`],
      ["The radio transmits as soon as a program starts", "Turn the radio off. In the program, turn off RTS and DTR for the control port, and turn off the radio's VOX."],
      ["It stops working when you transmit", "Radio energy may be getting into the USB cable. Lower the power, move the antenna away, and use a shorter cable or a ferrite clip."]];
    const seen = new Set, links = [...(r.source || []), ...(b?.source || [])].filter(l => !seen.has(l.url) && seen.add(l.url));
    return { steps: out, fix, links, tested: r.tested || "" };
  }
}
