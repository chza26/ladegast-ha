# Änderungen

## 2026.12.16
- Neuer Admin-Bereich mit vier Bereichen: Übersicht, Gäste, Zahlungen, Einstellungen (am Handy unten, am PC links)
- Übersicht: wer gerade lädt oder angemeldet ist, „Zu erledigen“ mit Knöpfen direkt daneben und Kennzahlen des Monats
- Gäste als kompakte Liste; jeder Gast hat eine eigene Seite mit Übersicht, Ladungen, Abrechnungen und Einstellungen
- Zahlungen: offene Beträge aller Gäste und alle Eingänge auf einen Blick
- „Ansicht als“ → Zurück führt wieder zur Seite des Gasts

## 2026.12.15
- Neue, aufgeräumte Gastansicht mit vier Bereichen und einer Leiste unten: Start, Ladungen, Abrechnungen, Info
- Start: laufende Ladung, offener Betrag mit „Ich habe überwiesen“, dieser Monat und die letzten drei Ladungen
- Ladungen: Monat oder Jahr mit Diagramm, zum Blättern, darunter alle Ladungen kompakt mit Sonnen- bzw. Nachtanteil
- Abrechnungen: Summen insgesamt und jede Abrechnung mit „bezahlt“, Rest oder Guthaben
- Info: Preise, kurze Anleitung zum Laden und Abmelden
- Die Seite aktualisiert sich alle zwei Minuten und beim Zurückkehren in die App von selbst

## 2026.12.14
- Live-Anzeige und „Angemeldet – wartet auf Ladebeginn“ jetzt auch für Wallboxen, die über EVCC laufen (Fahrzeugerkennung durch EVCC)
- Grund fürs Warten: Sonnenstrom, günstiger Strom, Ladeplan, Nachtstrom oder Auto nimmt keinen Strom

## 2026.12.13
- Gäste sehen „Angemeldet – wartet auf Ladebeginn“, sobald das Auto angesteckt und die Karte erkannt ist, auch wenn die Ladung erst später startet (z. B. mit Nachtstrom)
- Hinweis, wenn das Auto selbst keinen Strom nimmt (Akku voll oder Ladezeit im Auto)

## 2026.12.12
- Gäste mit EVCC als Datenquelle sehen eine laufende Ladung jetzt live, wenn sie mit ihrer RFID-Karte laden
- Bei Abrechnung mit dem EVCC-Preis werden die Kosten erst angezeigt, wenn EVCC die Ladung kennt

## 2026.12.11
- Gäste können mit „Ich habe überwiesen“ melden, dass sie bezahlt haben
- Im Admin-Bereich erscheint ein Hinweis mit „Eingang bestätigen“ oder „Nicht erhalten“
- Bestätigen bucht die Zahlung wie „Bezahlt“; der Gast sieht den Stand seiner Meldung

## 2026.12.10
- Automatische Sicherung jede Nacht nach /share/ladegast/backups/ (7 Tage plus je eine pro Monat für ein Jahr)
- Zusätzliche Sicherung vor Updates, vor dem Löschen eines Gasts und vor jeder Wiederherstellung
- Neuer Bereich „Sicherungen“ in den Einstellungen: jetzt sichern, herunterladen, wiederherstellen ohne Neustart
- Hinweis im Admin-Bereich, wenn die letzte Sicherung älter als 2 Tage ist

## 2026.12.9
- Ladungen von Hand nachtragen (kWh, Betrag, Notiz), z. B. wenn die Wallbox offline war
- Aufgezeichnete Ladungen korrigieren oder ausblenden, jederzeit zurücksetzbar
- Änderungen nur für Ladungen nach der letzten Abrechnung, bezahlte Beträge bleiben unverändert
- Gäste sehen nachgetragene und korrigierte Ladungen mit einem ✎-Hinweis

## 2026.12.8
- Beim Bezahlen den tatsächlich überwiesenen Betrag eintragen
- Fehlbeträge bleiben offen, Überzahlungen werden als Guthaben verrechnet
- Gesamtübersicht pro Gast: geladen, Kosten, bezahlt, offen bzw. Guthaben
- Gastansicht zeigt Rest oder Guthaben aus der letzten Zahlung

## 2026.12.7
- Abgerechnete Beträge werden beim Klick auf „Bezahlt“ fest gespeichert und ändern sich nie mehr nachträglich
- Preisänderungen gelten ab einem wählbaren Zeitpunkt; ältere Ladungen behalten den alten Preis
- Frühere Preise eines Gastes sind im Bearbeiten-Dialog einsehbar
- Gastansicht: Heute/Woche/Monat/Jahr in einer schmalen Zeile, Preise eingeklappt
- Admin-Bereich zeigt an, wenn eine neue Version verfügbar ist

## 2026.12.6
- Neues Design: offener Betrag groß oben, Ladevorgänge als Karten mit Farbbalken, Monate einklappbar
- Live-Ladering während einer Ladung
- Admin: Gäste als Karten, Einstellungen in eigenem Reiter

## 2026.12.5
- Offener Betrag in der Gästeliste mit „Bezahlt“-Knopf

## 2026.12.4
- Start auch ohne Admin-Zugangsdaten (Admin über die Seitenleiste)

## 2026.12.3
- Alle Angaben in der Konfiguration optional, EVCC nicht mehr Pflicht

## 2026.12.2
- Wallbox direkt über OCPP (Home Assistant), RFID-Karten pro Gast, Live-Anzeige, Nachtstrom-Zeitfenster

## 2026.12.1
- Versionsschema JAHR.MONAT.NUMMER
