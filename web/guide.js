// The Getting started plan: a few answers in, an ordered list of steps out.
export const licenses = [["none", "Not licensed yet"], ["tech", "Technician"], ["general", "General, Advanced or Extra"], ["gmrs", "GMRS only"]];
export const uses = [
  ["local", "Talk on local repeaters and nets", "Everyday conversation around town"],
  ["digital", "Try digital modes like FT8", "Long distances with little power, using the PC"],
  ["pota", "Take a radio to parks (POTA)", "Make contacts from state and national parks"],
  ["sota", "Take a radio up summits (SOTA)", "Make contacts from hilltops and mountains"],
  ["races", "Help in emergencies (RACES, ARES)", "Pass messages for local agencies"],
  ["winlink", "Send email by radio (Winlink)", "Works when the internet is down"],
];
export const radios = [
  ["none", "I don't have one yet"], ["handheld", "Handheld (HT)"], ["mobile", "Car or desk radio for 2 m and 70 cm"],
  ["usb", "HF radio with a USB port"], ["hf", "HF radio without USB"],
];
const link = (name, url) => ({ name, url });
const yt = "https://www.youtube.com/";

// Each step: id, title, text (paragraphs), and what to press: program (find or
// install it), page (of the launcher), links. auto steps tick themselves.
export function plan({ license, uses: want = [], radio }) {
  const w = k => want.includes(k), out = [], step = (id, title, text, more = {}) => out.push({ id, title, text: [].concat(text), ...more });
  const ham = license === "tech" || license === "general", hf = radio === "usb" || radio === "hf", vhf = radio === "handheld" || radio === "mobile", any = radio !== "none";
  const forms = w("races"), data = w("digital") || w("winlink") || forms;

  if (license === "none") step("license", "Get your license", [
    "You can listen to anything without a license, but you need one to transmit. The Technician exam has 35 multiple-choice questions, and you pass with 26 right. The full list of questions is public, so you can practice with the real ones.",
    "Before the exam, get a free FCC Registration Number (FRN) from the FCC's website. Expect an exam fee of about $15 and a $35 fee to the FCC. Some groups give the exam online."],
    { links: [link("How to get a Technician license", "https://www.arrl.org/getting-your-technician-license"), link("What to bring to the exam", "https://www.arrl.org/what-to-bring-to-an-exam-session")] });
  step("me", ham || license === "gmrs" ? "Enter your callsign and location" : "Enter your location", [
    "The launcher uses your location for weather, radar, sunrise and distances. A grid square is a short code for where you are, and Setup can work it out for you." + (license === "none" ? " Leave the callsign empty until you have one." : "")], { page: "setup", press: "Open Setup", auto: true });
  if (license === "gmrs") step("gmrs", "Know what your GMRS license covers", [
    "GMRS is for voice between you, your family and other licensees, on its own channels and repeaters. It does not cover the amateur bands, so FT8, POTA, SOTA and Winlink need an amateur license as well.",
    "The Technician exam is the usual next step, and you keep your GMRS license."],
    { links: [link("GMRS rules at the FCC", "https://www.fcc.gov/general/general-mobile-radio-service-gmrs"), link("How to get a Technician license", "https://www.arrl.org/getting-your-technician-license")] });
  if (license === "tech" && (hf || hfNeeded(want))) step("limits", "Know where a Technician can transmit", [
    "You have every amateur band above 50 MHz. On HF, voice is allowed from 28.300 to 28.500 MHz, and digital modes such as FT8 from 28.000 to 28.300 MHz. On 80, 40 and 15 meters you have Morse code only, in part of each band. The HF limit is 200 watts.",
    "For more of HF, the next exam is General."], { page: "ref", press: "Open Frequencies" });
  if (!any) step("radio", "Choose a first radio", [
    hfNeeded(want) ? "Handhelds reach local repeaters. For FT8, parks and long distances, an HF radio does far more. One with a USB port is the easiest to use with a PC, because a single cable carries the sound and the controls."
      : "A handheld for 2 meters and 70 centimeters is a low-cost start, and reaches local repeaters. A car or desk radio with an outside antenna reaches much farther.",
    "Ask a local club before you buy. Members often let you try a radio, and know what works in your area."], { links: [link("Find a club", "https://www.arrl.org/find-a-club")] });

  if (license === "gmrs") {
    if (radio !== "usb" && radio !== "hf") step("gmrsnet", "Find a repeater and listen first", ["Many areas have GMRS repeaters, and some have weekly nets. Listen for a while, then give your callsign and say hello. Use a radio that is certified for GMRS."], { links: [link("Find GMRS repeaters", "https://mygmrs.com/")] });
    step("gmrslookup", "Save the GMRS callsign list", ["With the FCC's list on this PC, you can look up who you hear, even without internet."], { page: "calls", press: "Open Callsigns" });
    return out;
  }

  if (w("local") || forms) step("channels", "Add your local frequencies", ["Look up the repeaters near you and add the ones you hear well, with their tones. Most repeaters need a tone (PL) before they will let you in."],
    { page: "ref", press: "Open Frequencies", links: [link("Find repeaters", "https://www.repeaterbook.com/")], auto: true });
  if (vhf && (w("local") || forms)) step("chirp", "Program your radio from the PC", ["CHIRP fills in many radios' channels from the PC. You need the programming cable for your model.", "Always read from the radio first and save that file. It is your way back if something goes wrong."], { program: "chirp" });

  if (data && any) {
    const rig = { page: "rig", press: "Get the steps for your radio" };
    if (radio === "usb") step("cable", "Connect the radio to the PC", ["Look on the radio maker's website for a USB driver, and install it before you plug in the cable. Then one USB cable carries both sound and controls.", "In the radio's menu, note the CI-V or CAT baud rate. Programs will ask for it."], rig);
    else step("cable", "Get a sound interface", [(radio === "hf" ? "Without USB, the radio" : "To use digital modes, your radio") + " needs a small box between it and the PC, such as a Digirig or SignaLink, with the cable made for your model."], rig);
    step("sound", "Keep Windows sounds off the air", ["When the radio is connected, Windows may start using it as the speaker. In Windows, open Settings, System, Sound, and set output and input back to your normal speakers and microphone.", "Choose the radio's sound device only inside the radio programs. It is often called USB Audio CODEC or USB PnP Sound Device."]);
  }
  if (hf && (forms || w("digital"))) step("flrig", "Let programs control the radio", ["flrig reads and sets the radio's frequency, and shares it with fldigi. Choose your radio's model, its COM port and the baud rate you noted, then press Init."], { program: "flrig" });
  if (w("digital")) {
    if (!hf && any) step("ft8hf", "Plan for an HF radio", ["Most FT8 activity is on HF. A radio for 2 m and 70 cm only will hear very little of it."]);
    step("wsjtx", "Install WSJT-X for FT8", ["In its settings, enter your callsign and grid, choose the radio's sound device for input and output, and test the radio connection. Set the radio to USB or USB-D (data) mode on every band."], { program: "wsjtx" });
    step("clock", "Set the PC clock", ["FT8 only works when the clock is within about 1 second. The top of this window shows how far off it is. To correct it, open Windows Settings, Time & language, Date & time, and press Sync now."]);
    step("ft8", "Make your first FT8 contact", [(license === "tech" ? "As a Technician, use 28.074 MHz on 10 meters, best in daylight, or 50.313 MHz on 6 meters." : license === "none" ? "You can receive now. Try 14.074 MHz by day and 7.074 MHz at night. Wait for your license to transmit." : "Try 14.074 MHz by day and 7.074 MHz at night."),
      "Watch for a few minutes first. Then lower the Pwr slider in WSJT-X until the radio's power just starts to drop, which keeps your signal clean. Double-click a station calling CQ to answer it."], { page: "bands", press: "See which bands are open" });
  }
  if (forms) {
    step("group", "Join your local group", ["Emergency work is done through a local group, so join before you are needed. Ask your county's emergency management office about RACES, and look for the ARES group near you.", "Most groups ask for FEMA's free online courses IS-100, IS-200, IS-700 and IS-800. Check which ones yours wants."],
      { links: [link("About ARES", "https://www.arrl.org/ares"), link("FEMA's free courses", "https://training.fema.gov/is/crslist.aspx")] });
    step("fldigi", "Install fldigi", ["fldigi turns text into tones and back. Many emergency nets use it. Ask your group which mode they use.", "K4REF's videos show the setup step by step. They are from 2017, so some screens look a little different now."],
      { program: "fldigi", ...(any ? { page: "rig", press: "Connect it to your radio" } : {}), links: [link("Video: set up fldigi (21 min)", yt + "watch?v=FKZapCXJdAw"), link("Video: use fldigi (19 min)", yt + "watch?v=2HM9vk_zuz0"), link("Whole series", yt + "playlist?list=PL0-gH_7Nm60Z6p2neDg9pZxIbGPPkDNmh")] });
    step("flmsg", "Install flmsg for message forms", ["flmsg fills in standard forms such as ICS-213 and sends them through fldigi. Practice with your group's net before an event."],
      { program: "flmsg", links: [link("Video: set up flmsg (16 min)", yt + "watch?v=r_hP_Nddu2A"), link("Video: send files with flamp (12 min)", yt + "watch?v=OMFx7h-hTt0")] });
    step("bag", "Pack your bag from the checklist", ["The RACES checklist is a starting point. Change it to match what your group asks for."], { page: "lists", press: "Open Checklists" });
  }
  if (w("winlink") || forms) {
    step("winlink", "Install Winlink Express", ["Winlink sends email over the radio. On first start, add your callsign, choose a password, and enter a normal email address for password recovery. It is free. You can close the reminder to register."], { program: "winlink" });
    if (ham) step("telnet", "Send a test message without the radio", ["In Winlink Express, choose Telnet Winlink beside Open Session. Write a message to your own email and post it to the outbox. Then open the session and press Start. This checks your account before you add the radio."]);
    if (any) step("vara", vhf ? "Add VARA FM for sending by radio" : "Add VARA HF for sending by radio", ["VARA is the modem most Winlink stations use. It is free at a lower speed, and a paid key makes it faster."], { program: vhf ? "varafm" : "varahf" });
  }
  if (w("pota")) step("pota", "Get ready for your first park", ["Make a free account at pota.app and answer stations in parks from home first. The Spots page shows who is on now.", "To activate a park, you need 10 contacts in one UTC day, with you and all your equipment inside the park on public property. Afterward, upload your log to pota.app."],
    { page: "spots", press: "Open Spots", links: [link("POTA account", "https://pota.app/"), link("POTA rules", "https://docs.pota.app/docs/rules.html")] });
  if (w("sota")) step("sota", "Get ready for your first summit", ["Look up a listed summit near you, and check its access and the weather. You need at least 4 contacts for an activation. Operate from batteries, away from your car.", vhf ? "A handheld can be enough near a city, using 146.520 MHz FM." : "Many summits are worked with a small HF radio or a handheld."],
    { page: "lists", press: "Open Checklists", links: [link("About SOTA", "https://www.sota.org.uk/")] });
  if (w("pota") || w("sota") || w("digital")) {
    step("log", "Log a practice contact", ["The Contacts page keeps your log without internet, and exports the ADIF file that POTA and most logbooks accept."], { page: "contacts", press: "Open Contacts", auto: true });
    step("wrl", "Add an online logbook, if you want one", ["World Radio League Desktop keeps your contacts online as well, and can collect them from WSJT-X. You can skip this."], { program: "wrl", optional: true });
  }
  if (w("local")) step("net", license === "none" ? "Listen to a local net" : "Check in to a local net", ["A net is a scheduled on-air meeting, and most welcome newcomers. Find the day and time from a local club. " + (license === "none" ? "Listen now, and you will know how it goes when your license arrives." : "Listen first. When net control asks for check-ins, give your callsign, name and town.")], { links: [link("Find a club", "https://www.arrl.org/find-a-club")] });
  return out;
}
const hfNeeded = want => want.some(k => ["digital", "pota", "sota"].includes(k));

// Whether a step that watches itself is done.
export function autoDone(s, { settings, channels, contacts, programs }) {
  if (s.program) return !!programs.find(p => p.id === s.program)?.found;
  if (s.id === "me") return settings.lat != null;
  if (s.id === "channels") return channels > 0;
  if (s.id === "log") return contacts > 0;
  return false;
}
