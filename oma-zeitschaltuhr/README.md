# Zeitschaltuhr für Oma

Eine ganz einfache Handy-Seite für einen **Shelly** (Gen2/Gen3, z. B. Plug S Gen3):
Sie zeigt, ob die Steckdose an ist, hat große Knöpfe für **Jetzt AN / Jetzt AUS**
und je eine Ein- und Ausschaltzeit für **morgens** und **abends** (jeden Tag gleich).

<img src="screenshot.png" width="300" alt="Ansicht auf dem Handy">

- Die Seite wird **vom Shelly selbst** ausgeliefert – kein Home Assistant, kein
  Raspberry Pi, keine Cloud. Läuft im WLAN, in dem der Shelly hängt.
- Die Zeiten werden als normaler Shelly-Zeitplan gespeichert: Der Shelly schaltet
  selbstständig, auch wenn das Handy aus ist.
- Gespeichert wird automatisch kurz nach dem letzten Tippen auf + oder −
  (15-Minuten-Schritte). Kein Speichern-Knopf, den man vergessen kann.

**Einrichten:** siehe [ANLEITUNG.md](ANLEITUNG.md).

## Wie es aufgebaut ist

Der Skript-Speicher eines Shelly ist sehr klein (wenige KB), die Seite ist ~9 KB.
Darum zwei Skripte:

| Datei | Skript auf dem Shelly | |
|---|---|---|
| `zeitschaltuhr.js` | `Zeitschaltuhr` (läuft) | ~1,5 KB. Liefert unter `/script/<Nr>/zeitschaltuhr` einen kleinen Lader aus. |
| `zeitschaltuhr-seite.js` | `Zeitschaltuhr-Seite` (läuft nie) | Die Seite, in einem JS-Kommentar. Liegt nur im Flash. |

Der Lader holt im Browser per `Script.GetCode` das Skript, das mit
„Zeitschaltuhr: Seite“ beginnt, und zeigt es an. Die Seite spricht dann direkt
per RPC mit dem Shelly (`Switch.*`, `Schedule.*`).

`einrichten.js` legt beide Skripte per RPC an (`Script.Create/PutCode/SetConfig/Start`).
Der Skript-Editor der Shelly-Oberfläche ist dafür ungeeignet: Er verschluckt bei
großen Texten den Anfang.

Eigenheiten des Shelly, die der Build berücksichtigt:
- In Skript-Zeichenketten werden keine Escape-Folgen (`\n`, `\"`) ausgewertet →
  der Lader ist eine Zeile ohne Backslash und ohne `"`.
- Alles ist reines ASCII (Umlaute als `&#...;` bzw. `\uXXXX` in der Seite).

## Entwickeln

Die Seite steht in [`src/page.html`](src/page.html). Danach neu bauen:

```bash
node build.js                 # erzeugt zeitschaltuhr.js und zeitschaltuhr-seite.js
node dev/mock-shelly.js       # Test-Shelly: http://localhost:8080/script/1/zeitschaltuhr
node dev/test.js              # automatischer Test im Browser (braucht Playwright)
```

`einrichten.js` lädt die Dateien vom Branch, der in `QUELLE` steht – nach einem
Merge auf `main` dort anpassen.
