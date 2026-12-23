# Ladegast (individuelle Version)

Gäste laden an deiner Wallbox und sehen in einer eigenen Ansicht nur ihre
eigenen Ladevorgänge und Kosten – ohne Zugriff auf EVCC.

Änderungen gegenüber dem Original:

- **Preis von EVCC übernehmen:** pro Gast wählbar. „Preis von EVCC (live)“
  rechnet jeden Ladevorgang mit dem Preis ab, den EVCC selbst berechnet
  (dein in EVCC eingestellter Tarif, laufende Ladevorgänge live).
  „Eigene Preise“ rechnet wie bisher: Sonnenstrom × Sonnenpreis + Netzstrom × Netzpreis.
- **Nachtstrom:** dritter Preis pro Gast, wird in der Gast-Ansicht angezeigt
  (nur Anzeige, fließt nicht in die Berechnung ein).
- **Seitenleiste:** Der Admin-Bereich erscheint als Eintrag „Ladegast“ in der
  Home-Assistant-Seitenleiste (nur für HA-Administratoren, Anmeldung über
  Home Assistant – auch von unterwegs).
- **Link-Adresse:** Gast-Links beginnen mit der Option `public_base_url`
  (z. B. `http://meine-adresse.duckdns.org:8080`).

## Installation

1. *Einstellungen → Add-ons → Add-on Store* → oben rechts ⋮ → **Repositories**
   → die Adresse dieses GitHub-Repositories eintragen → Hinzufügen.
2. **Ladegast** im Store auswählen → Installieren.
3. Reiter **Konfiguration** ausfüllen (siehe unten) → Speichern → Starten.
4. Öffnen über **„Ladegast“ in der Seitenleiste** (oder „Benutzeroberfläche öffnen“).
   Alternativ im Heimnetz: `http://<IP-von-Home-Assistant>:8080/admin`.

## Konfiguration

Alle Angaben sind optional – das Add-on startet auch ganz ohne Einstellungen.

| Option | Bedeutung |
|---|---|
| `port` | Port, auf dem Ladegast läuft (Standard 8080) |
| `public_base_url` | Adresse, unter der Gäste Ladegast von außen erreichen; damit beginnen die Gast-Links. Leer: `http://<IP des Home Assistant>:8080` (nur im Heimnetz erreichbar) |
| `evcc_base_url` | Adresse von EVCC. Leer: `http://127.0.0.1:7070`. Ohne EVCC (nur Wallbox über OCPP) einfach leer lassen |
| `evcc_api_key` | API-Key von EVCC (`evcc_...`), nur nötig, wenn EVCC einen verlangt |
| `admin_username` / `admin_password` | Admin-Anmeldung im Browser, wird nur beim **ersten** Start übernommen. Leer: Admin nur über die Seitenleiste von Home Assistant |
| `session_secret` | leer lassen – wird automatisch erzeugt und gespeichert |
| `admin_allow_remote` | `false` lassen: Admin-Bereich nur aus dem Heimnetz |

## Von außen erreichbar machen

Damit Gäste den Link von unterwegs öffnen können, im Router eine
Portweiterleitung **TCP 8080 → IP des Home Assistant, Port 8080** anlegen.
DuckDNS muss auf deine aktuelle IP zeigen (z. B. mit dem DuckDNS-Add-on).
Der Admin-Bereich bleibt dabei von außen gesperrt.

