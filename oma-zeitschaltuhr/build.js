#!/usr/bin/env node
// Baut die zwei Dateien für den Shelly:
//   zeitschaltuhr-seite.js – die eigentliche Seite (als JS-Kommentar). Wird als zweites Skript "zeitschaltuhr-seite"
//                           auf dem Plug gespeichert, aber NIE gestartet (liegt nur im
//                           Flash, braucht keinen Skript-Arbeitsspeicher).
//   zeitschaltuhr.js      – winziges laufendes Skript. Liefert unter /script/<Nr>/zeitschaltuhr
//                           einen kleinen Lader aus, der die Seite per Script.GetCode
//                           im Browser nachlädt.
// Aufruf: node build.js
"use strict";
const fs = require("fs");
const path = require("path");

const src = fs.readFileSync(path.join(__dirname, "src", "page.html"), "utf8");

// Nicht-ASCII-Zeichen (Umlaute usw.) maskieren, damit alles reines ASCII ist
// (Script.GetCode zählt Bytes): im HTML als &#...; und im <script>-Teil als \uXXXX.
function htmlEscape(s) {
  return s.replace(/[^\x00-\x7f]/gu, (c) => "&#" + c.codePointAt(0) + ";");
}
function jsEscape(s) {
  return s.replace(/[^\x00-\x7f]/g, (c) => "\\u" + c.charCodeAt(0).toString(16).padStart(4, "0"));
}
let html = src.replace(/(<script>)([\s\S]*?)(<\/script>)|([\s\S]+?)(?=<script>|$)/g,
  (m, open, js, close, rest) => (open ? open + jsEscape(js) + close : htmlEscape(rest)));
// Platz sparen: Einrückung und Leerzeilen entfernen.
html = html.split("\n").map((l) => l.trim()).filter(Boolean).join("\n") + "\n";
if (/[^\x00-\x7f]/.test(html)) throw new Error("Seite enthält noch Nicht-ASCII-Zeichen");
if (html.includes("*/")) throw new Error("Seite darf kein */ enthalten");

// Die Seite steckt in einem JS-Kommentar: So ist das Skript "zeitschaltuhr-seite" gültiges
// JavaScript und tut nichts, falls der Plug es doch einmal startet.
const pageScript = "/* Zeitschaltuhr: Seite. Dieses Skript NICHT starten - es wird nur gelesen. */\n/*\n" + html + "*/\n";

