#!/usr/bin/env node
// Baut aus src/page.html das Shelly-Skript oma-zeitschaltuhr.js.
// Aufruf: node build.js
"use strict";
const fs = require("fs");
const path = require("path");

const src = fs.readFileSync(path.join(__dirname, "src", "page.html"), "utf8");

// Nicht-ASCII-Zeichen (Umlaute usw.) maskieren, damit das Skript reines ASCII
// ist: im HTML als &#...; und im <script>-Teil als \uXXXX.
function htmlEscape(s) {
  return s.replace(/[^\x00-\x7f]/gu, (c) => "&#" + c.codePointAt(0) + ";");
}
function jsEscape(s) {
  return s.replace(/[^\x00-\x7f]/g, (c) => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0"));
}
let html = src.replace(/(<script>)([\s\S]*?)(<\/script>)|([\s\S]+?)(?=<script>|$)/g,
  (m, open, js, close, rest) => (open ? open + jsEscape(js) + close : htmlEscape(rest)));

// Platz sparen: Einrückung und Leerzeilen entfernen.
html = html.split("\n").map((l) => l.trim()).filter(Boolean).join("\n");

if (/[^\x00-\x7f]/.test(html)) throw new Error("Seite enthält noch Nicht-ASCII-Zeichen");

const script = `// Oma-Zeitschaltuhr für Shelly Plug S Gen3 (und andere Shelly Gen2+/Gen3 mit Schalter 0)
// Erzeugt mit build.js aus src/page.html – nicht von Hand bearbeiten.
//
// Die Seite ist danach erreichbar unter:  http://<IP-des-Plugs>/script/<Skript-Nr>/oma

var PAGE = ${JSON.stringify(html)};

HTTPServer.registerEndpoint("oma", function (request, response) {
  response.code = 200;
  response.headers = [
    ["Content-Type", "text/html; charset=utf-8"],
    ["Cache-Control", "no-cache"]
  ];
  response.body = PAGE;
  response.send();
});

print("Oma-Zeitschaltuhr bereit: /script/" + Shelly.getCurrentScriptId() + "/oma");
`.replace("für", "fuer").replace("–", "-");

if (/[^\x00-\x7f]/.test(script)) throw new Error("Skript enthält Nicht-ASCII-Zeichen");

const out = path.join(__dirname, "oma-zeitschaltuhr.js");
fs.writeFileSync(out, script);
console.log(`${path.relative(process.cwd(), out)}: ${script.length} Bytes (Seite: ${html.length} Bytes)`);
