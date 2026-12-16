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

Die Seite ist zu groß für den Skript-Arbeitsspeicher des Plugs. Darum wird sie
als eigenes Skript nur *gespeichert* (nie gestartet). Ein winziges zweites
Skript läuft und lädt sie bei Bedarf.

1. Im Browser (Handy oder Laptop im selben WLAN) `http://192.168.178.50` öffnen.
2. Links **Scripts** → **Create script**, Name genau: **`zeitschaltuhr-seite`**.
   Den kompletten Inhalt von [`zeitschaltuhr-seite.js`](zeitschaltuhr-seite.js) hineinkopieren →
   **Save**. **Nicht** starten und **kein** „Run on startup“.
3. Noch einmal **Create script**, Name: `Zeitschaltuhr`.
   Den Inhalt von [`zeitschaltuhr.js`](zeitschaltuhr.js) hineinkopieren →
   **Save** → **Start** und **„Run on startup“** einschalten, damit es nach
   einem Stromausfall wieder läuft.
4. Die Nummer des Skripts `Zeitschaltuhr` herausfinden: `http://192.168.178.50/rpc/Script.List`
   öffnen, beim Eintrag `"name":"Zeitschaltuhr"` steht die `"id"`, z. B. `2`.

Ein bereits angelegtes Seiten-Skript mit dem alten Namen `oma-seite` funktioniert
weiterhin; es muss nicht umbenannt werden.

Läuft `zeitschaltuhr-seite` doch (grüner Status), einfach **Stop** drücken und
„Run on startup“ ausschalten. Es schadet nicht, belegt aber unnötig Speicher.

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
