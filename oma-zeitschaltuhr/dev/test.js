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

  // Fehlt das Seiten-Skript, zeigt der Lader einen verständlichen Hinweis
  const p2 = await browser.newPage();
  const { server: s2 } = createMock();
  await new Promise((r) => s2.listen(0, r));
  await p2.route("**/rpc", async (route) => {
    const body = JSON.parse(route.request().postData());
    if (body.method === "Script.List") return route.fulfill({ json: { id: 1, result: { scripts: [] } } });
    return route.continue();
  });
  await p2.goto(`http://localhost:${s2.address().port}/script/1/zeitschaltuhr`);
  await p2.waitForSelector("text=Skript zeitschaltuhr-seite fehlt");
  assert.ok(await p2.isVisible("text=Nochmal versuchen"));
  s2.close();

  if (process.argv[2]) await page.screenshot({ path: process.argv[2], fullPage: true });
  assert.deepStrictEqual(errors, []);
  await browser.close();
  server.close();
  console.log("Alle Tests bestanden.");
})().catch((e) => { console.error(e); process.exit(1); });
