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

| Option | Bedeutung |
|---|---|
| `port` | Port, auf dem Ladegast läuft (Standard 8080) |
| `public_base_url` | Adresse, unter der Gäste Ladegast von außen erreichen; damit beginnen die Gast-Links |
| `evcc_base_url` | Adresse von EVCC. Beim EVCC-Add-on meist `http://127.0.0.1:7070` |
| `evcc_api_key` | API-Key von EVCC (`evcc_...`), siehe EVCC-Doku „REST API“ |
| `admin_username` / `admin_password` | Admin-Zugang, wird nur beim **ersten** Start übernommen |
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

## Datensicherung

Bei jedem Start legt das Add-on eine Kopie der Datenbank unter
`/share/ladegast/ladegast.db` ab. Ist beim ersten Start einer neuen
Installation noch keine Datenbank vorhanden, wird diese Kopie übernommen
(Gäste, Links, PINs, Abrechnungen, Admin-Zugang).
