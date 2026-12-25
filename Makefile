# Sık kullanılan komutlar. Yalnızca "make" yazınca liste çıkar.

.DEFAULT_GOAL := help
.PHONY: help run bot load test check fuzz contracts

help: ## Bu listeyi gösterir
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  make %-11s %s\n", $$1, $$2}'

run: ## Sunucuyu bu bilgisayarda başlatır (durdurmak için Ctrl+C)
	./scripts/run.sh

bot: ## İki bot çalışan sunucuda bir maç yapar. Telefondaki odaya bot göndermek: make bot code=ABC234
	go run ./cmd/duelbot $(if $(code),-code $(code))

load: ## Yük testi: aynı anda çok sayıda bot maçı. Örnek: make load rooms=200
	go run ./cmd/duelload -fake-ips -rooms $(or $(rooms),50)

test: ## Hızlı testler
	go test ./...

check: ## Commit'ten önce: CI'daki denetimler
	./scripts/check.sh

fuzz: ## Kuralları 30 saniye rastgele hamlelerle zorlar
	go test -run '^$$' -fuzz FuzzPlace -fuzztime 30s ./internal/rules

contracts: ## Örnek oyunları yereldeki BlockNova'dan kopyalar
	./scripts/sync-contracts.sh
