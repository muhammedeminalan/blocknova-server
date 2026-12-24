# Düello kuralları

Kodu: `internal/rules/session.go`

## Puan tablosu

| Ne oldu? | Puan |
|---|---|
| Parça kondu | Hücre başına 5 |
| 1 çizgi kırıldı | 100 |
| 2 çizgi birlikte | 300 |
| 3 çizgi birlikte | 600 |
| 4 çizgi birlikte | 1000 |
| Tahta tamamen boşaldı | +1000 |
| Hiçbir parça sığmıyor | −250, tahta boşalır (puan eksiye düşmez) |

**Seri çarpanı:** çizgi puanı seriyle çarpılır, en çok 8 kat. Parça koyma puanı ve boşaltma ödülü çarpılmaz.
Üst üste üç hamlede hiç çizgi kırılmazsa seri biter.

## Örnek: bir maçın ilk hamleleri

Tahta boş. Oyuncunun önünde iki tane yatay dörtlü ve bir tekli var.

| Hamle | Ne oldu? | Hesap | Toplam |
|---|---|---|---|
| Dörtlü → satır 0, sütun 0 | Çizgi yok | 4 × 5 | 20 |
| Dörtlü → satır 0, sütun 4 | Satır doldu, tahta boşaldı, seri 1 | 4 × 5 + 100 × 1 + 1000 | 1140 |
| Tekli → satır 5, sütun 0 | Çizgi yok, seri sürüyor | 1 × 5 | 1145 |

## Sık karışan noktalar

- **Satır ve sütun aynı anda dolarsa** ortak hücre bir kez silinir ama iki çizginin de puanı verilir.
- **Seri önce artar, puan sonra yazılır.** İlk kırılmada çarpan 1'dir, ikincide 2.
- **Yeni üçlü gelir, sonra sıkışma aranır.** Yeni parçalar da sığmayabilir.
- **Geçersiz hamle hiçbir şeyi değiştirmez.** Seri sayacını bile ilerletmez.

## İki oyuncu neden aynı parçaları görür?

Sunucu her tur için bir tohum seçer ve sırayı bir kez üretir (`Sequence`). İki telefona da aynı liste gider.
Tek kişilik oyunda parçalar tahtaya göre seçilir ve hep sığar; burada iki tahta farklı olduğu için bu söz verilemez.
Sıkışınca oyunun bitmeyip tahtanın boşalmasının nedeni budur.
