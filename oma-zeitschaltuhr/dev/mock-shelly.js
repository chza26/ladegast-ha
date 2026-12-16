#!/usr/bin/env node
// Simuliert einen Shelly (Gen2+/Gen3), um die Seite ohne echtes Gerät zu testen.
// Führt das gebaute zeitschaltuhr.js aus und beantwortet die nötigen RPC-Aufrufe.
// Aufruf: node dev/mock-shelly.js [port]   →  http://localhost:8080/script/1/zeitschaltuhr
"use strict";
const http = require("http");
const fs = require("fs");
const path = require("path");

function createMock() {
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
  const scripts = [
    { id: 1, name: "Zeitschaltuhr", enable: true, running: true },
    { id: 2, name: process.env.PAGE_NAME || "zeitschaltuhr-seite", enable: false, running: false },
  ];
  const endpoints = {};
  const code = fs.readFileSync(path.join(__dirname, "..", "zeitschaltuhr.js"), "utf8");
  new Function("HTTPServer", "Shelly", "print", code)(
    { registerEndpoint: (name, cb) => { endpoints[name] = cb; } },
    { getCurrentScriptId: () => 1 },
    () => {}
  );

  const methods = {
    "Script.List": () => ({ scripts }),
    "Script.GetCode": (p) => {
      if (p.id !== 2) throw { code: 404, message: "not found" };
      const off = p.offset || 0, len = p.len || 1000; // wie echtes Gerät: stückweise
      const data = pageCode.slice(off, off + len);
      return { data, left: pageCode.length - off - data.length };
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
    if (req.method === "GET" && req.url.startsWith("/script/1/")) {
      const cb = endpoints[req.url.slice("/script/1/".length)];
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
  return { server, state };
}

module.exports = { createMock };

if (require.main === module) {
  const port = Number(process.argv[2] || 8080);
  createMock().server.listen(port, () => console.log(`Mock-Shelly: http://localhost:${port}/script/1/zeitschaltuhr`));
}
