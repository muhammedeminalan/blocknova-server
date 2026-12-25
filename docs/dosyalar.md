# Hangi dosya ne iş yapıyor?

## Büyük resim

Bir mesaj dışarıdan içeri doğru yol alır. Her katman tek iş yapar ve sonrakine devreder.

```text
Telefon
   │  {"type":"move", …}
   ▼
internal/ws        "Bu düzgün bir mesaj mı?"          kapıdaki görevli
   │  seat.Move(…)
   ▼
internal/room      "Şu an hamle yapılabilir mi?"      maçın hakemi
   │  session.Place(…)
   ▼
internal/rules     "Parça sığıyor mu, kaç puan?"      kural kitabı
```

`internal/lobby` yalnızca girişte iş görür: kodu alır, doğru odayı bulur.

## `cmd/`: çalıştırılan programlar

| Dosya | İşi |
|---|---|
| `cmd/duel-server/main.go` | Sunucunun başlangıç noktası. Ayarları okur, parçaları birleştirir, `Ctrl+C` gelince süren maçları bekleyip kapanır |
| `cmd/duel-server/main_test.go` | Yanlış ayarla sunucunun açılmadığını dener |
| `cmd/duelbot/main.go` | Bot programı: iki botla maç yapar ya da telefondaki odana rakip gönderir |
| `cmd/duelload/main.go` | Yük testi: aynı anda çok sayıda bot maçı yapar; tamamlanan maçı, kopmayı ve cevap süresini yazar |

## `internal/rules/`: oyun kuralları

Ağ, saat ve rastgelelik bilmez. Aynı girdiye her zaman aynı cevabı verir.

| Dosya | İşi |
|---|---|
| `doc.go` | Paketin tanıtımı |
| `shapes.go` | Bütün parça şekilleri |
| `board.go` | 8×8 tahta. 64 hücre tek bir sayının 64 bitidir |
| `session.go` | Bir oyuncunun oyunu. **`Place`** hamleyi uygular, puanı hesaplar |
| `sequence.go` | Tohumdan parça sırası üretir; iki oyuncu aynı parçaları böyle alır |
| `contract_test.go` | iOS'un ürettiği örnek oyunlarda aynı puanı bulduğumuzu dener |
| `fuzz_test.go` | Milyonlarca rastgele hamleyle bozmaya çalışır |

## `internal/room/`: bir maç

| Dosya | İşi |
|---|---|
| `doc.go` | Paketin tanıtımı ve aşamaların çizimi |
| `room.go` | Odanın kendisi: goroutine'i (**`Run`**), aşamalar, süreler, kapanış |
| `match.go` | Maçın akışı: başlangıç, hamle, süre dolması, kopma, çıkma, sonuç, tekrar |
| `seat.go` | Bağlantının odadaki koltuğu. Dışarıdan çağrılan her şey burada: `Join`, `Resume`, `Move`, `Leave` |
| `event.go` | Odanın telefona söyleyebildiği her şey: `Start`, `Progress`, `Result`… |
| `room_test.go` | Bütün senaryolar. Sahte saat kullanır, 2 dakikalık maç bir anda biter |

## `internal/lobby/`: kod → oda

| Dosya | İşi |
|---|---|
| `lobby.go` | 6 haneli kodu üretir, odayı açar, koddan odayı bulur, biten odayı siler |
| `lobby_test.go` | Kod, dolu oda, süresi dolan oda ve kapanış testleri |

## `internal/protocol/`: mesajların biçimi

| Dosya | İşi |
|---|---|
| `protocol.go` | JSON mesajlarının alanları ve adları. Ayrıntısı: [protokol.md](protokol.md) |

## `internal/ws/`: telefonla konuşma

| Dosya | İşi |
|---|---|
| `doc.go` | Paketin tanıtımı |
| `handler.go` | Bağlantıyı karşılar, ilk mesaja göre odaya sokar, gelen mesajları odaya iletir |
| `conn.go` | Gönderme kuyruğu ve 5 saniyede bir yoklama (ping) |
| `encode.go` | Odanın olayını JSON mesajına çevirir |
| `limit.go` | Hız sınırları: çok mesaj atanı ve kod tahmin edeni durdurur |
| `handler_test.go` | Gerçek ağda bot maçları: kopma, 25 maç aynı anda, bozuk mesajlar |

## `internal/apidocs/`: tarayıcıda okunan belge

| Dosya | İşi |
|---|---|
| `doc.go` | Paketin tanıtımı |
| `asyncapi.json` | Bütün mesajlar, AsyncAPI biçiminde (WebSocket'in Swagger'ı) |
| `page.html` | `/docs` adresinde açılan sayfa; belgeyi hazır bir bileşenle çizer |
| `apidocs.go` | Bu iki dosyayı tarayıcıya verir |
| `apidocs_test.go` | Koda eklenen mesaj ya da alan belgeye yazılmazsa kalır |

## `internal/bot/` ve denetim

| Dosya | İşi |
|---|---|
| `internal/bot/bot.go` | Sahte oyuncu: bağlanır, oynar, istenirse bilerek kopup geri döner |
| `internal/architecture_test.go` | Katmanların birbirine karışmasını engeller |

## Kod dışındakiler

| Yer | İşi |
|---|---|
| `contracts/duel/v1/games.json` | Örnek oyunlar ve doğru puanları. iOS üretir, elle değiştirilmez |
| `contracts/duel/v1/sequence.json` | Örnek parça sırası |
| `Makefile` | Kısa komutlar: `make run`, `make test`… |
| `scripts/run.sh` | Sunucuyu başlatır, telefon için adresi yazar |
| `scripts/check.sh` | Commit'ten önceki bütün denetimler |
| `scripts/check-contracts.sh`, `sync-contracts.sh` | Örnekleri BlockNova ile karşılaştırır, kopyalar |
| `.github/workflows/ci.yml` | Aynı denetimleri GitHub'da çalıştırır |
| `go.mod`, `go.sum` | Go sürümü ve kullanılan paketler |

## Neyi değiştirmek istiyorsan nereye bakmalısın?

| İstek | Dosya |
|---|---|
| Maç süresi, bekleme süresi | `internal/room/room.go`, `DefaultConfig` |
| Kopana tanınan süre | Aynı yer, `Grace` |
| Kodun uzunluğu | `internal/lobby/lobby.go`; Android'de `RoomCode` da değişir |
| Yeni mesaj | `room/event.go` → `ws/encode.go` → `protocol/protocol.go` → `apidocs/asyncapi.json` → `docs/protokol.md` |
| Puanlar | Önce `/kural-degistir`; üç dil birlikte değişir |

## Okuma sırası

1. `internal/rules/session.go`: en kolayı, yalnızca oyun
2. `internal/room/event.go`: oda neler söyler?
3. `internal/room/room.go`, sonra `match.go`: projenin kalbi
4. `internal/lobby/lobby.go`: kilit (mutex) örneği
5. `internal/ws/handler.go`: mesajın içeri girdiği kapı
6. `cmd/duel-server/main.go`: hepsi nasıl birleşiyor?

Bir yer anlaşılmazsa Claude Code'a "kod-anlatici ile room.go'yu anlat" yaz.
