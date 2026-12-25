# BlockNova düello sunucusu

BlockNova'daki 1v1 düello için Go servisi. Davet eden oda kurar, arkadaşı kodu girince doğrudan odaya düşer.
Sunucu hakemdir: telefon hamleyi gönderir, puanı ve sonucu sunucu belirler.

## Komutlar

- `make run`: sunucuyu yerelde başlatır; `make bot`: iki botla maç yapar
- `make test`: hızlı testler
- `make check`: CI'daki denetimlerin yereldeki hali. **İş bitti demeden önce çalıştır.**
- `make contracts`: örnek oyunları yan klasördeki BlockNova'dan kopyalar

## Nerede ne var?

- `internal/rules`: oyun kuralları. Saf kod; saat, ağ, rastgelelik ve log yok.
- `internal/room`: bir maçın akışı. `internal/lobby`: kod → oda. `internal/ws`: telefonla konuşma.
- `internal/protocol`: JSON mesajları. Alan adı değişirse eski uygulamalar bozulur;
  `internal/apidocs/asyncapi.json` ve `docs/protokol.md` ile birlikte değişir.
- `internal/bot`, `cmd/duelbot`: sahte oyuncu. `cmd/duelload`: yük testi. `cmd/duel-server`: sunucunun kendisi.
- Dosya dosya görevler: `docs/dosyalar.md`. Yeni dosya eklenince oraya da yazılır.
- `contracts/duel/v1`: iOS'un ürettiği örnek oyunlar. **Elle değiştirme.** Test kalıyorsa hata kodda aranır.

## Değişmez kurallar

- Bağımlılık içe doğru gider: `ws → lobby → room → rules`. `internal/architecture_test.go` denetler; testi susturmak
  için `allowed` listesini gevşetme.
- Telefondan gelen hiçbir veri `panic`'e yol açamaz.
- Bir odanın durumuna yalnızca o odanın goroutine'i dokunur.
- Puan, ceza ya da parça sırası değişikliği üç dili birden ilgilendirir: önce `kural-degistir` skill'i.
- Yeni dış bağımlılık eklemeden önce sor. Onaylı olanlar: `coder/websocket`, `prometheus/client_golang`.
- Repo herkese açık olabilir: şifre, anahtar, IP adresi yazılmaz.
- GitHub'a gönderme ve canlıya çıkma kullanıcının onayıyla olur.

## Dil

Kullanıcı Go öğreniyor ve kodu okuyarak anlamak istiyor. Açıklamalar, belgeler ve commit mesajları Türkçedir;
paket, tip ve fonksiyon adları İngilizcedir. Ayrıntı: `docs/kod-ilkeleri.md`.

Commit biçimi: `<tür>: <kısa Türkçe açıklama>` (`feat`, `fix`, `refactor`, `test`, `docs`, `ci`, `chore`).
