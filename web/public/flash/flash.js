// Scale setup over Web Serial: talks to the firmware console (one command per line, "@" lines carry JSON).
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const EN = document.documentElement.lang === "en";
  const tr = (cs, en) => (EN ? en : cs);
  const fmt1 = new Intl.NumberFormat(tr("cs-CZ", "en-US"), { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  const fmt2 = new Intl.NumberFormat(tr("cs-CZ", "en-US"), { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  const fmt3 = new Intl.NumberFormat(tr("cs-CZ", "en-US"), { minimumFractionDigits: 3, maximumFractionDigits: 3 });

  const ACTION_IDS = ["save", "wifitest", "scan", "upload", "livebtn", "tare", "cal", "dsfind", "run", "cmd", "send", "disconnect"];
  let port = null, reader = null, writer = null, readDone = null;
  let buffer = "";
  let waiters = [];
  let queue = Promise.resolve();
  let liveTimer = null, livePending = false;
  let foreign = false;  // a board from outside this account: its server and certificate settings are not trusted
  let hasDomain = false;  // firmware 1.1.1 and newer checks the name of the RADIUS server

  if (!("serial" in navigator)) {
    $("nosupport").hidden = false;
    $("connect").disabled = true;
  }
  // Fresh URL every load: browsers kept an old manifest and flashed the old firmware
  const manifestUrl = `/flash/manifest.json?t=${Date.now()}`;
  let latest = "";
  fetch(manifestUrl).then((r) => r.json()).then((m) => { latest = m.version; }).catch(() => {});
  if (!$("url").value) $("url").value = `${location.origin}/api/v1/ingest`;
  // Setup needs an account: a new scale is saved into it. This is guidance, the API enforces ownership.
  const myScales = new Set();
  let setupId = "";  // scale chosen in "Moje váhy"; saving gives it a new token
  fetch("/api/v1/scales", { credentials: "same-origin" }).then(async (r) => {
    const list = await r.json();
    if (r.status === 401) { $("gate").hidden = false; try { localStorage.removeItem("uloskop-wifi"); } catch {} return; }
    if (!r.ok) throw new Error();
    loadWifi();
    list.forEach((s) => { myScales.add(s.id); $("which").add(new Option(s.name, s.id)); });
    takeHandoff(list);
    $("setup").hidden = false;
  }).catch(() => { $("gateerr").hidden = false; })
    .finally(() => { $("selfhost").hidden = false; });  // shown with the answer, so it never jumps

  function takeHandoff(list) {
    const id = new URLSearchParams(location.hash.slice(1)).get("id");
    if (!id) return;
    const scale = list.find((s) => s.id === id);
    if (!scale) { $("handoffnote").hidden = false; return; }
    setupId = id;
    $("scale_id").value = id;
    $("which").value = id;
    describeChoice();
  }
  function describeChoice() {
    $("whichnote").textContent = $("which").value
      ? tr("Deska, kterou připojíte, se nastaví jako tato váha. Naměřená data zůstanou; původní deska přestane data posílat.", "The board you connect will be set up as this scale. Existing readings stay; the old board will stop sending data.")
      : tr("Nová váha se do vašeho účtu přidá sama. Už nastavená váha zůstane pod svým názvem.", "A new scale is added to your account automatically. A scale that is already set up keeps its name.");
  }
  $("which").addEventListener("change", () => {
    setupId = $("scale_id").value = $("which").value;
    $("token").value = "";
    history.replaceState(null, "", setupId ? `#id=${setupId}` : location.pathname);
    describeChoice();
    if (writer) cmd("show", /^@config /, 3000).catch(() => {});  // re-read whose board is connected
  });
  describeChoice();
  // Wi-Fi settings remembered in this browser only if asked for, and erased on sign-out (site-chrome.js, useAuth.ts)
  const WIFI_KEYS = ["wifitype", "ssid", "pass", "eap_user", "eap_domain", "eap_ca"];
  try { localStorage.removeItem("vahy-wifi"); } catch {}  // older versions of this page kept it without asking
  function loadWifi() {
    try {
      const saved = JSON.parse(localStorage.getItem("uloskop-wifi") || "null");
      if (!saved) return;
      WIFI_KEYS.forEach((k) => { if (saved[k]) $(k).value = saved[k]; });
      $("remember").checked = true;
      toggleWifiType();
    } catch {}
  }

  // ---------- log + line handling ----------
  function log(text) {
    const el = $("log");
    el.textContent += text + "\n";
    if (el.textContent.length > 60000) el.textContent = el.textContent.slice(-40000);
    el.scrollTop = el.scrollHeight;
  }

  function parseAt(line, tag) {
    try { return JSON.parse(line.slice(tag.length + 2)); } catch { return null; }
  }

  // The firmware answers in Czech without accents; the English page adds what the line means
  const SCALE_EN = [
    ["ERR prevodnik", "load cell amplifier (NAU7802) not found"],
    ["OK tara", "tare saved"],
    ["ERR zadejte hmotnost", "enter the weight in kg, for example cal 20.15"],
    ["ERR zmena je prilis mala", "the change is too small: is the weight on the scale, and did you tare it first?"],
    ["OK kalibrace", "calibration saved"],
    ["INFO surova hodnota", "the raw value drops under load: it works, only the A+/A- wires are swapped"],
    ["OK jediny teplomer", "only one temperature probe found, it is used for both the load cell and winter mode"],
    ["ERR nalezeno", "wrong number of temperature probes, 1 or 2 expected. Check the 4.7 kOhm resistor between DQ and 3V3 and the wire order"],
    ["INFO zahrejte", "warm the probe that belongs on the load cell in your hand (60 s at most)"],
    ["ERR zadny teplomer", "no probe warmed up by 1.5 °C"],
    ["OK tenzometr=", "probes assigned: tenzometr = load cell, krabice = box"],
    ["ERR neni nastavene ssid", "the Wi-Fi network name is not set"],
    ["ERR chybi ssid", "the network name, server address, scale ID or token is missing"],
    ["ERR chybi eap_ca", "enterprise Wi-Fi needs the CA certificate and the name of the RADIUS server"],
    ["ERR server -100", "an address without https is allowed only with HTTPS verification turned off"],
    ["ERR nastaveni se", "the settings could not be erased"],
    ["ERR Wi-Fi se nepripojila", "Wi-Fi did not connect"],
    ["ERR neznamy klic", "unknown setting or wrong value"],
    ["ERR neznamy prikaz", "unknown command"],
    ["OK nastaveni smazano", "settings erased"],
    ["WARN chybi", "setup is incomplete, the scale will only measure and store readings"],
    ["INFO hledam aktualizaci", "looking for an update; the scale restarts after installing it"],
    ["INFO aktualizace: nejnovejsi", "the scale already has the newest version"],
    ["INFO aktualizace:", "no update was installed"],
    ["OK spoustim", "starting to measure"],
    ["Prikazy:", "commands: show = settings, set <key> <value> = save a setting, read = one reading, tare = tare the empty scale, cal <kg> = calibrate with a known weight, ds = list temperature probes, dsfind = identify the load cell probe, wifi = test Wi-Fi, scan = list networks, upload = measure and send now, update = download and install newer firmware, mac = MAC address, factory = erase all settings, run = leave the console and start measuring, reboot = restart"],
    ["Konzole: napiste", "type 'help' within 20 s, or the scale starts measuring"],
    ["Konzole: vaha neni", "the scale is not set up yet, type 'help'"],
  ];

  function onLine(line) {
    log(line);
    const meaning = EN && SCALE_EN.find(([cs]) => line.startsWith(cs));
    if (meaning) log(`[= ${meaning[1]}]`);
    if (line.startsWith("@hello ")) {
      const h = parseAt(line, "hello");
      if (h) $("devinfo").textContent = `firmware ${h.fw} · MAC ${h.mac}`;
      // The scale just restarted: a configured one leaves the console after 20 s without input,
      // and whatever was sent before the restart is lost. Hold the console and fail those commands now.
      if (writer) {
        writer.write(new TextEncoder().encode("\n")).catch(() => {});
        const lost = waiters;
        waiters = [];
        lost.forEach((w) => w.reject(new Error(tr("váha se restartovala, zkuste to znovu", "the scale restarted, try again"))));
        cmd("show", /^@config /, 3000).catch(() => {});
        log(tr("[Váha se restartovala, konzole zůstává otevřená.]", "[The scale restarted, the console stays open.]"));
      }
    } else if (line.startsWith("@config ")) {
      // Only as the answer to our own "show". Text the scale merely relays (names of nearby
      // networks, a server's reply) can contain a line that looks like "@config" and would
      // otherwise rewrite the server address in the form.
      const c = waiters.some((w) => w.match.source === "^@config ") && parseAt(line, "config");
      if (c) fillForm(c);
    } else if (line.startsWith("@reading ")) {
      const r = parseAt(line, "reading");
      if (r) showLive(r);
    } else if (line.startsWith("@mac ")) {
      $("mac").textContent = tr(`MAC adresa pro registraci v síti: ${line.slice(5).replace(/"/g, "")}`, `MAC address for registering on the network: ${line.slice(5).replace(/"/g, "")}`);
    }
    waiters = waiters.filter((w) => {
      if (w.match.test(line)) { w.resolve(line); return false; }
      return true;
    });
  }

  async function readLoop() {
    const decoder = new TextDecoderStream();
    readDone = port.readable.pipeTo(decoder.writable).catch(() => {});
    reader = decoder.readable.getReader();
    try {
      for (;;) {
        const { value, done } = await reader.read();
        if (done) break;
        buffer += value;
        let i;
        while ((i = buffer.indexOf("\n")) >= 0) {
          const line = buffer.slice(0, i).replace(/\r$/, "");
          buffer = buffer.slice(i + 1);
          if (line.length) onLine(line);
        }
      }
    } catch (e) {
      log(tr(`[spojení přerušeno: ${e.message}]`, `[connection lost: ${e.message}]`));
    } finally {
      cleanup();
    }
  }

  function write(line) {
    log(`> ${line.startsWith("set token") || line.startsWith("set pass") || line.startsWith("set eap_pass") ? line.split(" ").slice(0, 2).join(" ") + " ***" : line}`);
    return writer.write(new TextEncoder().encode(line + "\n"));
  }

  // send a command and wait for a matching reply line
  function cmd(line, match, timeoutMs = 8000) {
    const job = queue.then(() => new Promise((resolve, reject) => {
      if (!writer) return reject(new Error(tr("nepřipojeno", "not connected")));
      const w = { match, resolve };
      waiters.push(w);
      const t = setTimeout(() => {
        waiters = waiters.filter((x) => x !== w);
        reject(new Error(tr(`váha neodpověděla na „${line.split(" ")[0]}“`, `the scale did not answer “${line.split(" ")[0]}”`)));
      }, timeoutMs);
      w.resolve = (l) => { clearTimeout(t); resolve(l); };
      w.reject = (e) => { clearTimeout(t); reject(e); };
      write(line).catch(reject);
    }));
    queue = job.catch(() => {});
    return job;
  }
  const OKERR = /^(OK|ERR)\b/;

  // ---------- connection ----------
  function setConnected(on) {
    $("status").textContent = on ? tr("připojeno", "connected") : tr("nepřipojeno", "not connected");
    $("status").className = "status " + (on ? "on" : "off");
    $("connect").disabled = on || !("serial" in navigator);
    ACTION_IDS.forEach((id) => { $(id).disabled = !on; });
  }

  function cleanup() {
    stopLive();
    ["lv-kg", "lv-raw", "lv-tc", "lv-tb", "lv-vb"].forEach((k) => { $(k).textContent = "–"; });  // a frozen last reading looks live
    writer = null;
    setConnected(false);
  }

  // USB chips found on ESP32-C3 boards: Espressif, WCH, Silicon Labs, FTDI
  const USB_CHIPS = [0x303a, 0x1a86, 0x10c4, 0x0403].map((usbVendorId) => ({ usbVendorId }));
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  $("connect").addEventListener("click", async () => {
    try {
      const picked = await navigator.serial.requestPort({ filters: USB_CHIPS });
      await open(picked);
    } catch (e) {
      if (e.name !== "NotFoundError") log(tr(`[nelze otevřít port: ${e.message}]`, `[cannot open the port: ${e.message}]`));
    }
  });

  async function open(p) {
    await p.open({ baudRate: 115200 });
    port = p;
    foreign = false;
    writer = port.writable.getWriter();
    setConnected(true);
    readLoop();
    $("fwbox").hidden = true;
    $("fwstate").textContent = tr("Zjišťuji, co je ve váze…", "Checking what is on the scale…");
    const config = await wake();
    if (port !== p || !writer) { $("fwstate").textContent = ""; return; }  // disconnected meanwhile
    const fw = config && config.fw;
    const old = fw && latest && fw.localeCompare(latest, undefined, { numeric: true }) < 0;
    $("fwstate").textContent = !config
      ? tr("Deska neodpovídá. Nová deska v sobě ještě nemá firmware, tak ho nainstalujte. Pokud už ho má, stiskněte na ní RESET a připojte ji znovu.", "The board is not answering. A new board has no firmware yet, so install it. If it already has it, press RESET on the board and connect again.")
      : old ? tr(`Ve váze je firmware ${fw}, novější je ${latest}.`, `The scale has firmware ${fw}; ${latest} is newer.`)
        : tr(`Firmware ${fw} je aktuální. Pokračujte nastavením Wi-Fi.`, `Firmware ${fw} is up to date. Continue with the Wi-Fi settings.`);
    $("fwbox").hidden = !!config && !old;
    $("fwfresh").hidden = !!config;
    $("fwupdate").hidden = !config;
    $("install").textContent = config ? tr("Aktualizovat firmware", "Update the firmware") : tr("Nainstalovat firmware", "Install the firmware");
    if (config) cmd("mac", /^@mac /, 3000).catch(() => {});
  }

  // A scale that is set up sleeps most of the time, so restart it over the cable (RTS is wired to reset)
  async function wake() {
    for (let i = 0; i < 4 && writer; i++) {
      if (i === 1) {
        try {
          await port.setSignals({ dataTerminalReady: false, requestToSend: true });
          await sleep(150);
          await port.setSignals({ dataTerminalReady: false, requestToSend: false });
        } catch {}
        await sleep(2500);
      }
      try { return parseAt(await cmd("show", /^@config /, 2500), "config"); } catch {}
    }
    return null;
  }

  // (our change in the vendored dialog: a link sent by the board must be http(s), keep it when updating)
  // The installer dialog gets the port that is already chosen; afterwards the page connects again by itself
  $("install").addEventListener("click", async () => {
    const p = port;
    $("install").disabled = true;
    try {
      await import("/flash/vendor/esp-web-tools/install-dialog-C5LjR_e6.js");
      await disconnect();
      await p.open({ baudRate: 115200, bufferSize: 8192 });
      const dialog = document.createElement("ewt-install-dialog");
      dialog.port = p;
      dialog.manifestPath = manifestUrl;
      dialog.addEventListener("closed", async () => {
        try { await p.close(); } catch {}
        open(p).catch((e) => log(tr(`[nelze otevřít port: ${e.message}]`, `[cannot open the port: ${e.message}]`)));
      }, { once: true });
      document.body.appendChild(dialog);
    } catch (e) {
      log(tr(`[chyba: ${e.message}]`, `[error: ${e.message}]`));
    } finally { $("install").disabled = false; }
  });

  $("disconnect").addEventListener("click", async () => {
    await disconnect();
    $("fwbox").hidden = true;
    $("fwstate").textContent = "";
  });
  async function disconnect() {
    stopLive();
    try { if (reader) await reader.cancel(); } catch {}
    try { if (readDone) await readDone; } catch {}
    try { if (writer) writer.releaseLock(); } catch {}
    try { if (port) await port.close(); } catch {}
    port = null;
    cleanup();
  }

  // ---------- form ----------
  const OWN_URL = `${location.origin}/api/v1/ingest`;
  function fillForm(c) {
    foreign = foreign || !!setupId || !myScales.has(c.scale_id);
    hasDomain = c.eap_domain !== undefined;
    for (const k of foreign ? ["ssid", "eap_user"] : ["url", "ssid", "eap_user", "eap_domain"]) if (c[k]) $(k).value = c[k];
    if (c.ssid) $("wifitype").value = c.eap_user ? "eap" : "psk";
    if (foreign) $("url").value = OWN_URL;
    if (!setupId && !$("token").value) {  // a new token comes with its own ID
      const mine = myScales.has(c.scale_id);
      $("scale_id").value = mine ? c.scale_id : "";
      if (c.scale_id && !mine) {
        log(tr(`[Váha je nastavená jako ${c.scale_id}, ale ve vašem účtu není. Uložit do váhy ji do něj přidá jako novou.]`, `[The scale is set up as ${c.scale_id}, but it is not in your account. Save to scale will add it there as a new one.]`));
      }
    }
    $("tls").value = (!foreign && c.tls) || "verify";
    if (foreign && ((c.url && c.url !== OWN_URL) || c.tls === "insecure"))
      log(tr("[Adresu serveru a ověřování HTTPS z této desky nepřebírám, vyplnil jsem bezpečné výchozí hodnoty.]", "[The server address and HTTPS verification stored on this board are not used; the form has the safe defaults.]"));
    if (c.interval) $("interval").value = c.interval;
    $("autoupdate").hidden = c.auto_update === undefined;  // firmware older than 1.1.0
    $("auto_update").checked = c.auto_update !== 0;
    $("pass").placeholder = c.pass ? tr("uloženo – vyplňte jen pro změnu", "saved – fill in only to change it") : "";
    $("eap_pass").placeholder = c.eap_pass ? tr("uloženo – vyplňte jen pro změnu", "saved – fill in only to change it") : "";
    $("eap_ca").placeholder = c.eap_ca && !foreign ? tr("(uloženo – vyplňte jen pro změnu)", "(saved – fill in only to change it)") : "-----BEGIN CERTIFICATE-----";
    if (!c.url) $("url").value = OWN_URL;
    toggleWifiType();
    serverWarning();
  }

  function serverWarning() {
    const other = $("url").value.trim().split("/").slice(0, 3).join("/");
    const text = $("tls").value === "insecure"
      ? tr("Ověřování HTTPS je vypnuté. Kdo je ve stejné síti, může číst data i přístupový klíč váhy. Pokud nejde o test, zapněte ho v Pokročilém nastavení.", "HTTPS verification is off. Anyone on the same network can read the data and the access key of the scale. Unless this is a test, turn it on in Advanced settings.")
      : other && other !== location.origin ? tr(`Váha bude posílat data na jiný server: ${other}`, `The scale will send its data to another server: ${other}`) : "";
    $("srvwarn").textContent = text;
    $("srvwarn").hidden = !text;
  }
  $("url").addEventListener("input", serverWarning);
  $("tls").addEventListener("change", serverWarning);

  function toggleWifiType() {
    const eap = $("wifitype").value === "eap";
    document.querySelectorAll("[data-eap]").forEach((el) => { el.hidden = !eap; });
    document.querySelectorAll("[data-psk]").forEach((el) => { el.hidden = eap; });
  }
  $("wifitype").addEventListener("change", toggleWifiType);
  toggleWifiType();

  async function run(button, fn) {
    button.disabled = true;
    try { await fn(); } catch (e) { log(tr(`[chyba: ${e.message}]`, `[error: ${e.message}]`)); } finally { if (writer) button.disabled = false; }
  }

  // The API answers in Czech; an unknown message falls back to the status code
  const SERVER_EN = {
    "Dosáhli jste maximálního počtu vah.": "you have reached the maximum number of scales",
    "Váha nebyla nalezena.": "the scale was not found",
    "Příliš mnoho požadavků, zkuste to později.": "too many requests, try again later",
  };

  async function post(path, body) {
    const r = await fetch(path, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (r.status === 401) throw new Error(tr("přihlášení vypršelo. Přihlaste se v nové záložce a zkuste to znovu", "your session has expired. Sign in in a new tab and try again"));
    const data = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error((EN ? SERVER_EN[data.error] : data.error) || `${tr("server vrátil", "the server returned")} ${r.status}`);
    return data;
  }

  // New scale: register it under the logged-in account; the server picks the ID (rename later in "Moje váhy")
  async function registerScale() {
    const data = await post("/api/v1/scales", { name: tr("Nová váha", "New scale"), location: "" });
    myScales.add(data.id);
    $("which").add(new Option(tr("Nová váha", "New scale"), data.id));
    $("scale_id").value = data.id;
    $("token").value = data.token;
    log(tr(`[Ve vašem účtu je nová váha ${data.id}, název změníte v Moje váhy.]`, `[Your account has a new scale ${data.id}. You can rename it in My scales.]`));
  }

  $("save").addEventListener("click", () => run($("save"), async () => {
    if (!$("url").value.trim().startsWith("https://") && $("tls").value !== "insecure")
      throw new Error(tr("adresa serveru musí začínat https://. Adresu http:// lze použít jen pro test s vypnutým ověřováním HTTPS", "the server address must start with https://. An http:// address works only for testing, with HTTPS verification turned off"));
    if ($("wifitype").value === "eap" && !hasDomain)
      throw new Error(tr("podniková Wi-Fi potřebuje firmware 1.1.1 nebo novější, nejdřív ho aktualizujte", "enterprise Wi-Fi needs firmware 1.1.1 or newer, update it first"));
    if ($("wifitype").value === "eap" && !$("eap_domain").value.trim())
      throw new Error(tr("vyplňte jméno serveru RADIUS. Bez něj by heslo mohl získat falešný přístupový bod", "fill in the RADIUS server name. Without it a fake access point could get the password"));
    const sets = [];
    const add = (k, v) => sets.push(`set ${k} ${v}`);
    if (!$("scale_id").value.trim()) await registerScale();  // a token without an ID is useless (usually browser autofill)
    const id = $("scale_id").value.trim();
    if (!/^[a-z0-9][a-z0-9-]{0,31}$/.test(id)) throw new Error(tr(`ID váhy „${id}“ není platné (jen malá písmena, číslice a pomlčky). Vyberte váhu nahoře na stránce.`, `The scale ID “${id}” is not valid (lowercase letters, digits and hyphens only). Choose the scale at the top of the page.`));
    // stays in the field until everything is written, so a retry reuses it
    if (id === setupId && !$("token").value.trim()) $("token").value = (await post(`/api/v1/scales/${id}/token`, {})).token;
    add("scale_id", id);
    add("url", $("url").value.trim());
    add("ssid", $("ssid").value.trim());
    add("tls", $("tls").value);
    add("interval", String(Math.max(60, parseInt($("interval").value, 10) || 900)));
    if (!$("autoupdate").hidden) add("auto_update", $("auto_update").checked ? "1" : "0");
    if ($("token").value.trim()) add("token", $("token").value.trim());
    if ($("wifitype").value === "psk") {
      add("eap_user", "-");
      if ($("pass").value) add("pass", $("pass").value);
    } else {
      if (!$("eap_ca").value.trim() && !$("eap_ca").placeholder.startsWith("("))
        throw new Error(tr("vyplňte CA certifikát. Bez něj by heslo mohl získat falešný přístupový bod", "fill in the CA certificate. Without it a fake access point could get the password"));
      add("eap_domain", $("eap_domain").value.trim());
      add("eap_user", $("eap_user").value.trim());
      if ($("eap_pass").value) add("eap_pass", $("eap_pass").value);
      if ($("eap_ca").value.trim()) add("eap_ca", $("eap_ca").value.trim().replace(/\r?\n/g, "\\n"));
    }
    for (const s of sets) {
      const r = await cmd(s, OKERR);
      if (r.startsWith("ERR")) throw new Error(r);
    }
    try {
      if ($("remember").checked) localStorage.setItem("uloskop-wifi", JSON.stringify(Object.fromEntries(WIFI_KEYS.map((k) => [k, $(k).value]))));
      else localStorage.removeItem("uloskop-wifi");
    } catch {}
    $("token").value = "";
    foreign = false;
    setupId = $("which").value = "";  // the next board connected on this page is a different scale
    describeChoice();
    history.replaceState(null, "", location.pathname);
    await cmd("show", /^@config /);
    log(tr("[Nastavení uloženo do váhy.]", "[Settings saved to the scale.]"));
  }));

  $("wifitest").addEventListener("click", () => run($("wifitest"), async () => {
    const line = await cmd("wifi", /^(@wifi |ERR)/, 40000);
    if (line.startsWith("ERR")) throw new Error(tr(`${line} – nejdřív klikněte na Uložit do váhy`, `${line} – click Save to scale first`));
    const r = JSON.parse(line.replace(/^@wifi /, "") || "{}");
    if (r.ok) { log(tr(`[Wi-Fi OK: signál ${r.rssi} dBm, připojení za ${r.ms} ms, IP ${r.ip}]`, `[Wi-Fi OK: signal ${r.rssi} dBm, connected in ${r.ms} ms, IP ${r.ip}]`)); return; }
    // ESP-IDF wifi_err_reason_t codes, firmware 1.0.1+
    const why = { 201: tr("síť nenalezena: nevysílá na 2,4 GHz, je daleko, nebo se název liší (velká písmena, mezery)", "network not found: it does not broadcast on 2.4 GHz, it is too far away, or the name differs (capital letters, spaces)"),
      15: tr("špatné heslo", "wrong password"), 202: tr("špatné heslo nebo síť odmítla přihlášení", "wrong password, or the network refused the login"), 204: tr("špatné heslo", "wrong password"), 2: tr("špatné heslo", "wrong password"),
      210: tr("síť používá zabezpečení, které váha neumí (zkuste WPA2)", "the network uses security the scale does not support (try WPA2)") }[r.reason];
    log(`${tr("[Wi-Fi se nepřipojila", "[Wi-Fi did not connect")}: ${why || (r.why ? `${tr("kód", "code")} ${r.reason} ${r.why}` : tr("zkontrolujte název sítě, heslo a registraci MAC adresy", "check the network name, the password and the MAC address registration"))}.]`);
    if (r.reason !== undefined) {
      log(tr("[Sítě, které váha vidí (jen 2,4 GHz):]", "[Networks the scale can see (2.4 GHz only):]"));
      await cmd("scan", /^@scan /, 20000);
    }
  }));

  $("scan").addEventListener("click", () => run($("scan"), async () => {
    log(tr("[Sítě, které váha vidí (jen 2,4 GHz):]", "[Networks the scale can see (2.4 GHz only):]"));
    await cmd("scan", /^(@scan |ERR)/, 20000);
  }));

  $("showpw").addEventListener("change", (e) => {
    ["pass", "eap_pass"].forEach((k) => { $(k).type = e.target.checked ? "text" : "password"; });
  });

  $("upload").addEventListener("click", () => run($("upload"), async () => {
    const r = await cmd("upload", /^(OK server|ERR)/, 60000);
    log(r.startsWith("OK") ? tr("[Data dorazila na server. Váha je vidět na přehledu.]", "[The data reached the server. The scale now shows in My scales.]") : tr("[Odeslání selhalo, viz řádek výše. 401/403 = váha není spárovaná s účtem, vyberte ji nahoře a znovu uložte.]", "[Sending failed, see the line above. 401/403 = the scale is not paired with your account; choose it at the top and save again.]"));
  }));

  // ---------- calibration ----------
  function showLive(r) {
    $("lv-kg").textContent = r.kg == null ? tr("nekalibrováno", "not calibrated") : `${fmt3.format(r.kg)} kg`;
    $("lv-raw").textContent = r.scale_ok ? String(r.raw) : tr("převodník nenalezen", "amplifier not found");
    $("lv-tc").textContent = r.t_cell == null ? "–" : `${fmt1.format(r.t_cell)} °C`;
    $("lv-tb").textContent = r.t_box == null ? "–" : `${fmt1.format(r.t_box)} °C`;
    $("lv-vb").textContent = r.vbat == null ? "–" : `${fmt2.format(r.vbat)} V`;
  }

  function stopLive() {
    clearInterval(liveTimer);
    liveTimer = null;
    $("livebtn").textContent = tr("Živé měření", "Live reading");
    $("livebtn").setAttribute("aria-pressed", "false");
  }
  $("livebtn").addEventListener("click", () => {
    if (liveTimer) return stopLive();
    $("livebtn").textContent = tr("Zastavit měření", "Stop live reading");
    $("livebtn").setAttribute("aria-pressed", "true");
    const tick = async () => {
      if (livePending || !writer) return;
      livePending = true;
      try { await cmd("read", /^@reading /, 10000); } catch {} finally { livePending = false; }
    };
    tick();
    liveTimer = setInterval(tick, 4000);
  });

  $("tare").addEventListener("click", () => run($("tare"), async () => {
    const r = await cmd("tare", OKERR, 20000);
    log(r.startsWith("OK") ? tr("[Tára uložena.]", "[Tare saved.]") : tr("[Tára se nepovedla.]", "[Tare failed.]"));
  }));

  $("cal").addEventListener("click", () => run($("cal"), async () => {
    const kgv = parseFloat(String($("calkg").value).replace(",", "."));
    if (!(kgv > 0)) throw new Error(tr("zadejte hmotnost závaží v kg", "enter the weight in kg"));
    const r = await cmd(`cal ${kgv}`, OKERR, 30000);
    log(r.startsWith("OK") ? tr("[Kalibrace uložena. Zkontrolujte živé měření: sundejte a znovu položte závaží.]", "[Calibration saved. Check the live reading: take the weight off and put it back on.]") : tr("[Kalibrace se nepovedla.]", "[Calibration failed.]"));
  }));

  $("dsfind").addEventListener("click", () => run($("dsfind"), async () => {
    log(tr("[Jsou-li připojené dva teploměry, zahřejte v dlani ten přilepený na tenzometru. Čekám až 60 s…]", "[If two temperature probes are connected, warm the one glued to the load cell in your hand. Waiting up to 60 s…]"));
    await cmd("dsfind", OKERR, 75000);
  }));

  $("run").addEventListener("click", () => run($("run"), async () => {
    await cmd("run", /^OK spoustim/, 5000);
    log(tr("[Váha začala měřit. Po odeslání dat usne, port se odpojí.]", "[The scale has started measuring. After sending the data it goes to sleep and the port disconnects.]"));
  }));

  // ---------- manual console ----------
  function sendManual() {
    const v = $("cmd").value.trim();
    if (!v || !writer) return;
    write(v);
    $("cmd").value = "";
  }
  $("send").addEventListener("click", sendManual);
  $("cmd").addEventListener("keydown", (e) => { if (e.key === "Enter") sendManual(); });

  if ("serial" in navigator) navigator.serial.addEventListener("disconnect", (e) => { if (e.target === port) { log(tr("[USB odpojeno]", "[USB disconnected]")); cleanup(); } });
  setConnected(false);
})();
