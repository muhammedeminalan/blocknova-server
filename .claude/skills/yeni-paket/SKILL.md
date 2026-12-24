---
name: yeni-paket
description: internal/ altına yeni Go paketi açarken (room, lobby, ws ya da başka) izlenecek adımlar. Katman kuralını, açıklamaları ve testleri eksiksiz kurar.
---

# Yeni paket açmak

1. Tek cümleyle yaz: bu paket ne yapar, neyi bilmez? Cümlede "ve" gerekiyorsa büyük olasılıkla iki pakettir.
2. `docs/mimari.md` tablosunda yeri var mı bak. Yoksa önce kullanıcıyla konuş.
3. `internal/architecture_test.go` içindeki `allowed` listesine ekle: hangi iç paketleri kullanabilir?
4. `doc.go` yaz: ne yapar, neyi bilmez, neden var, dosyaları. Örnek: `internal/rules/doc.go`.
5. Önce testini yaz, sonra kodunu.
6. `docs/dosyalar.md`, `docs/mimari.md` ve `README.md` dosyalarına ekle.
7. `kontrol` skill'ini çalıştır.
