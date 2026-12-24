---
paths:
  - "**/*_test.go"
---

# Testler

- Önce testi yaz, kaldığını gör, sonra kodu yaz.
- Test adı davranışı anlatır: `TestLateMoveIsRejected`. Üstündeki Türkçe açıklama hangi sorunu önlediğini söyler.
- Süre ve goroutine içeren testte `testing/synctest` kullan; `time.Sleep` ile bekleme.
- Hata mesajı hem çıkanı hem bekleneni yazar.
- Boş girdi testi sessizce geçirmemeli: örnek dosyası boşsa test kalsın.
- `contracts/` dosyalarını testi geçirmek için değiştirme.
