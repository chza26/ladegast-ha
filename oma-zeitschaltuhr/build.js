#!/usr/bin/env node
// Baut die zwei Dateien für den Shelly (Anleitung: README.md):
//   zeitschaltuhr.js       – kleines laufendes Skript, liefert /script/<Nr>/zeitschaltuhr aus
//   zeitschaltuhr-seite.js – die Seite; wird als zweites Skript nur gespeichert, nie gestartet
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
// Die Seite steckt in einem JS-Kommentar. Die erste Zeile beendet das Skript sofort
// (die), falls es doch gestartet wird - so wird der Rest nie ausgeführt.
const pageScript = '/* Zeitschaltuhr: Seite. NICHT starten - wird nur gelesen. */ die("Nicht starten! Dieses Skript enthaelt nur die Seite.");\n/*\n' + html + "*/\n";

// Lader: klein halten, der Plug hat wenig Skript-Speicher. Er
//  - liest die eigene Skript-Nummer aus der Adresse (/script/<Nr>/zeitschaltuhr),
//  - sucht unter den ANDEREN Skripten das mit "Zeitschaltuhr: Seite" am Anfang (Name egal),
//  - lädt es stückweise per Script.GetCode und zeigt es an.
// Der Shelly wertet in Zeichenketten keine Escape-Folgen (\n, \") aus: deshalb eine Zeile
// ohne Backslash und ohne doppelte Anführungszeichen.
const loader = [
  "<!DOCTYPE html><meta charset=utf-8><meta name=viewport content='width=device-width,initial-scale=1'>",
  "<title>Zeitschaltuhr</title><body style='font:24px sans-serif;text-align:center;padding:40px 16px'>",
  "<p id=m>Einen Moment ...</p><script>",
  "var me=location.pathname.split('/')[2],m=document.getElementById('m'),c='';",
  "function g(u){return fetch('/rpc/'+u,{cache:'no-store'}).then(function(r){return r.json()}).then(function(j){if(j.code&&j.message)throw j.message;return j})}",
  "function f(t){m.innerHTML=t+'<br><br><button style=font-size:24px onclick=location.reload()>Nochmal versuchen</button>'}",
  "function k(l,i){if(i>=l.length)throw 'nopage';return g('Script.GetCode?id='+l[i].id+'&len=80').then(function(d){return d.data.indexOf('Zeitschaltuhr: Seite')>0?n(l[i].id,0):k(l,i+1)})}",
  "function n(id,o){return g('Script.GetCode?id='+id+'&offset='+o+'&len=2048').then(function(d){c+=d.data;if(d.left>0&&d.data.length)return n(id,o+d.data.length);",
  "c=c.slice(c.indexOf('<!DOCTYPE'),c.lastIndexOf('*/'));document.open();document.write(c);document.close()})}",
  "g('Script.List').then(function(r){return k(r.scripts.filter(function(x){return x.id!=me}),0)}).catch(function(e){",
  "f(e=='nopage'?'Die Seite fehlt noch auf der Steckdose: zweites Skript mit zeitschaltuhr-seite.js anlegen.':'Steckdose nicht erreichbar. Ist das Handy im WLAN?<br><small>'+e+'</small>')})",
  "</script>",
].join("");
if (/[^\x20-\x7e]|[\\"]/.test(loader)) throw new Error('Lader darf nur ASCII ohne Backslash und ohne " enthalten');

// Laufendes Skript: ohne Kommentare, damit es möglichst wenig Speicher braucht.
const script = `HTTPServer.registerEndpoint("zeitschaltuhr",function(q,r){r.code=200;r.headers=[["Content-Type","text/html"]];r.body="${loader}";r.send()});
`;

fs.writeFileSync(path.join(__dirname, "zeitschaltuhr.js"), script);
fs.writeFileSync(path.join(__dirname, "zeitschaltuhr-seite.js"), pageScript);
console.log(`zeitschaltuhr.js:        ${script.length} Bytes (laeuft)`);
console.log(`zeitschaltuhr-seite.js:  ${pageScript.length} Bytes (nur gespeichert)`);
