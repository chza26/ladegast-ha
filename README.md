# Ladegast für Home Assistant

Home-Assistant-Add-on für **Ladegast**: Gäste laden an der deiner Wallbox und
sehen in einer eigenen Ansicht nur ihre Ladevorgänge und Kosten – ohne Zugriff
auf EVCC.

Angepasste Version von [mafeko/ladegast](https://github.com/mafeko/ladegast)
(MIT-Lizenz). Zusätzlich:

- **Preis von EVCC übernehmen** – pro Gast wählbar, alternativ eigene Preise (Sonne / Netz)
- **Nachtstrom** als dritter Preis in der Gast-Ansicht
- **Home-Assistant-Add-on** mit automatischer Datensicherung nach `/share/ladegast/`
- - **Öffentlicher Zugang** Deine Gäste müssen nicht bei dir im Heimnetzwerk sein- mithilfe von DUCK DNS können sie von außerhalb ihre Ladestände sehen.

## Installation

[![Repository zu Home Assistant hinzufügen](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fchza26%2Fladegast-ha)

Oder von Hand: *Einstellungen → Add-ons → Add-on Store* → ⋮ → **Repositories** →
`https://github.com/chza26/ladegast-ha` hinzufügen → **Ladegast** installieren.

Konfiguration und Details: [ladegast/DOCS.md](ladegast/DOCS.md).

## Aufbau

| Ordner | Inhalt |
|---|---|
| `ladegast/` | das Add-on (fertig gebaute Programmdateien für aarch64, amd64, armv7) |
| `source/` | vollständiger Quellcode (Go + Vue), aus dem die Programmdateien gebaut werden |

Programmdateien neu bauen (Go und Node.js nötig), im Ordner `source/`:

```bash
cd web && npm ci && npm run build && cd ..
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../ladegast/bin/ladegast-aarch64 .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../ladegast/bin/ladegast-amd64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o ../ladegast/bin/ladegast-armv7 .
```

Danach in `ladegast/config.yaml` die `version` erhöhen, damit Home Assistant das Update anbietet.

## Hinweis

Hobbyprojekt ohne Gewähr, nicht mit EVCC verbunden. Abrechnungen bitte selbst prüfen.
