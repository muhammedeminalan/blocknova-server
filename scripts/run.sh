#!/usr/bin/env bash
# Sunucuyu bu bilgisayarda başlatır: "make run". Telefonların bağlanacağı adresi de yazar.
set -euo pipefail
cd "$(dirname "$0")/.."

# Bilgisayarın ev ağındaki adresi. Kablolu ya da farklı bir ağda bulunamazsa localhost yazılır.
ip="$(ipconfig getifaddr en0 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}' || true)"

cat <<EOF
Android'e kurmak için, BlockNova/android klasöründe:

  ./gradlew :app:installDebug -PduelUrl=ws://${ip:-localhost}:8080/v1/duel

Telefon ile bilgisayar aynı Wi-Fi'da olmalı. Durdurmak için Ctrl+C.

EOF
exec go run ./cmd/duel-server
