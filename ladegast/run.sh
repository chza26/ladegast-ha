#!/usr/bin/with-contenv bashio
# Übersetzt die Add-on-Optionen in Ladegasts Umgebungsvariablen und startet es.
set -e

# Einmalige Übernahme der Daten aus der alten Installation: liegt eine
# gesicherte Datenbank in /share/ladegast/ und gibt es noch keine eigene,
# wird sie kopiert (Gäste, Links, PINs, Abrechnungen, Admin-Zugang).
if [ ! -f /data/ladegast.db ] && [ -s /share/ladegast/ladegast.db ]; then
    cp /share/ladegast/ladegast.db /data/ladegast.db
    chmod 600 /data/ladegast.db
    bashio::log.info "Gesicherte Datenbank aus /share/ladegast/ übernommen."
fi

# Bei jedem Start eine Sicherung nach /share/ladegast/ schreiben. Sie dient
# auch zum Umzug auf eine andere Installation des Add-ons (z. B. lokal ->
# GitHub-Repository): die neue Installation übernimmt sie beim ersten Start.
if [ -s /data/ladegast.db ]; then
    mkdir -p /share/ladegast
    cp /data/ladegast.db /share/ladegast/ladegast.db
    chmod 600 /share/ladegast/ladegast.db
    bashio::log.info "Sicherung nach /share/ladegast/ladegast.db geschrieben."
fi

SECRET="$(bashio::config 'session_secret')"
if [ -z "${SECRET}" ] || [ "${SECRET}" = "null" ]; then
    # Einmal zufällig erzeugen und dauerhaft in /data ablegen, damit
    # Anmeldungen einen Neustart überstehen.
    if [ ! -s /data/session_secret ]; then
        head -c 48 /dev/urandom | base64 | tr -d '\n' > /data/session_secret
        chmod 600 /data/session_secret
    fi
    SECRET="$(cat /data/session_secret)"
fi

# Alle Optionen sind optional; leere Felder bekommen sinnvolle Vorgaben.
opt() {
    local v
    v="$(bashio::config "$1")"
    if [ -z "${v}" ] || [ "${v}" = "null" ]; then v="${2:-}"; fi
    printf '%s' "${v}"
}

PORT="$(opt port 8080)"
PUBLIC_URL="$(opt public_base_url)"
if [ -z "${PUBLIC_URL}" ]; then
    # Vorgabe: IP-Adresse des Home Assistant im Heimnetz
    IP="$(bashio::network.ipv4_address 2>/dev/null | head -n1 | cut -d/ -f1 || true)"
    [ -n "${IP}" ] && PUBLIC_URL="http://${IP}:${PORT}"
fi
ADMIN_PASSWORD="$(opt admin_password)"

export LADEGAST_LISTEN_ADDR=":${PORT}"
export LADEGAST_PUBLIC_BASE_URL="${PUBLIC_URL}"
export LADEGAST_EVCC_BASE_URL="$(opt evcc_base_url 'http://127.0.0.1:7070')"
export LADEGAST_EVCC_API_KEY="$(opt evcc_api_key)"
if [ -n "${ADMIN_PASSWORD}" ]; then
    # Admin-Anmeldung im Browser nur, wenn ein Passwort gesetzt ist –
    # über die Seitenleiste von Home Assistant geht es immer.
    export LADEGAST_ADMIN_USERNAME="$(opt admin_username admin)"
    export LADEGAST_ADMIN_PASSWORD="${ADMIN_PASSWORD}"
fi
export LADEGAST_ADMIN_ALLOW_REMOTE="$(opt admin_allow_remote false)"
export LADEGAST_SESSION_SECRET="${SECRET}"
export LADEGAST_DATA_DIR=/data
# Automatische und manuelle Sicherungen (Einstellungen → Sicherungen).
export LADEGAST_BACKUP_DIR=/share/ladegast/backups
# Seitenleisten-Panel (Ingress); nur der Supervisor darf diesen Port nutzen.
export LADEGAST_INGRESS_ADDR=":8099"
# Home-Assistant-API für die OCPP-Sensoren der Wallbox
export LADEGAST_HA_TOKEN="${SUPERVISOR_TOKEN:-}"

bashio::log.info "Ladegast startet auf Port ${PORT}, Gast-Links: ${LADEGAST_PUBLIC_BASE_URL}"
exec /usr/bin/ladegast
