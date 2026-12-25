# BlockNova düello sunucusu

BlockNova'da iki kişinin telefondan telefona 1v1 düello yapmasını sağlayan Go servisi.

Davet eden bir oda kurar ve 6 haneli kod alır. Arkadaşı kodu girince doğrudan aynı odaya düşer.
İkisi de aynı parçalarla 2 dakika oynar, puanı yüksek olan kazanır.

## Çalıştır

Go 1.27.5 gerekir; daha eski bir Go, doğru sürümü kendisi indirir.

1. Sunucuyu başlat:

```bash
make run
```

2. Başka bir terminalde iki bota maç yaptır:

```bash
make bot
```

Mesajların belgesi: sunucu çalışırken <http://localhost:8080/docs>.

Telefonda denemek için `make run` ekrana Android kurulum komutunu da yazar.

## Durum

| Aşama | Durum |
|---|---|
| 1. Oyun kuralları | **Hazır** |
| 2. Oda, kod, WebSocket, botlar | **Hazır** |
| 3. Android uygulaması | **Yerelde çalışıyor**, yayında değil |
| 4. Docker ve sunucuya kurulum | Bekliyor |
| 5. İzleme, yük testi | Bekliyor |

Veritabanı yoktur; hiçbir şey kaydedilmez.

## Testleri çalıştır

```bash
make test
```

| Komut | Ne yapar? |
|---|---|
| `make check` | Commit'ten önceki bütün denetimler |
| `make fuzz` | Kuralları 30 saniye rastgele hamlelerle zorlar |
| `make contracts` | Örnek oyunları bilgisayardaki BlockNova'dan kopyalar |

## Klasörler

| Yer | Ne var? |
|---|---|
| `cmd/duel-server/` | Sunucu programı |
| `cmd/duelbot/` | Telefonsuz deneme için sahte oyuncu |
| `cmd/duelload/` | Yük testi: aynı anda yüzlerce bot maçı ([sonuçlar](docs/yuk-testi.md)) |
| `internal/rules/` | Oyun kuralları: tahta, puan, parça sırası |
| `internal/room/` | Bir maç: bekleme, 3-2-1, oyun, kopma, sonuç |
| `internal/lobby/` | Oda kodu üretir, koddan odayı bulur |
| `internal/protocol/` | Telefonla konuşulan JSON mesajları |
| `internal/ws/` | WebSocket bağlantıları ve sınırlar |
| `internal/bot/` | Sahte oyuncunun kendisi |
| `internal/apidocs/` | `/docs` sayfası: mesajların tarayıcıda okunan belgesi |
| `contracts/duel/v1/` | iOS'un ürettiği örnek oyunlar. **Elle değiştirilmez** |
| **`docs/dosyalar.md`** | **Hangi dosya ne iş yapıyor?** |
| `docs/protokol.md` | Telefon ile sunucu arasındaki mesajlar |
| `docs/mimari.md` | Parçalar nasıl birleşiyor, neden böyle yapıldı |
| `docs/kurallar.md` | Puan hesabı, örneklerle |
| `docs/kod-ilkeleri.md` | Katman kuralları, temiz kod ve Go ilkeleri |
| `internal/architecture_test.go` | Katman kuralları bozulursa kırmızı olan test |
| `scripts/` | `make` komutlarının çalıştırdığı betikler |
| `.github/` | CI: her push'ta çalışan denetimler |
| `CLAUDE.md`, `.claude/` | Claude Code için proje kuralları, skill'ler ve agent'lar |

`internal` özel bir addır: Go, bu klasördeki kodu başka projelerin kullanmasına izin vermez.

## Nereden okumaya başlamalı?

1. [docs/dosyalar.md](docs/dosyalar.md): hangi dosya ne iş yapıyor, hangi sırayla okunur?
2. [docs/mimari.md](docs/mimari.md): büyük resim.
3. [docs/kurallar.md](docs/kurallar.md): oyun nasıl puanlanıyor?

## Claude Code ile çalışırken

| Yaz | Ne olur? |
|---|---|
| `/kontrol` | Bütün denetimler çalışır, değişiklik baştan sona okunur |
| `/kural-degistir` | Puan ya da ceza değişikliği üç dilde sırayla yapılır |
| `/yeni-paket` | Yeni paket, katman kuralı ve testiyle açılır |
| "kod-anlatici ile Place'i anlat" | Kod, örnekle ve Türkçe anlatılır |
| "go-denetci ile incele" | Eşzamanlılık ve güvenlik incelemesi yapılır |

## Küçük sözlük

| Kelime | Anlamı |
|---|---|
| Oturum (`Session`) | Bir oyuncunun bir turdaki oyunu |
| Üçlü (`Set`) | Birlikte gelen üç parça |
| Tepsi (`Tray`) | Oyuncunun önünde duran parçalar |
| Seri (`Streak`) | Üst üste kırılan çizgi sayısı; puanı çarpar |
| Tohum (`seed`) | Parça sırasını belirleyen başlangıç sayısı |
| Koltuk (`Seat`) | Bir bağlantının odadaki yeri; kopup dönen yeni koltuk nesnesi alır |
| Lobi (`Lobby`) | Açık odaların listesi |
| Örnek (`contract`) | Üç dilin de aynı sonucu vermek zorunda olduğu kayıtlı oyun |

## İlgili proje

iOS ve Android uygulamaları: [BlockNova](https://github.com/muhammedeminalan/BlockNova)
