/* Zeitschaltuhr: Seite. NICHT starten - wird nur gelesen. */ die("Nicht starten! Dieses Skript enthaelt nur die Seite.");
/*
<!DOCTYPE html>
<html lang="de">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="theme-color" content="#1f2933">
<title>Zeitschaltuhr</title>
<style>
*{box-sizing:border-box;margin:0}
body{font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#f3f4f6;color:#111827;font-size:22px;line-height:1.3;padding:16px;max-width:560px;margin:0 auto}
h1{font-size:28px;text-align:center;margin:4px 0 16px}
.card{background:#fff;border-radius:18px;padding:16px;margin-bottom:16px;box-shadow:0 1px 3px rgba(0,0,0,.12)}
#state{text-align:center;font-size:30px;font-weight:700;padding:22px 12px;border-radius:14px;background:#e5e7eb;color:#374151}
#state.on{background:#fde68a;color:#78350f}
#next{text-align:center;margin-top:10px;color:#4b5563;min-height:1.3em}
.now{display:flex;gap:12px;margin-top:16px}
button{font:inherit;border:0;border-radius:14px;cursor:pointer;touch-action:manipulation;-webkit-tap-highlight-color:transparent}
button:active{transform:scale(.97)}
.now button{flex:1;min-height:80px;font-size:26px;font-weight:700}
#btnOn{background:#16a34a;color:#fff}
#btnOff{background:#374151;color:#fff}
h2{font-size:26px;margin-bottom:12px}
.row{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:10px 0}
.row+.row{border-top:2px solid #f3f4f6}
.lbl{font-weight:600}
.ctl{display:flex;align-items:center;gap:6px;flex-shrink:0}
.ctl button{width:58px;height:58px;font-size:36px;font-weight:700;background:#e5e7eb;color:#111827}
.time{font-size:32px;font-weight:700;min-width:2.9em;text-align:center;font-variant-numeric:tabular-nums}
#msg{text-align:center;padding:14px;border-radius:14px;font-weight:600;min-height:1.3em}
#msg.ok{background:#dcfce7;color:#14532d}
#msg.busy{background:#e0e7ff;color:#1e3a8a}
#msg.err{background:#fee2e2;color:#7f1d1d}
#retry{display:none;width:100%;min-height:64px;margin-top:10px;background:#b91c1c;color:#fff;font-weight:700}
</style>
</head>
<body>
<h1 id="title">Zeitschaltuhr</h1>
<div class="card">
<div id="state">Einen Moment &#8230;</div>
<div id="next"></div>
<div class="now">
<button id="btnOn" type="button">Jetzt AN</button>
<button id="btnOff" type="button">Jetzt AUS</button>
</div>
</div>
<div class="card">
<h2>Morgens</h2>
<div class="row"><span class="lbl">An um</span><span class="ctl"><button type="button" data-k="mOn" data-d="-1">&#8722;</button><span class="time" id="mOn"></span><button type="button" data-k="mOn" data-d="1">+</button></span></div>
<div class="row"><span class="lbl">Aus um</span><span class="ctl"><button type="button" data-k="mOff" data-d="-1">&#8722;</button><span class="time" id="mOff"></span><button type="button" data-k="mOff" data-d="1">+</button></span></div>
</div>
<div class="card">
<h2>Abends</h2>
<div class="row"><span class="lbl">An um</span><span class="ctl"><button type="button" data-k="aOn" data-d="-1">&#8722;</button><span class="time" id="aOn"></span><button type="button" data-k="aOn" data-d="1">+</button></span></div>
<div class="row"><span class="lbl">Aus um</span><span class="ctl"><button type="button" data-k="aOff" data-d="-1">&#8722;</button><span class="time" id="aOff"></span><button type="button" data-k="aOff" data-d="1">+</button></span></div>
</div>
<div id="msg"></div>
<button id="retry" type="button">Nochmal versuchen</button>
<script>
var STEP = 15;
var KEYS = ["mOn", "mOff", "aOn", "aOff"];
var t = { mOn: 390, mOff: 540, aOn: 1020, aOff: 1320 };
var isOn = null;
var name = "Lampe";
var ready = false, dirty = false, saving = false, timer = null;
function $(id) { return document.getElementById(id); }
function pad(n) { return (n < 10 ? "0" : "") + n; }
function fmt(m) { return pad(Math.floor(m / 60)) + ":" + pad(m % 60); }
function rpc(method, params) {
return fetch("/rpc", {
method: "POST",
headers: { "Content-Type": "application/json" },
body: JSON.stringify({ id: 1, method: method, params: params || {} })
}).then(function (r) { return r.json(); }).then(function (j) {
if (j.error) throw new Error(j.error.message || "Fehler");
return j.result;
});
}
function msg(text, cls) {
var m = $("msg");
m.textContent = text;
m.className = cls || "";
$("retry").style.display = cls === "err" ? "block" : "none";
}
function render() {
KEYS.forEach(function (k) { $(k).textContent = fmt(t[k]); });
var s = $("state");
if (isOn === null) { s.textContent = "Steckdose nicht erreichbar"; s.className = ""; }
else { s.textContent = name + " ist " + (isOn ? "AN" : "AUS"); s.className = isOn ? "on" : ""; }
$("next").textContent = isOn === null ? "" : nextText();
}
function nextText() {
var d = new Date(), now = d.getHours() * 60 + d.getMinutes();
var want = isOn ? ["mOff", "aOff"] : ["mOn", "aOn"];
var best = null, tomorrow = false;
want.forEach(function (k) { if (t[k] > now && (best === null || t[k] < best)) best = t[k]; });
if (best === null) { tomorrow = true; want.forEach(function (k) { if (best === null || t[k] < best) best = t[k]; }); }
return "Geht " + (tomorrow ? "morgen" : "heute") + " um " + fmt(best) + " Uhr " + (isOn ? "aus." : "an.");
}
function parseTime(ts) {
var p = String(ts || "").trim().split(/\s+/);
if (p.length < 3) return null;
var mm = parseInt(p[1], 10), hh = parseInt(p[2], 10);
if (!/^\d+$/.test(p[1]) || !/^\d+$/.test(p[2]) || hh > 23 || mm > 59) return null;
return hh * 60 + mm;
}
function switchCall(job) {
var c = job.calls || [];
if (c.length !== 1 || !/^switch\.set$/i.test(c[0].method || "")) return null;
var p = c[0].params || {};
if ((p.id || 0) !== 0 || typeof p.on !== "boolean") return null;
return p.on;
}
function ours(job) {
var c = job.calls || [];
return c.length > 0 && c.every(function (x) {
return /^switch\./i.test(x.method || "") && ((x.params && x.params.id) || 0) === 0;
});
}
function loadStatus() {
return rpc("Switch.GetStatus", { id: 0 }).then(function (s) { isOn = !!s.output; render(); },
function () { isOn = null; render(); });
}
function loadAll() {
rpc("Switch.GetConfig", { id: 0 }).then(function (c) {
if (c && c.name) { name = c.name; $("title").textContent = c.name; document.title = c.name; }
}).catch(function () {});
return rpc("Schedule.List").then(function (res) {
var ons = [], offs = [];
(res.jobs || []).forEach(function (j) {
if (j.enable === false) return;
var on = switchCall(j), m = parseTime(j.timespec);
if (on === null || m === null) return;
(on ? ons : offs).push(m);
});
ons.sort(function (a, b) { return a - b; });
offs.sort(function (a, b) { return a - b; });
if (ons.length > 0) t.mOn = ons[0];
if (ons.length > 1) t.aOn = ons[1];
if (offs.length > 0) t.mOff = offs[0];
if (offs.length > 1) t.aOff = offs[1];
ready = true;
msg("", "");
render();
}, function () {
msg("Steckdose nicht erreichbar. Ist das Handy im WLAN?", "err");
render();
});
}
function job(m, on) {
return {
enable: true,
timespec: "0 " + (m % 60) + " " + Math.floor(m / 60) + " * * *",
calls: [{ method: "Switch.Set", params: { id: 0, on: on } }]
};
}
function save() {
clearTimeout(timer); timer = null;
if (!dirty) return;
if (saving) { timer = setTimeout(save, 300); return; }
dirty = false; saving = true;
msg("Wird gespeichert \u2026", "busy");
var want = [job(t.mOn, true), job(t.mOff, false), job(t.aOn, true), job(t.aOff, false)];
rpc("Schedule.List").then(function (res) {
var old = (res.jobs || []).filter(ours);
return old.reduce(function (p, j) {
return p.then(function () { return rpc("Schedule.Delete", { id: j.id }); });
}, Promise.resolve());
}).then(function () {
return want.reduce(function (p, j) {
return p.then(function () { return rpc("Schedule.Create", j); });
}, Promise.resolve());
}).then(function () {
saving = false;
if (dirty) { save(); return; }
msg("\u2713 Gespeichert", "ok");
}, function () {
saving = false; dirty = true;
msg("Konnte nicht speichern.", "err");
});
}
function change(k, d) {
if (!ready) return;
t[k] = (t[k] + d * STEP + 1440) % 1440;
render();
dirty = true;
msg("Wird gespeichert \u2026", "busy");
clearTimeout(timer);
timer = setTimeout(save, 1200);
}
function setNow(on) {
rpc("Switch.Set", { id: 0, on: on }).then(loadStatus, function () {
msg("Steckdose nicht erreichbar. Ist das Handy im WLAN?", "err");
});
}
document.querySelectorAll("button[data-k]").forEach(function (b) {
b.addEventListener("click", function () { change(b.getAttribute("data-k"), parseInt(b.getAttribute("data-d"), 10)); });
});
$("btnOn").addEventListener("click", function () { setNow(true); });
$("btnOff").addEventListener("click", function () { setNow(false); });
$("retry").addEventListener("click", function () {
if (!ready) { loadAll(); loadStatus(); } else { dirty = true; save(); }
});
document.addEventListener("visibilitychange", function () {
if (document.visibilityState === "hidden") save();
else { loadStatus(); if (!ready) loadAll(); }
});
render();
loadAll();
loadStatus();
setInterval(loadStatus, 5000);
</script>
</body>
</html>
*/
