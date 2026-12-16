// Richtet die Zeitschaltuhr auf einem Shelly (Gen2+/Gen3) komplett ein – oder aktualisiert sie.
// Anwendung: Shelly-Oberfläche im Browser öffnen (http://<IP>), F12 → Console,
// diesen ganzen Text einfügen, Enter. Siehe ANLEITUNG.md.
(async () => {
  const QUELLE = "https://raw.githubusercontent.com/chza26/ladegast-ha/claude/great-ramanujan-s238r1/oma-zeitschaltuhr/";
  const log = (t) => console.log("%c" + t, "font-size:14px");
  const rpc = async (method, params) => {
    const r = await (await fetch("/rpc", { method: "POST", body: JSON.stringify({ id: 1, method, params }) })).json();
    if (r.error) throw new Error(method + ": " + r.error.message);
    return r.result;
  };
  const laden = async (datei) => {
    const t = await (await fetch(QUELLE + datei, { cache: "no-store" })).text();
    if (t.length < 500) throw new Error("Download von " + datei + " fehlgeschlagen");
    return t;
  };
  const skript = async (name, code, starten) => {
    const vorhanden = (await rpc("Script.List", {})).scripts.find((s) => s.name === name);
    const id = vorhanden ? vorhanden.id : (await rpc("Script.Create", { name })).id;
    if (vorhanden && vorhanden.running) await rpc("Script.Stop", { id });
    for (let i = 0; i < code.length; i += 1024) {
      await rpc("Script.PutCode", { id, code: code.slice(i, i + 1024), append: i > 0 });
    }
    const pruef = await rpc("Script.GetCode", { id, len: 40 });
    if (pruef.data !== code.slice(0, 40) || pruef.left !== code.length - 40) throw new Error("Skript " + name + " unvollständig gespeichert");
    await rpc("Script.SetConfig", { id, config: { enable: starten } });
    if (starten) await rpc("Script.Start", { id });
    log((vorhanden ? "Aktualisiert: " : "Angelegt: ") + name + " (Nr. " + id + ")");
    return id;
  };
  try {
    log("Lade Dateien ...");
    const lader = await laden("zeitschaltuhr.js");
    const seite = await laden("zeitschaltuhr-seite.js");
    await skript("Zeitschaltuhr-Seite", seite, false); // nur gespeichert, nie gestartet
    const id = await skript("Zeitschaltuhr", lader, true);
    log("FERTIG! Adresse für das Handy:  " + location.origin + "/script/" + id + "/zeitschaltuhr");
  } catch (e) {
    console.error("FEHLER: " + e.message);
  }
})();
