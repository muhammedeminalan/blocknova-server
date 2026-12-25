# Yük testi

Soru: Sunucu aynı anda kaç oyuncuyu kaldırır?

## Nasıl ölçüldü (25 Aralık 2026)

Sunucu, Mac'teki Docker'da Render'ın ücretsiz planı kadar kısıldı: 0,1 işlemci, 512 MB bellek.
`cmd/duelload` her odada iki botla gerçek bir maç oynattı: 2 saniyede bir hamle, 30 saniyelik maç.

| Oyuncu | İşlemci | Tamamlanan maç | Hamle cevabı (%95) | Hamle cevabı (%99) | Bellek |
|---|---|---|---|---|---|
| 200 | 0,1 | 100 / 100 | 2 ms | 3 ms | 20 MB |
| 500 | 0,1 | 250 / 250 | 2 ms | 4 ms | 43 MB |
| 1000 | 0,1 | 500 / 500 | 3 ms | 43 ms | 81 MB |
| 2000 | 0,1 | 1000 / 1000 | 193 ms | 424 ms | 152 MB |
| 3000 | 0,1 | 1500 / 1500 | 1,3 sn | 2,3 sn | 230 MB |
| 500 | 0,05 | 250 / 250 | 2 ms | 33 ms | 43 MB |
| 1000 | 0,05 | 500 / 500 | 193 ms | 777 ms | 83 MB |
| 1500 | 0,05 | 743 / 750, 121 kopma | 2 sn | 4,4 sn | 127 MB |

0,05 işlemci satırları, Render'ın işlemcisi Mac'inkinin yarı hızındaysa ne olacağını gösterir.
"%95": hamlelerin %95'i bu süreden kısa sürede cevap aldı.

## Canlı sunucuda

Render'daki sunucuda (Oregon, ücretsiz plan) aynı anda tam 2 dakikalık 50 maç oynandı: 100 oyuncu.
50 maçın hepsi tamamlandı, hiç kopma olmadı. Hamle cevabı: ortanca 68 ms, %95 73 ms, %99 233 ms.
Canlıda daha fazlası denenmedi; gerçek oyuncular etkilenebilirdi.

## Sonuç

- İlk dolan işlemcidir, bellek değil.
- Tam 2 dakikalık 50 maç 2,3 MB veri gönderdi: maç başına yaklaşık 45 KB.

## Sınırları

- Bu ölçüm sunucunun gücünü gösterir. Render'ın ağı ve şifreleme (TLS) dahil değildir.
- Botlar kopmaz ve ağları hızlıdır; gerçek telefonlar daha düzensizdir.
- Üç deneme aynı anda, 2 çekirdekli Docker'da çalıştı; sayılar birkaç milisaniye oynayabilir.

## Kendin dene

Bir terminalde `TRUST_PROXY=true make run`, diğerinde `make load rooms=200`.
`TRUST_PROXY=true` gerekir: bot program her oyuncuya ayrı IP uydurur, yoksa giriş sınırına takılır.
