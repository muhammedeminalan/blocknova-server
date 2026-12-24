---
paths:
  - "**/*.go"
---

# Go kodu

- Her paket, tip, fonksiyon, sabit ve paket düzeyi değişkenin Türkçe açıklaması olur; dışarı açık olmayanlar da.
- Açıklama önce ne işe yaradığını, sonra **neden** öyle yapıldığını söyler. Bit işlemi, kanal, `context`, kilit gibi
  zor yerlerde küçük bir örnek ver. `i++` gibi satırları açıklama.
- Hata yutulmaz: `fmt.Errorf("ne yapılırken: %w", err)`. Ya log'a yaz ya döndür, ikisini birden yapma.
- Interface'i kullanan paket tanımlar ve ikinci bir uygulaması (çoğunlukla testteki sahtesi) varsa ekler.
- Bağımlılık kurucuya verilir. `init()` ve değişen paket düzeyi değişken kullanma.
- Her goroutine'i başlatan, `context` ile nasıl biteceğini de yazar.
- `context.Context` ilk parametredir ve struct içinde saklanmaz.
- `utils`, `helper`, `common`, `manager` adlı paket ya da tip açma.
