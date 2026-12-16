# Zeitschaltuhr für Oma

Eine ganz einfache Handy-Seite für einen **Shelly Plug S Gen3**: Sie zeigt, ob die
Steckdose an ist, hat große Knöpfe für **Jetzt AN / Jetzt AUS** und je eine
Ein- und Ausschaltzeit für **morgens** und **abends** (jeden Tag gleich).

<img src="screenshot.png" width="300" alt="Ansicht auf dem Handy">

- Die Seite wird **vom Plug selbst** ausgeliefert. Es braucht keinen Home
  Assistant, keinen Raspberry Pi und keine Cloud.
- Die Zeiten werden als normaler Shelly-Zeitplan gespeichert. Der Plug schaltet
  also selbstständig, auch wenn das Handy aus ist.
- Gespeichert wird automatisch, kurz nach dem letzten Tippen auf + oder −
  (in 15-Minuten-Schritten). Es gibt keinen Speichern-Knopf, den man vergessen kann.
- Wer auf „Jetzt AN“ tippt, schaltet die Lampe an. Sie bleibt an, bis die
  nächste Ausschaltzeit kommt; das steht auch auf der Seite.

## Einrichten (einmalig, im WLAN der Oma)

**1. Feste IP-Adresse für den Plug** (in Omas FRITZ!Box)
`http://fritz.box` → *Heimnetz → Netzwerk → Netzwerkverbindungen* → beim Shelly
auf den Stift → **„Diesem Netzwerkgerät immer die gleiche IPv4-Adresse
zuweisen“** anhaken → Übernehmen. Die IP notieren, z. B. `192.168.178.50`.

**2. Zwei Skripte auf den Plug laden**

Die Seite ist zu groß für den Skript-Arbeitsspeicher des Plugs. Darum braucht es
**zwei getrennte Skripte**: eines, das läuft (klein), und eines, in dem nur die
Seite gespeichert ist. Die Namen sind egal – die Seite wird am Inhalt erkannt.

1. Im Browser `http://192.168.178.50` öffnen → links **Scripts**.
2. **Create script** → Name z. B. `Zeitschaltuhr` → Inhalt von
   [`zeitschaltuhr.js`](zeitschaltuhr.js) einfügen → **Save** → **Start** →
   **„Run on startup“** einschalten.
3. Zurück zur Liste, **noch einmal Create script** (ein *neues* Skript, nicht
   das erste umbenennen!) → Name z. B. `zeitschaltuhr-seite` → Inhalt von
   [`zeitschaltuhr-seite.js`](zeitschaltuhr-seite.js) einfügen → **Save**.
   Nicht starten.
4. Kontrolle: `http://192.168.178.50/rpc/Script.List` muss **zwei** Einträge
   zeigen. Die `"id"` des laufenden Skripts (`"running":true`, Inhalt aus
   `zeitschaltuhr.js`) ist die Nummer für die Adresse.

**Das Seiten-Skript nie starten** und bei ihm „Run on startup“ **ausschalten**.
Wird es doch gestartet, beendet es sich sofort mit „Nicht starten!“ – aber der
Plug hat wenig Skript-Speicher, und es kann das laufende Skript mit
„out of memory“ mitreißen. Dann: Seiten-Skript stoppen, laufendes Skript
wieder starten.

**Falls die Seite beim Einfügen abgeschnitten wird** (Meldung „Die Seite fehlt
noch“, obwohl das zweite Skript da ist): Der Skript-Editor des Plugs verschluckt
bei großen Texten manchmal den Anfang. Dann die Seite direkt hochladen:
am PC in Chrome `http://192.168.178.50` öffnen → **F12** → **Console** → den
Inhalt von [`seite-hochladen.js`](seite-hochladen.js) einfügen (vorher ggf.
`allow pasting` eintippen) → Enter. Am Anfang steht `id=2`: das ist die Nummer
des Seiten-Skripts, ggf. anpassen. Es erscheint `FERTIG: 9109 Zeichen hochgeladen`.

**3. Auf Omas Handy**
1. `http://192.168.178.50/script/2/zeitschaltuhr` öffnen (IP und Nummer des Skripts `Zeitschaltuhr` anpassen).
2. Chrome: Menü ⋮ → **Zum Startbildschirm hinzufügen**.
   iPhone/Safari: Teilen → **Zum Home-Bildschirm**.

Fertig: Oma tippt nur noch auf das Symbol.

### Gut zu wissen
- **Bestehende Zeitpläne aus der Shelly-App** werden beim ersten Öffnen
  übernommen (die ersten zwei Ein- und Ausschaltzeiten) und beim ersten
  Speichern durch die vier neuen ersetzt. Man kann sie danach weiterhin auch in
  der Shelly-App sehen.
- Der **Name** oben (z. B. „Stehlampe“) ist der Name des Schalters in der Shelly-App.
- **Uhrzeit/Zeitzone** des Plugs muss stimmen (*Settings → Location / Time*
  bzw. in der Shelly-App), sonst schaltet er zur falschen Zeit.
- Ist am Plug ein **Passwort** (Authentication) eingeschaltet, fragt das Handy
  einmal nach Benutzer `admin` und Passwort. Am einfachsten ist es ohne Passwort.
- Funktioniert nur im **WLAN der Oma**. Steht „Steckdose nicht erreichbar“ da,
  ist das Handy meist im Mobilfunk statt im WLAN.

## Entwickeln

Die Seite steht in [`src/page.html`](src/page.html). Danach neu bauen:

```bash
node build.js                 # erzeugt zeitschaltuhr-seite.js und zeitschaltuhr.js
node dev/mock-shelly.js       # Test-Shelly: http://localhost:8080/script/1/zeitschaltuhr
node dev/test.js              # automatischer Test im Browser (braucht Playwright)
```
