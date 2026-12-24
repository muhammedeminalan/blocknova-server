#!/usr/bin/env bash
# Buradaki örnek dosyalar BlockNova'nın main dalındakilerle aynı mı?
# CI her push'ta çalıştırır. Farklıysa hata verir, böylece iki repo birbirinden sessizce kaymaz.

# -e: bir komut başarısız olursa dur.  -u: tanımsız değişken hatadır.  pipefail: borudaki hata da sayılır.
set -euo pipefail

# Betik nereden çağrılırsa çağrılsın projenin ana klasöründe çalışsın.
cd "$(dirname "$0")/.."

source="https://raw.githubusercontent.com/muhammedeminalan/BlockNova/main"

for file in contracts/duel/v1/games.json contracts/duel/v1/sequence.json; do
  # curl dosyayı indirir (-f: 404 gelirse hata ver), cmp yereldekiyle bayt bayt karşılaştırır.
  # --retry: GitHub bir anlığına cevap vermezse (503 gibi) hemen kalmaz, 5 kez daha dener.
  if curl -fsSL --retry 5 "$source/$file" | cmp - "$file"; then
    echo "aynı: $file"
  else
    echo "FARKLI ya da indirilemedi: $file" >&2
    exit 1
  fi
done
