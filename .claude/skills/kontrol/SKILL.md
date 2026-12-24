---
name: kontrol
description: Bir işi bitti saymadan, commit atmadan ya da PR açmadan önce bütün denetimleri çalıştırır ve sonucu yorumlar. "Bitti mi", "kontrol et", "commit at" denince kullan.
---

# Bitirmeden önce kontrol

1. `make check` çalıştır.
2. Kalan adım varsa nedenini bul ve düzelt. Testi silmek, atlamak ya da `contracts/` dosyasını değiştirmek düzeltme değildir.
3. `git diff` ile değişikliği baştan sona oku:
   - Yeni her tip, fonksiyon ve sabitin Türkçe açıklaması var mı?
   - Değişen kodun eski açıklaması hâlâ doğru mu?
   - `README.md` ve `docs/` hâlâ doğru mu? Aşama tablosu güncel mi?
4. Goroutine, kanal ya da kilit değiştiyse `go-denetci` agent'ına incelet.
5. Sonucu komutun gerçek çıktısıyla bildir. Çalıştırmadığın denetimi "geçti" diye yazma.

"Örnekler BlockNova ile aynı mı" adımı, dosyalar BlockNova'nın `main` dalına girene kadar kalır; bu beklenir.
