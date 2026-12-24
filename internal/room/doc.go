// Package room tek bir maçı baştan sona yürütür: bekleme, 3-2-1, oyun, sonuç, tekrar.
//
// # Bu paket neyi bilmez?
//
// WebSocket'i ve JSON'u bilmez. Telefona bir şey söyleyeceği zaman Link'e bir Event verir;
// bunun nasıl gönderildiği ws paketinin işidir. Testlerde Link yerine sahte bir oyuncu konur.
//
// # En önemli kural: odaya tek goroutine dokunur
//
// Her odanın bir goroutine'i vardır (Run). Hamle, kopma, çıkış... hepsi bir kanala iş olarak
// bırakılır, bu goroutine işleri SIRAYLA yapar:
//
//	Ayşe'nin bağlantısı ──┐
//	Can'ın bağlantısı  ───┼──► inbox kanalı ──► Run ──► odanın verisi
//	                      │
//	süre dolması  ────────┘
//
// Aynı veriye iki goroutine aynı anda dokunamadığı için kilide (mutex) gerek kalmaz.
//
// # Maçın aşamaları
//
//	waiting → checking → countdown → playing → finishing → finished
//	   ▲          │                                            │
//	   └──────────┘                    tekrar oynanırsa countdown'a döner
//
// # Dosyalar
//
//   - room.go:   oda, goroutine'i ve süreler
//   - match.go:  maçın kuralları: hamle, kopma, sonuç
//   - seat.go:   bir bağlantının odadaki koltuğu; dışarıdan çağrılan yöntemler
//   - event.go:  odanın telefona söyledikleri
package room
