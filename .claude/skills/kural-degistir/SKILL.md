---
name: kural-degistir
description: Puan, seri, ceza, parça şekli, parça sıklığı ya da maç süresi değişecekse izlenecek yol. Aynı kural Swift, Kotlin ve Go'da yazılı olduğu için tek yerde değiştirmek oyunu bozar.
---

# Oyun kuralını değiştirmek

Asıl kaynak BlockNova reposundaki Swift kodudur. Yayınlanmış örnekler (`contracts/duel/v1`) değişmez, çünkü
güncellemeyen oyuncular eski kurallarla oynamayı sürdürür.

1. Kullanıcıya söyle: bu değişiklik üç dili, yeni bir uygulama sürümünü ve sunucuyu ilgilendirir. Onay al.
2. BlockNova'da Swift kuralını değiştir, `DuelRules.version` değerini artır, `DuelContractTests` ile
   `contracts/duel/v2` dosyalarını üret. iOS'taki GameKit düellosu da bu kuralı kullanır; ona etkisini söyle.
3. Kotlin kuralını değiştir (`android/game`), testi yeşile getir.
4. Burada `make contracts` ile dosyaları al. Go'da yeni kuralı **eskisini silmeden** ekle.
5. Sıra: önce sunucu yayına çıkar, sonra uygulama. Tersi, yeni uygulamayı eski sunucuya bağlar.
6. Eski sürümü, onu kullanan uygulama kalmayınca ayrı bir commit'le sil.

Yalnızca parça sıklığı değişiyorsa: düelloda sırayı sunucu gönderir, uygulama güncellemesi gerekmez.
`sequence.json` yine de yeni sürüm ister.
