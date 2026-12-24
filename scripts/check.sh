#!/usr/bin/env bash
# Commit'ten önce çalıştırılır: "make check". CI'daki denetimleri yerelde yapar.
#
# Denetimler birbirini beklemez, aynı anda çalışır. Hepsi bitince sonuç tek listede yazılır;
# kalan olursa yalnızca onun çıktısı gösterilir.
set -uo pipefail
cd "$(dirname "$0")/.."

logs="$(mktemp -d)"
trap 'rm -rf "$logs"' EXIT # betik nasıl biterse bitsin geçici klasör silinir

names=()
pids=()

# start "ad" komut...: komutu arka planda başlatır, çıktısını dosyaya yazar.
start() {
  names+=("$1")
  shift
  "$@" >"$logs/${#names[@]}" 2>&1 &
  pids+=("$!")
}

# gofmt biçimi bozuk dosyaları listeler ama hata vermez; liste doluysa hatayı biz veririz.
check_format() {
  local files
  files="$(gofmt -l .)"
  [ -z "$files" ] || { echo "Biçimi bozuk (gofmt -w . ile düzelt):"; echo "$files"; return 1; }
}

start "biçim" check_format
start "vet" go vet ./...
start "testler (-race)" go test -race ./...
start "rastgele hamleler" go test -run '^$' -fuzz FuzzPlace -fuzztime 10s ./internal/rules
start "güvenlik açıkları" go run golang.org/x/vuln/cmd/govulncheck@latest ./...
start "örnekler BlockNova ile aynı" ./scripts/check-contracts.sh

failed=0
for i in "${!pids[@]}"; do
  if wait "${pids[$i]}"; then
    echo "✓ ${names[$i]}"
  else
    echo "✗ ${names[$i]}"
    sed 's/^/    /' "$logs/$((i + 1))"
    failed=1
  fi
done
exit "$failed"
