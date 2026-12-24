#!/usr/bin/env bash
# Örnek oyunları bilgisayardaki BlockNova'dan buraya kopyalar: "make contracts".
# BlockNova başka yerdeyse: BLOCKNOVA_DIR=/yol/BlockNova make contracts
set -euo pipefail
cd "$(dirname "$0")/.."

source="${BLOCKNOVA_DIR:-../../swift-real-projects/BlockNova}/contracts/duel"

if [ ! -d "$source" ]; then
  echo "Bulunamadı: $source" >&2
  echo "BLOCKNOVA_DIR ile BlockNova'nın yerini söyle." >&2
  exit 1
fi

cp -R "$source/." contracts/duel/
echo "Kopyalandı. Sırada: make test"
