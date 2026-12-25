# Mimari

Bu belge büyük resmi anlatır. Tek tek dosyalar: [dosyalar.md](dosyalar.md), mesajlar: [protokol.md](protokol.md).

## Bir maç baştan sona

```mermaid
sequenceDiagram
  participant A as Ayşe'nin telefonu
  participant S as Sunucu
  participant B as Can'ın telefonu
  A->>S: Oda kur
  S-->>A: Kod: K7M2QX
  Note over A,B: Ayşe kodu Can'a gönderir
  B->>S: K7M2QX odasına gir
  S-->>A: Can geldi
  S-->>A: 3-2-1 ve parça listesi
  S-->>B: 3-2-1 ve parça listesi
  A->>S: Hamle 1
  S-->>A: Hamle 1 işlendi
  S-->>B: Ayşe'nin puanı ve tahtası
  Note over A,B: 2 dakika sonra
  S-->>A: Kazandın
  S-->>B: Kaybettin
```

## Üç temel fikir

**1. Sunucu hakemdir.** Telefon "puanım 500" demez, "şu parçayı şuraya koydum" der. Puanı sunucu hesaplar,
sonucu sunucu ilan eder. Böylece sahte puan gönderilemez ve iki telefon farklı sonuç göstermez.

**2. Telefon cevabı beklemez.** Aynı kurallar telefonda da olduğu için hamle ekranda hemen oynar, sunucu
arkadan onaylar. Oyuncu internet gecikmesini hissetmez.

**3. Bir odaya tek goroutine dokunur.** Her maçın kendi goroutine'i olur; hamleler, kopmalar ve süre ona bir
kanaldan sırayla gelir. Aynı veriye iki goroutine dokunmadığı için kilide de gerek kalmaz.

## Parçalar

```mermaid
flowchart TD
  T[Telefon] <--> W["ws: bağlantı ve mesajlar"]
  W --> L["lobby: kod → oda"]
  W --> R["room: bir maç"]
  L --> R
  R --> K["rules: oyun kuralları"]
```

| Paket | Tek işi | Bilmediği |
|---|---|---|
| `rules` | Hamleyi uygular, puanı hesaplar | Ağ, saat, JSON |
| `room` | Bir maçı yürütür: geri sayım, süre, sonuç | WebSocket |
| `lobby` | Oda kodu üretir, koddan odayı bulur | Oyun kuralı |
| `ws` | Telefonla konuşur, bozuk mesajı eler | Oyun kuralı |
| `protocol` | JSON mesajlarının biçimi | Bağlantı, oda |
| `bot` | Sahte oyuncu | Sunucunun içi |
| `apidocs` | Mesajların belgesini `/docs` sayfasında gösterir | Oyun, oda, bağlantı |

Oklar tek yönlüdür, hep içe doğru gider. `rules` kimseyi tanımaz; bu yüzden sunucu olmadan test edilir ve ağ kodu
değişince bozulmaz. Bu düzene "ports and adapters" (hexagonal) denir: ortada oyun, kenarlarda dış dünya.
`internal/architecture_test.go` ters yönde bir import görürse test kalır.

Yazım kuralları: [kod-ilkeleri.md](kod-ilkeleri.md)

## Neden böyle?

| Soru | Cevap |
|---|---|
| Neden veritabanı yok? | Karar (2026-12-25): ilk sürümde hiçbir şey kaydedilmez. Oda bellekte durur, maç bitince silinir. Maç geçmişi istenirse PostgreSQL eklenir |
| Neden HTTP değil WebSocket? | Rakibin puanı kendiliğinden gelmeli. HTTP'de telefon sürekli "bir şey var mı?" diye sorardı |
| Neden tek sunucu? | Odalar bellekte durur; iki oyuncunun aynı makinede buluşması en basit böyle sağlanır |
| Oyuncunun IP'si nereden bilinir? | Kod tahminini yavaşlatmak için her IP dakikada 60 kez odaya girebilir. Render'da bütün bağlantılar Render'ın kendi adresinden gelir; gerçek IP'yi Cloudflare `CF-Connecting-IP` başlığına yazar. `TRUST_PROXY=cloudflare` bu başlığı okutur. Ayar unutulursa bütün oyuncular tek IP sayılır |
| Neden `internal/`? | Bu kod bir kütüphane değil. Go, dışarıdan kullanılmasını engeller |

## Üç dil nasıl aynı kalıyor?

Aynı kurallar Swift, Kotlin ve Go'da ayrı ayrı yazılı. Biri değişir de öteki unutulursa oyuncu ekranda 500,
sunucuda 400 puan görür. Önlemi:

1. Canlıdaki iOS kodu örnek oyunlar üretir: hamleler ve her hamleden sonraki doğru sonuç.
2. Üç dilin testi de aynı dosyaları oynatır. Bir sayı bile tutmazsa test kalır.
3. Dosyaların aslı BlockNova reposundadır, burada kopyası durur. `scripts/check-contracts.sh` ikisini karşılaştırır.

Kural bilerek değişirse eski dosyalar değişmez, `contracts/duel/v2` açılır. Çünkü güncellemeyen
oyuncular bir süre daha eski kurallarla oynar.

## Ayrıntılı tasarım

Güvenlik, Docker ve yayın kararları BlockNova reposundaki tasarım belgesindedir:
`docs/superpowers/specs/2026-12-25-duello-sunucusu-design.md`. Her aşama yazıldıkça buraya taşınır.