Hinweis: Über `http://` (ohne „s“) werden PIN und Daten unverschlüsselt
übertragen. Für HTTPS kann später ein Reverse-Proxy (z. B. NGINX-Add-on mit
Let's-Encrypt-Zertifikat) davorgesetzt werden.

## Wallbox direkt über OCPP (ohne EVCC)

Läuft die Wallbox über die OCPP-Integration in Home Assistant, kann Ladegast
die Ladevorgänge selbst erfassen:

1. Seitenleiste **Ladegast** → **Wallbox (OCPP)** aufklappen, „Ladevorgänge über
   OCPP erfassen“ anhaken, Gerätename eintragen (Teil zwischen `sensor.` und
   `_status`, z. B. `charger`), Anschlüsse wählen, speichern.
2. Optional **Netzbezug-Sensor** eintragen (Leistung in W/kW, z. B. vom
   Stromzähler). Ladegast teilt jede Ladung damit in Sonne und Netz auf. Ohne
   Sensor zählt alles als Netzstrom.
3. **Nachtstrom-Zeiten** einstellen (z. B. 22:00–06:00). Netzstrom in diesem
   Fenster wird mit dem Nachtpreis des Gastes abgerechnet.
4. Beim Gast **Datenquelle „Wallbox (OCPP)“** wählen und seine **RFID-Karte(n)**
   eintragen. Zuletzt benutzte Karten werden als Vorschlag angeboten.

Erfasst werden nur Ladevorgänge ab dem Einschalten. Ladungen mit einer
unbekannten Karte erscheinen im Admin-Bereich auf der **Übersicht** als
„Ladungen ohne Gast“ und können dort einem Gast zugewiesen werden. Gäste sehen
während einer Ladung eine Live-Karte mit Leistung, Menge und bisherigen Kosten.

## Zahlungen

Gäste sehen ihren offenen Betrag und können mit **„Ich habe überwiesen“**
melden, dass sie bezahlt haben. Im Admin-Bereich erscheint die Meldung auf der
**Übersicht** unter „Zu erledigen“, im Bereich **Zahlungen** und auf der Seite
des Gasts. Mit **„Eingang bestätigen“**
wird die Zahlung wie mit „Bezahlt“ gebucht; mit **„Anderer Betrag“** trägst du
ein, was tatsächlich angekommen ist. **„Nicht erhalten“** teilt dem Gast mit,
dass das Geld noch nicht da ist; er kann dann erneut melden.

## Admin-Bereich

Der Admin-Bereich hat vier Bereiche (am Handy unten, am PC links):

- **Übersicht:** wer gerade lädt oder angemeldet ist, was zu erledigen ist
  (Zahlungsmeldungen, Ladungen ohne Gast, alte Sicherung, Updates) und
  Kennzahlen des Monats.
- **Gäste:** alle Gäste mit offenem Betrag. Ein Tipp öffnet die Seite des Gasts
  mit Übersicht, Ladungen (nachtragen, korrigieren), Abrechnungen und
  Einstellungen (Preise, Karte, Link, PIN, Löschen).
- **Zahlungen:** offene Beträge aller Gäste und alle eingegangenen Zahlungen.
- **Einstellungen:** Wallbox, Batterie, Sicherungen und Version.

## Datensicherung

Bei jedem Start legt das Add-on eine Kopie der Datenbank unter
`/share/ladegast/ladegast.db` ab. Ist beim ersten Start einer neuen
Installation noch keine Datenbank vorhanden, wird diese Kopie übernommen
(Gäste, Links, PINs, Abrechnungen, Admin-Zugang).

Zusätzlich sichert Ladegast selbst nach `/share/ladegast/backups/`:

- jede Nacht um 3 Uhr (war das Gerät aus, beim nächsten Start),
- vor jedem Update, vor dem Löschen eines Gasts und vor jeder Wiederherstellung.

Aufbewahrt werden die letzten 7 Tage und je eine Sicherung pro Monat für ein
Jahr. Im Admin-Bereich unter **Einstellungen → Sicherungen** lassen sich
Sicherungen anlegen, herunterladen und wiederherstellen. Beim Wiederherstellen
wird der aktuelle Stand vorher gesichert; ein Neustart ist nicht nötig. Ist die
letzte Sicherung älter als 2 Tage, erscheint ein Hinweis.

Die Dateien liegen im Ordner `share` von Home Assistant und sind deshalb auch
in den Home-Assistant-Backups enthalten, sofern der Ordner dort mitgesichert wird.
