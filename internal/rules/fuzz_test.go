package rules

import "testing"

// FuzzPlace kuralları rastgele, saçma hamlelerle zorlar.
//
// Fuzz testinde girdileri biz yazmayız; Go milyonlarca girdi üretip programı bozmaya çalışır.
// Biz yalnızca "ne olursa olsun şunlar doğru kalmalı" deriz. Çalıştırmak için:
//
//	go test -run '^$' -fuzz FuzzPlace -fuzztime 30s ./internal/rules
//
// Bozan bir girdi bulursa onu testdata klasörüne yazar; o girdi artık kalıcı bir test olur.
func FuzzPlace(f *testing.F) {
	f.Add(uint64(2026), []byte{0, 0, 0, 1, 9, 9}) // başlangıç örneği: iki hamle
	f.Fuzz(func(t *testing.T, seed uint64, moves []byte) {
		session, err := NewSession(Sequence(seed, 120))
		if err != nil {
			t.Fatal(err)
		}
		// Her 3 bayt bir hamledir: parça, satır, sütun. int8'e çevrilince eksi sayılar da çıkar.
		for ; len(moves) >= 3; moves = moves[3:] {
			before := *session // karşılaştırmak için o anki halin kopyası
			slot, row, col := int(int8(moves[0])), int(int8(moves[1])), int(int8(moves[2]))

			if !session.Place(slot, row, col) {
				if session.board != before.board || session.score != before.score || session.tray != before.tray {
					t.Fatal("geçersiz hamle oyunu değiştirdi")
				}
				continue
			}
			if session.score < 0 {
				t.Fatalf("puan eksiye düştü: %d", session.score)
			}
			if !session.hasMove() {
				t.Fatal("oyuncu sıkışık kaldı")
			}
			for _, line := range lines {
				if session.board&line == line {
					t.Fatal("dolu çizgi silinmedi")
				}
			}
		}
	})
}
