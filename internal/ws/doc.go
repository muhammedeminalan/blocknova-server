// Package ws telefonlarla WebSocket üzerinden konuşur. Oyunun kurallarını bilmez.
//
// İşi iki yönlü çeviridir:
//
//	telefondan gelen JSON  → denetle → room.Seat yöntemi (Move, Leave...)
//	odadan gelen room.Event → JSON   → telefona gönder
//
// İnternetten gelen hiçbir şeye güvenilmez. Bozuk, büyük, çok sık ya da zamansız mesaj burada
// durur; oda yalnızca düzgün biçimli veri görür.
//
// Her bağlantıda üç goroutine çalışır:
//
//   - okuyan: gelen mesajları sırayla işler (Handler'ın kendisi)
//   - yazan:  kuyruktaki mesajları telefona yollar (conn.write)
//   - ping:   5 saniyede bir "hâlâ orada mısın?" diye yoklar (conn.ping)
//
// Biri biterse ortak context iptal edilir, diğerleri de biter.
//
// # Dosyalar
//
//   - handler.go: bağlantıyı kabul eder, odaya sokar, mesajları okur
//   - conn.go:    yazma kuyruğu ve ping
//   - encode.go:  room.Event → JSON
//   - limit.go:   hız sınırları
package ws
