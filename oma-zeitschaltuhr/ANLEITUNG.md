# Zeitschaltuhr auf einem weiteren Shelly einrichten

Dauer: etwa 5 Minuten. Du brauchst einen PC oder Mac mit Chrome (oder Edge) im
**selben WLAN wie der Shelly** und Internet (die Dateien kommen von GitHub).

**Passende Geräte:** Shelly mit Schaltausgang der Generation 2 oder 3 – z. B.
Plug S Gen3, Plus Plug S, Plus 1 / 1PM, 1 Mini Gen3. Geschaltet wird immer der
erste Ausgang. (Ältere Gen1-Geräte wie der alte „Shelly Plug S“ können keine
Skripte und gehen nicht.)

---

## 1. Shelly vorbereiten (Shelly-App)

- Shelly wie gewohnt in der Shelly-App ins WLAN bringen.
- Unter Gerät → Einstellungen dem **Ausgang einen Namen** geben, z. B.
  „Stehlampe“. Dieser Name steht später groß oben auf der Seite.
- Prüfen, dass **Zeitzone/Uhrzeit** stimmen (Gerät → Einstellungen → Zeitzone
  bzw. Standort). Sonst schaltet er zur falschen Zeit.
- Falls ein **Gerätepasswort** (Authentication) aktiv ist: am einfachsten
  ausschalten. Sonst fragt der Browser bei jedem Öffnen danach.

## 2. Feste IP-Adresse geben (FRITZ!Box)

`http://fritz.box` → **Heimnetz → Netzwerk → Netzwerkverbindungen** → beim
Shelly auf den Stift → **„Diesem Netzwerkgerät immer die gleiche
IPv4-Adresse zuweisen“** anhaken → **Übernehmen**.
IP-Adresse notieren, z. B. `192.168.188.60`.

## 3. Zeitschaltuhr aufspielen (ein Befehl)

1. Am PC/Mac in Chrome die Shelly-Oberfläche öffnen: `http://192.168.188.60`
   (deine IP).
2. Entwicklertools öffnen: **F12** (Mac: **⌥ ⌘ I**) → oben auf **Console**.
3. Den **gesamten Inhalt** der Datei [`einrichten.js`](einrichten.js)
   kopieren, in die Console einfügen, **Enter**.
   - Verweigert Chrome das Einfügen: erst `allow pasting` eintippen, Enter,
     dann nochmal einfügen.
4. Nach ein paar Sekunden steht da:

   ```
   Angelegt: Zeitschaltuhr-Seite (Nr. 1)
   Angelegt: Zeitschaltuhr (Nr. 2)
   FERTIG! Adresse für das Handy:  http://192.168.188.60/script/2/zeitschaltuhr
   ```

   Diese **Adresse** notieren. Erscheint stattdessen `FEHLER: …`, siehe unten.

Der Befehl legt zwei Skripte an, lädt die Inhalte, stellt „Run on startup“
richtig ein und startet die Zeitschaltuhr. Nichts davon von Hand ändern:

| Skript | Aufgabe | läuft? | Run on startup |
|---|---|---|---|
| `Zeitschaltuhr-Seite` | enthält nur die Seite | **nein** – nie starten | aus |
| `Zeitschaltuhr` | liefert die Seite aus | ja | an |

## 4. Handy einrichten

1. Handy ins **WLAN** dieses Shellys (nicht Mobilfunk).
2. Die Adresse aus Schritt 3 öffnen – mit `http://` vorne.
3. Aufs Startbildschirm legen:
   - Android/Chrome: Menü **⋮** → **Zum Startbildschirm hinzufügen**
   - iPhone/Safari: **Teilen** → **Zum Home-Bildschirm**
4. Einmal ausprobieren: „Jetzt AN“ / „Jetzt AUS“ antippen, eine Zeit mit
   **+** ändern, warten bis **„✓ Gespeichert“** erscheint.

Fertig. Beim ersten Öffnen werden Zeitpläne aus der Shelly-App übernommen und
beim ersten Speichern durch die vier Zeiten (morgens an/aus, abends an/aus)
ersetzt.

---

## Später: Aktualisieren

Wenn es eine neue Version gibt: Schritt 3 einfach wiederholen. Der Befehl
erkennt die vorhandenen Skripte und überschreibt sie; die Zeiten bleiben
erhalten (sie liegen im Zeitplan des Shelly, nicht im Skript). Die Adresse
bleibt gleich.

## Wenn etwas nicht klappt

| Was du siehst | Was tun |
|---|---|
| `FEHLER: Download … fehlgeschlagen` | PC hat kein Internet oder GitHub nicht erreichbar → später nochmal. |
| `FEHLER: … unvollständig gespeichert` | Schritt 3 einfach wiederholen. |
| `FEHLER: Script.Create: …` | Zu viele Skripte auf dem Shelly → ein nicht benötigtes löschen. |
| Seite zeigt **„Die Seite fehlt noch auf der Steckdose“** | Skript `Zeitschaltuhr-Seite` fehlt oder ist leer → Schritt 3 wiederholen. |
| Seite zeigt **„Steckdose nicht erreichbar“** | Handy nicht im WLAN des Shellys, oder falsche IP. |
| Seite bleibt leer / „Seite nicht gefunden“ | Skript `Zeitschaltuhr` läuft nicht (z. B. nach „out of memory“): in der Shelly-Oberfläche unter **Scripts** → `Zeitschaltuhr` → **Start**. Prüfen, dass `Zeitschaltuhr-Seite` **nicht** läuft. |
| **out of memory** | Fast immer, weil `Zeitschaltuhr-Seite` gestartet wurde oder noch andere große Skripte laufen. Diese stoppen, dann `Zeitschaltuhr` starten. |

**Wichtig:** Die Seite nicht von Hand in den Skript-Editor kopieren. Der
Editor verschluckt bei großen Texten den Anfang – genau dafür gibt es
`einrichten.js`.

**Schnell-Check** im Browser: `http://<IP>/rpc/Script.List` zeigt alle Skripte.
Richtig ist: `Zeitschaltuhr` mit `"running":true`, `Zeitschaltuhr-Seite` mit
`"running":false` und `"enable":false`.
