#!/usr/bin/env node
// Klickt die Seite gegen den Mock-Shelly durch. Braucht Playwright (Chromium).
// Aufruf: node dev/test.js [screenshot.png]
"use strict";
const assert = require("assert");
const { chromium } = require("playwright");
const { createMock } = require("./mock-shelly");

(async () => {
  const { server, state } = createMock();
  await new Promise((r) => server.listen(0, r));
  const url = `http://localhost:${server.address().port}/script/1/zeitschaltuhr`;
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 });
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));

  const times = () => page.$$eval(".time", (els) => els.map((e) => e.textContent));
  const ourJobs = () => state.jobs.map((j) => `${j.timespec}|${j.calls[0].params.on}`).sort();

  await page.goto(url);
  await page.waitForSelector("#title"); // Lader hat die Seite nachgeladen
  await page.waitForFunction(() => document.getElementById("title").textContent === "Stehlampe");
  // Zeiten aus der Shelly-App werden übernommen, fehlende mit Standardwerten
  await page.waitForFunction(() => document.getElementById("mOn").textContent === "07:00");
  assert.deepStrictEqual(await times(), ["07:00", "21:30", "17:00", "22:00"]);
  assert.match(await page.textContent("#state"), /Stehlampe ist AUS/);
  assert.match(await page.textContent("#next"), /Geht (heute|morgen) um \d\d:\d\d Uhr an\./);

  // Jetzt AN
  await page.click("#btnOn");
  await page.waitForFunction(() => /ist AN/.test(document.getElementById("state").textContent));
  assert.strictEqual(state.output, true);
  assert.match(await page.textContent("#next"), /Uhr aus\./);

  // Zeiten ändern: Morgens aus 21:30 → 09:00 ist mühsam, also: morgens aus -  (21:15),
  // abends an +2 (17:30), abends aus wraps nicht. Mehrfach schnell tippen → ein Speichervorgang.
  await page.click('button[data-k="mOff"][data-d="-1"]');
  await page.click('button[data-k="aOn"][data-d="1"]');
  await page.click('button[data-k="aOn"][data-d="1"]');
  assert.match(await page.textContent("#msg"), /Wird gespeichert/);
  await page.waitForFunction(() => /Gespeichert/.test(document.getElementById("msg").textContent));
  assert.deepStrictEqual(await times(), ["07:00", "21:15", "17:30", "22:00"]);
  assert.deepStrictEqual(ourJobs(), [
    "0 0 22 * * *|false", "0 0 7 * * *|true", "0 15 21 * * *|false", "0 30 17 * * *|true",
  ]);
  assert.strictEqual(state.jobs.length, 4, "alte App-Zeitpläne müssen ersetzt sein");

  // Mitternacht-Übergang
  await page.click('button[data-k="mOn"][data-d="-1"]'); // 06:45
  for (let i = 0; i < 4; i++) await page.click('button[data-k="aOff"][data-d="1"]'); // 23:00
  for (let i = 0; i < 4; i++) await page.click('button[data-k="aOff"][data-d="1"]'); // 00:00
  await page.waitForFunction(() => /Gespeichert/.test(document.getElementById("msg").textContent));
  assert.deepStrictEqual(await times(), ["06:45", "21:15", "17:30", "00:00"]);
  assert.ok(ourJobs().includes("0 0 0 * * *|false"));

  // Fehler beim Speichern → Hinweis + "Nochmal versuchen"
  state.failNext = 1;
  await page.click('button[data-k="aOff"][data-d="-1"]'); // 23:45
  await page.waitForFunction(() => /Konnte nicht speichern/.test(document.getElementById("msg").textContent));
  assert.ok(await page.isVisible("#retry"));
  await page.click("#retry");
  await page.waitForFunction(() => /Gespeichert/.test(document.getElementById("msg").textContent));
  assert.ok(ourJobs().includes("0 45 23 * * *|false"));
  assert.strictEqual(state.jobs.length, 4);

  // Neu laden zeigt die gespeicherten Zeiten
  await page.reload();
  await page.waitForSelector("#title");
  await page.waitForFunction(() => document.getElementById("mOn").textContent === "06:45");
  assert.deepStrictEqual(await times(), ["06:45", "21:15", "17:30", "23:45"]);
  await page.waitForFunction(() => /ist AN/.test(document.getElementById("state").textContent));

  // Sonderfälle beim Einrichten: Lader darf sich nie selbst laden und muss verständlich melden
  const fs = require("fs"), path = require("path");
  const loaderCode = fs.readFileSync(path.join(__dirname, "..", "zeitschaltuhr.js"), "utf8");
  const pageCode = fs.readFileSync(path.join(__dirname, "..", "zeitschaltuhr-seite.js"), "utf8");
  const cases = [
    ["nur Lader, falsch benannt", [{ name: "zeitschaltuhr-seite", code: loaderCode, running: true }], "Die Seite fehlt noch"],
    ["Seite zuerst, beliebige Namen", [{ name: "abc", code: pageCode, running: true }, { name: "xyz", code: loaderCode, running: true }], null],
    ["fremdes Skript davor", [{ name: "x", code: "print(1)" }, { name: "oma", code: loaderCode, running: true }, { name: "oma-seite", code: pageCode }], null],
  ];
  for (const [label, scripts, expectMsg] of cases) {
    const m = createMock({ scripts });
    await new Promise((r) => m.server.listen(0, r));
    const p2 = await browser.newPage();
    await p2.goto(`http://localhost:${m.server.address().port}/script/${m.meId}/zeitschaltuhr`);
    if (expectMsg) {
      await p2.waitForSelector(`text=${expectMsg}`, { timeout: 5000 });
      assert.ok(await p2.isVisible("text=Nochmal versuchen"), label);
    } else {
      await p2.waitForSelector("#btnOn", { timeout: 5000 });
    }
    console.log("ok:", label);
    await p2.close();
    m.server.close();
  }

  // Einrichtung per einrichten.js: leerer Shelly (mit fremdem Skript) → alles angelegt;
  // zweiter Lauf aktualisiert nur.
  {
    const m = createMock({ scripts: [{ name: "fremd", code: "print(1)", running: true }] });
    await new Promise((r) => m.server.listen(0, r));
    const base = `http://localhost:${m.server.address().port}`;
    const p3 = await browser.newPage();
    const logs = [];
    p3.on("console", (x) => logs.push(x.text()));
    await p3.route("https://raw.githubusercontent.com/**", (route) => {
      const f = route.request().url().split("/").pop();
      route.fulfill({ body: fs.readFileSync(path.join(__dirname, "..", f), "utf8"), headers: { "access-control-allow-origin": "*" } });
    });
    await p3.goto(base + "/rpc/Script.List");
    const snippet = fs.readFileSync(path.join(__dirname, "..", "einrichten.js"), "utf8");
    for (let run = 0; run < 2; run++) {
      logs.length = 0;
      await p3.evaluate(snippet);
      await p3.waitForFunction(() => true);
      for (let i = 0; i < 50 && !logs.some((l) => /FERTIG|FEHLER/.test(l)); i++) await p3.waitForTimeout(100);
      const done = logs.find((l) => /FERTIG|FEHLER/.test(l)) || "";
      assert.match(done, /FERTIG.*\/script\/3\/zeitschaltuhr/, logs.join(" | "));
    }
    assert.deepStrictEqual(m.scripts.map((x) => [x.id, x.name, x.enable, x.running]),
      [[1, "fremd", true, true], [2, "Zeitschaltuhr-Seite", false, false], [3, "Zeitschaltuhr", true, true]]);
    await p3.goto(base + "/script/3/zeitschaltuhr");
    await p3.waitForSelector("#btnOn", { timeout: 5000 });
    console.log("ok: einrichten.js (neu + Aktualisierung)");
    await p3.close();
    m.server.close();
  }

  if (process.argv[2]) await page.screenshot({ path: process.argv[2], fullPage: true });
  assert.deepStrictEqual(errors, []);
  await browser.close();
  server.close();
  console.log("Alle Tests bestanden.");
})().catch((e) => { console.error(e); process.exit(1); });
