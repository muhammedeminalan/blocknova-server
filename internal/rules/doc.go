// Package rules, 1v1 düellonun oyun kurallarıdır: tahta, parçalar, puan, seri ve ceza.
//
// # Bu paket neyi bilmez?
//
// Ağı, saati, odayı ve JSON'u bilmez. "3 numaralı parça şuraya kondu" denir, o da puanı hesaplar.
// Böyle olduğu için internet olmadan, milisaniyeler içinde test edilebilir.
//
// # Neden sunucuda da kural var?
//
// Telefon kendi puanını kendisi söyleseydi, değiştirilmiş bir uygulama "10 milyon puanım var" diyebilirdi.
// Burada telefon yalnızca hamlesini söyler, puanı sunucu hesaplar.
//
// # Aynı kurallar üç yerde yazılı
//
//   - Swift:  BlockNova reposu, BlockNova/Game (asıl kaynak, canlıdaki iOS uygulaması)
//   - Kotlin: BlockNova reposu, android/game
//   - Go:     bu paket
//
// Üçünün aynı kaldığını contracts/duel/v1 içindeki örnek oyunlar kanıtlar (bkz. contract_test.go).
//
// # Dosyalar
//
//   - shapes.go:   parçaların çizimleri
//   - board.go:    tahta ve bit işlemleri
//   - session.go:  bir oyuncunun oyunu, hamle ve puan
//   - sequence.go: iki oyuncuya verilecek ortak parça sırası
package rules
