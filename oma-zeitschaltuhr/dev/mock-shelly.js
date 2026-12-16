#!/usr/bin/env node
// Simuliert einen Shelly (Gen2+/Gen3), um die Seite ohne echtes Gerät zu testen.
// Führt das gebaute zeitschaltuhr.js aus und beantwortet die nötigen RPC-Aufrufe.
// Aufruf: node dev/mock-shelly.js [port]   →  http://localhost:8080/script/1/zeitschaltuhr
"use strict";
const http = require("http");
const fs = require("fs");
const path = require("path");

function createMock(opts = {}) {
  const state = {
    output: false,
    name: "Stehlampe",
    nextId: 3,
    // So legt die Shelly-App typischerweise Zeitpläne an:
    jobs: [
      { id: 1, enable: true, timespec: "0 0 7 * * SUN,MON,TUE,WED,THU,FRI,SAT", calls: [{ method: "Switch.Set", params: { id: 0, on: true } }] },
      { id: 2, enable: true, timespec: "0 30 21 * * SUN,MON,TUE,WED,THU,FRI,SAT", calls: [{ method: "Switch.Set", params: { id: 0, on: false } }] },
    ],
    failNext: 0,
  };
  const pageCode = fs.readFileSync(path.join(__dirname, "..", "zeitschaltuhr-seite.js"), "utf8");
  const loaderCode = fs.readFileSync(path.join(__dirname, "..", "zeitschaltuhr.js"), "utf8");
  // Standard: wie vorgesehen zwei Skripte. opts.scripts überschreibt (Name, Inhalt).
  const scripts = (opts.scripts || [
    { name: "Zeitschaltuhr", code: loaderCode, running: true },
    { name: "zeitschaltuhr-seite", code: pageCode, running: false },
  ]).map((x, i) => ({ id: i + 1, enable: !!x.running, running: !!x.running, name: x.name, code: x.code }));
  const endpoints = {};
  let meId = (scripts.find((x) => x.code === loaderCode && x.running) || { id: 1 }).id;
  const runLoader = (code) => new Function("HTTPServer", "Shelly", "print", code)(
    { registerEndpoint: (name, cb) => { endpoints[name] = cb; } },
    { getCurrentScriptId: () => meId },
    () => {}
  );
  if (scripts.some((x) => x.running && x.code === loaderCode)) runLoader(loaderCode);

  const methods = {
    "Script.List": () => ({ scripts: scripts.map(({ code, ...x }) => x) }),
    "Script.Create": (p) => {
      const id = scripts.reduce((m, x) => Math.max(m, x.id), 0) + 1;
      scripts.push({ id, name: p.name, enable: false, running: false, code: "" });
      return { id };
    },
    "Script.Stop": (p) => { const sc = scripts.find((x) => x.id === p.id); sc.running = false; return { was_running: true }; },
    "Script.Start": (p) => {
      const sc = scripts.find((x) => x.id === p.id); sc.running = true;
      if (sc.code.includes("registerEndpoint")) { meId = sc.id; runLoader(sc.code); }
      return { was_running: false };
    },
    "Script.SetConfig": (p) => { scripts.find((x) => x.id === p.id).enable = !!p.config.enable; return { restart_required: false }; },
    "Script.PutCode": (p) => {
      const sc = scripts.find((x) => x.id === p.id);
      if (!sc) throw { code: -105, message: `Argument 'id', value ${p.id} not found!` };
      if (sc.running) throw { code: -103, message: "Script is running" };
      sc.code = (p.append ? sc.code : "") + p.code;
      return { len: sc.code.length };
    },
    "Script.GetCode": (p) => {
      const sc = scripts.find((x) => x.id === p.id);
      if (!sc) throw { code: -105, message: `Argument 'id', value ${p.id} not found!` };
      const off = p.offset || 0, len = p.len || 1000; // wie echtes Gerät: stückweise
      const data = sc.code.slice(off, off + len);
      return { data, left: sc.code.length - off - data.length };
    },
    "Switch.GetStatus": () => ({ id: 0, output: state.output }),
    "Switch.GetConfig": () => ({ id: 0, name: state.name }),
    "Switch.Set": (p) => { state.output = !!p.on; return { was_on: !state.output }; },
    "Schedule.List": () => ({ jobs: JSON.parse(JSON.stringify(state.jobs)), rev: 1 }),
    "Schedule.Create": (p) => { const id = state.nextId++; state.jobs.push({ id, ...p }); return { id, rev: 1 }; },
    "Schedule.Delete": (p) => {
      const i = state.jobs.findIndex((j) => j.id === p.id);
      if (i < 0) throw { code: 404, message: "not found" };
      state.jobs.splice(i, 1);
      return { rev: 1 };
    },
  };

  const server = http.createServer((req, res) => {
    if (req.method === "GET" && req.url.startsWith(`/script/${meId}/`)) {
      const cb = endpoints[req.url.slice(`/script/${meId}/`.length)];
      if (!cb) { res.writeHead(404); return res.end(); }
      const r = { code: 200, headers: [], body: "", send() {
        res.writeHead(this.code, Object.fromEntries(this.headers));
        res.end(this.body);
      } };
      return cb({ method: "GET", query: "" }, r);
    }
    if (req.method === "GET" && req.url.startsWith("/rpc/")) {
      // GET /rpc/Methode?param=wert  (Werte als JSON, sonst Text) – wie beim echten Gerät
      const u = new URL(req.url, "http://x");
      const params = {};
      for (const [k, v] of u.searchParams) { try { params[k] = JSON.parse(v); } catch { params[k] = v; } }
      let out;
      try {
        if (!methods[u.pathname.slice(5)]) throw { code: 404, message: "No handler" };
        out = methods[u.pathname.slice(5)](params);
      } catch (e) { out = { code: e.code, message: e.message }; }
      res.writeHead(200, { "Content-Type": "application/json" });
      return res.end(JSON.stringify(out));
    }
    if (req.method === "POST" && req.url === "/rpc") {
      let body = "";
      req.on("data", (c) => (body += c));
      req.on("end", () => {
        const msg = JSON.parse(body);
        let out;
        try {
          if (state.failNext > 0) { state.failNext--; throw { code: -1, message: "simulierter Fehler" }; }
          if (!methods[msg.method]) throw { code: 404, message: "No handler for " + msg.method };
          out = { id: msg.id, src: "mock", result: methods[msg.method](msg.params || {}) };
        } catch (e) {
          out = { id: msg.id, src: "mock", error: { code: e.code, message: e.message } };
        }
        res.writeHead(200, { "Content-Type": "application/json" });
        res.end(JSON.stringify(out));
      });
      return;
    }
    res.writeHead(404);
    res.end();
  });
  return { server, state, get meId() { return meId; }, scripts };
}

module.exports = { createMock };

if (require.main === module) {
  const port = Number(process.argv[2] || 8080);
  createMock().server.listen(port, () => console.log(`Mock-Shelly: http://localhost:${port}/script/1/zeitschaltuhr`));
}
