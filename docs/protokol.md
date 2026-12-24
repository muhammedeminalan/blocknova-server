# Protokol

Telefon ile sunucu `ws://…/v1/duel` adresinde JSON mesajlarla konuşur. Kodu: `internal/protocol/protocol.go`.
Android karşılığı: BlockNova reposunda `DuelMessages.kt`.

Tarayıcıda okumak için: sunucu çalışırken `/docs`, örneğin <http://localhost:8080/docs>.

**Kural:** değeri sıfır, boş ya da `false` olan alan hiç gönderilmez. Okuyan taraf eksik alanı sıfır sayar.

## Telefon → sunucu

| `type` | Alanlar | Ne zaman? |
|---|---|---|
| `create` | `proto`, `rules`, `name` | İlk mesaj: oda kur |
| `join` | `proto`, `rules`, `name`, `code` | İlk mesaj: koda katıl |
| `resume` | `proto`, `rules`, `code`, `token` | İlk mesaj: kopmuştum, geri döndüm |
| `ready` | – | `check` sorusuna cevap |
| `move` | `round`, `seq`, `slot`, `row`, `col`, `score`, `board` | Her hamlede |
| `done` | `round`, `seq` | Sürem bitti; `seq` son hamlemin numarası |
| `rematch` | – | Tekrar oynamak istiyorum |
| `leave` | – | Çıkıyorum, geri dönmeyeceğim |

`score` ve `board` telefonun kendi hesabıdır. Sunucu bunları kullanmaz, kendi hesabıyla **karşılaştırır**.
Tutmazsa maç sayılmaz.

## Sunucu → telefon

| `type` | Alanlar | Anlamı |
|---|---|---|
| `room` | `code`, `token`, `expiresMs` | Odadasın |
| `opponent` | `name`, `connected`, `left` | Rakibin durumu |
| `check` | – | Orada mısın? Oyuncu ekrandaysa `ready` de |
| `start` | `round`, `countdownMs`, `durationMs`, `pieces` | Tur başlıyor |
| `ack` | `seq` | Bu numaraya kadar bütün hamlelerini aldım |
| `progress` | `score`, `board` | Rakibin puanı ve tahtası |
| `result` | `outcome`, `score`, `opponentScore`, `reason` | Sonuç: `won`, `lost`, `draw`, `void` |
| `rematch` | – | Rakibin tekrar oynamak istiyor |
| `closed` | `reason` | Oda kapandı |
| `error` | `reason` | Odaya girilemedi |

`board` 16 haneli onaltılık metindir. Her bit bir hücredir: bit = satır × 8 + sütun.

## Örnek: bir maçın başı

```text
Ayşe  → {"type":"create","proto":1,"rules":1,"name":"Ayşe"}
Ayşe  ← {"type":"room","code":"K7M2QX","token":"…","expiresMs":600000}

Can   → {"type":"join","proto":1,"rules":1,"name":"Can","code":"K7M2QX"}
Can   ← {"type":"room","code":"K7M2QX","token":"…"}
ikisi ← {"type":"opponent","name":"…","connected":true}
ikisi ← {"type":"check"}
ikisi → {"type":"ready"}
ikisi ← {"type":"start","round":1,"countdownMs":3000,"durationMs":120000,"pieces":[…]}

Ayşe  → {"type":"move","round":1,"seq":1,"row":3,"score":5,"board":"0000000001000000"}
Ayşe  ← {"type":"ack","seq":1}
Can   ← {"type":"progress","score":5,"board":"0000000001000000"}
```

## Kopunca ne olur?

1. Telefon oynamayı sürdürür, onaylanmayan hamleleri saklar ve saniyede bir yeniden bağlanmayı dener.
2. Bağlanınca `resume` der. `token` odaya girerken aldığı gizli anahtardır.
3. Sunucu `ack` ile nerede kaldığını söyler. Telefon yalnızca ondan sonraki hamleleri yollar.
4. Aynı hamle iki kez gelirse ikincisi sayılmaz; `seq` bunun içindir.

| Ne zaman koptu? | Sonuç |
|---|---|
| Arkadaşını beklerken | Oda 10 dakika bekler |
| Oyunda, 10 saniyede döndü | Hiçbir şey kaybolmaz |
| Oyunda, 10 saniyede dönmedi | Rakibi kazanır |
| İkisi birden koptu, dönmedi | Maç sayılmaz |
| Sonuçtan sonra | 60 saniye içinde dönerse sonucu görür, tekrar oynayabilir |

## Sınırlar

| Sınır | Değer |
|---|---|
| Mesaj boyu | 1 KB |
| Mesaj hızı | Saniyede 10, bir anda en çok 60 |
| Odaya girme denemesi | Bir IP'den dakikada 60 |
| Ad | 20 karakter |
