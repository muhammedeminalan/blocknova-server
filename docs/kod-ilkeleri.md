# Kod ilkeleri

Bu projede kod yazarken uyulan kurallar. Her maddede "neden" de yazar; nedeni kalmayan kural silinir.

## Katmanlar

Bağımlılık hep içe doğru gider. İçteki katman dıştakini tanımaz.

| Katman | Paket | Soru |
|---|---|---|
| Çekirdek | `rules` | Oyun nasıl oynanır? |
| Uygulama | `room`, `lobby` | Bir maç nasıl yürür? |
| Dış dünya | `ws`, `protocol` | Telefonla nasıl konuşulur? |
| Kurulum | `cmd/duel-server` | Parçalar nasıl birleşir? |
| Deneme | `bot`, `cmd/duelbot` | Telefon olmadan nasıl denenir? |

Kazancı: WebSocket yerine başka bir şey gelirse yalnızca `ws` değişir. Veritabanı eklenirse o da dış katmana gelir,
kurallara dokunulmaz. `internal/architecture_test.go` bunu denetler; ters yönde bir import testi kırmızı yapar.

## Temiz kod

- **Bir fonksiyon tek iş yapar.** `Place` hamleyi yönetir; seri, dağıtım ve sıkışma kendi fonksiyonundadır.
- **Ad işi anlatır.** `hasMove`, `resetStuckBoard`. `data`, `manager`, `helper`, `utils` gibi adlar kullanılmaz.
- **Kodda anlamsız sayı bulunmaz.** 250 yerine `stuckPenalty` yazar.
- **Bozuk veri kapıda durur.** `NewSession` listeyi baştan denetler, içeride kimse yeniden denetlemez.
- **Yarım iş kalmaz.** Geçersiz hamle hiçbir şeyi değiştirmez.
- **İhtiyaç doğmadan soyutlama eklenmez.** Tek uygulaması olan interface, fazladan okunacak dosyadır.

## Go ilkeleri

- **Hata bir değerdir.** Yutulmaz; `fmt.Errorf("oda kurulamadı: %w", err)` ile bağlam eklenip yukarı verilir.
  Bir hata ya log'a yazılır ya döndürülür, ikisi birden yapılmaz.
- **`panic` yalnızca programcı hatası içindir.** Telefondan gelen veri asla `panic` nedeni olamaz.
- **Interface'i kullanan taraf tanımlar.** `room` "bana mesaj gönderilebilen biri lazım" der, `ws` buna uyar.
  Testte aynı yere sahte oyuncu konur.
- **Genel değişkenle durum tutulmaz.** Bağımlılıklar kurucuya verilir, hepsi `main` içinde birleşir. Yalnızca değişmeyen
  tablolar (`patterns`, `placements`) paket düzeyindedir.
- **Her goroutine'in bir sahibi vardır.** Başlatan, nasıl biteceğini de bilir. Bitirme işareti `context` ile gelir.
- **Bellek paylaşılarak konuşulmaz, konuşarak paylaşılır.** Odanın durumu kilitle korunmaz; tek goroutine'e kanalla iletilir.
- **Az bağımlılık.** Standart kütüphane yetiyorsa paket eklenmez.

## Test

- Önce test yazılır, kaldığı görülür, sonra kod yazılır.
- Kural değişikliği ortak örneklerle, süre ve kopma `testing/synctest` ile, bozuk veri fuzz ile denenir.
- Testler her zaman `-race` ile çalışır.

## Açıklamalar

- Açıklamalar Türkçedir. Her paket, tip, fonksiyon ve sabit ne işe yaradığını söyler.
- Kodun ne yaptığı zaten okunuyorsa **neden** öyle yapıldığı yazılır.
- Kod değişince açıklaması da aynı commit'te değişir. Yanlış açıklama, olmayan açıklamadan kötüdür.