// Lader: sucht das Skript "zeitschaltuhr-seite", liest dessen Inhalt stückweise und zeigt ihn an.
// Wichtig: Der Shelly wertet in Zeichenketten keine Escape-Folgen (\n, \") aus. Der Lader
// ist deshalb eine einzige Zeile ohne Backslash und ohne doppelte Anführungszeichen.
const loader = [
  "<!DOCTYPE html><html lang='de'><head><meta charset='utf-8'>",
  "<meta name='viewport' content='width=device-width,initial-scale=1'>",
  "<meta name='mobile-web-app-capable' content='yes'><meta name='apple-mobile-web-app-capable' content='yes'>",
  "<title>Zeitschaltuhr</title></head>",
  "<body style='font:24px system-ui,sans-serif;text-align:center;padding:40px 16px'>",
  "<p id='m'>Einen Moment ...</p><p id='s' style='font-size:16px;color:#888'></p><script>",
  // @@ME@@ wird beim Ausliefern durch die Nummer des laufenden Skripts ersetzt.
  "var me=Number('@@ME@@'),done=0;function st(t){document.getElementById('s').textContent=t}",
  "function get(u){return fetch(u,{cache:'no-store'}).then(function(r){if(!r.ok)throw{message:'HTTP '+r.status+' bei '+u};return r.json()}).then(function(j){if(j&&j.code&&j.message)throw j;return j})}",
  "function fail(e,t){if(done)return;done=1;var m=document.getElementById('m');m.textContent=t||'Steckdose nicht erreichbar. Ist das Handy im WLAN?';",
  "st(e&&e.message||String(e));",
  "var b=document.createElement('button');b.textContent='Nochmal versuchen';b.style.cssText='display:block;margin:24px auto;font:inherit;padding:16px 24px;border:0;border-radius:12px;background:#b91c1c;color:#fff';",
  "b.onclick=function(){location.reload()};m.appendChild(b)}",
  "window.onerror=function(m){fail({message:m})};window.onunhandledrejection=function(e){fail(e.reason)};",
  "setTimeout(function(){fail({message:'Zeitueberschreitung: '+document.getElementById('s').textContent})},15000);",
  // Seite am Inhalt erkennen (Name egal), nie das eigene Skript.
  "function isPage(d){return d.indexOf('<!DOCTYPE')==0||(d.indexOf('/*')==0&&d.indexOf('Zeitschaltuhr: Seite')>0)}",
  "function code(id,o,n){return get('/rpc/Script.GetCode?id='+id+'&offset='+o+'&len='+n).then(function(g){if(typeof g.data!='string')throw{message:'Unerwartete Antwort von Script.GetCode'};return g})}",
  "function find(l,i){if(i>=l.length)throw{nopage:1,message:'Es fehlt ein zweites Skript mit dem Inhalt von zeitschaltuhr-seite.js'};",
  "st('Suche Seite ... Skript '+l[i].id);return code(l[i].id,0,80).then(function(g){return isPage(g.data)?l[i].id:find(l,i+1)})}",
  "function more(id,o,c){st('Lade Seite ... '+o+' Zeichen');return code(id,o,2048).then(function(g){c+=g.data;return g.left>0&&g.data.length?more(id,o+g.data.length,c):c})}",
  "function load(){st('Suche Seite ...');get('/rpc/Script.List').then(function(r){",
  "var l=(r.scripts||[]).filter(function(x){return x.id!=me});return find(l,0)}).then(function(id){return more(id,0,'')})",
  ".then(function(c){if(done)return;var a=c.indexOf('<!DOCTYPE'),b=c.lastIndexOf('*/');if(a<0)throw{message:'Skript-Inhalt ist keine Seite'};",
  "done=1;c=c.slice(a,b>a?b:c.length);document.open();document.write(c);document.close()})",
  ".catch(function(e){fail(e,e&&e.nopage?'Die Seite fehlt noch auf der Steckdose.':'')})}",
  "load()</script></body></html>",
].join("");
if (/[^\x20-\x7e]|[\\"]/.test(loader)) throw new Error("Lader darf nur ASCII ohne Backslash und ohne \" enthalten");

const script = `// Zeitschaltuhr fuer Shelly Plug S Gen3 - laufendes Skript (Name egal, z.B. "Zeitschaltuhr")
// Erzeugt mit build.js - nicht von Hand bearbeiten.
// Die Seite selbst liegt in einem zweiten Skript (Inhalt: zeitschaltuhr-seite.js, Name egal).
// Aufruf auf dem Handy:  http://<IP-des-Plugs>/script/<Nr-dieses-Skripts>/zeitschaltuhr

HTTPServer.registerEndpoint("zeitschaltuhr", function (request, response) {
  response.code = 200;
  response.headers = [["Content-Type", "text/html; charset=utf-8"], ["Cache-Control", "no-cache"]];
  response.body = "${loader.replace("@@ME@@", '" + Shelly.getCurrentScriptId() + "')}";
  response.send();
});

print("Zeitschaltuhr bereit: /script/" + Shelly.getCurrentScriptId() + "/zeitschaltuhr");
`;

fs.writeFileSync(path.join(__dirname, "zeitschaltuhr.js"), script);
fs.writeFileSync(path.join(__dirname, "zeitschaltuhr-seite.js"), pageScript);
console.log(`zeitschaltuhr.js:        ${script.length} Bytes (laeuft)`);
console.log(`zeitschaltuhr-seite.js:  ${pageScript.length} Bytes (nur gespeichert)`);
