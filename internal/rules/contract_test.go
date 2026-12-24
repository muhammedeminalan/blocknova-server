package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Bu dosya en önemli testtir: Go kuralları iOS'takiyle aynı mı?
//
// contracts/duel/v1 içindeki örnekleri canlıdaki Swift kodu üretti. Aynı hamleleri burada oynatıyoruz;
// her hamleden sonra skor, seri, tahta ve parçalar birebir aynı çıkmalı.

// load örnek dosyasını okuyup into'nun gösterdiği değişkene doldurur.
func load(t *testing.T, name string, into any) {
	t.Helper() // hata olursa bu satırı değil, load'u çağıran satırı göster
	data, err := os.ReadFile(filepath.Join("..", "..", "contracts", "duel", "v1", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func TestGamesMatchTheContract(t *testing.T) {
	var games []struct {
		Name   string
		Pieces []Set
		Moves  []struct {
			Slot, Row, Col int    // yapılan hamle
			Valid          bool   // buradan sonrası beklenen sonuç
			Score, Streak  int    //
			Board          string // 16 haneli onaltılık sayı
			Tray           Set    // JSON'daki null, Go'da boş metin olur
		}
	}
	load(t, "games.json", &games)
	if len(games) == 0 {
		t.Fatal("örnek yok") // boş dosya testi sessizce geçirmesin
	}
	for _, game := range games {
		t.Run(game.Name, func(t *testing.T) {
			session, err := NewSession(game.Pieces)
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range game.Moves {
				if valid := session.Place(want.Slot, want.Row, want.Col); valid != want.Valid {
					t.Fatalf("hamle %d: geçerli = %v, beklenen %v", i, valid, want.Valid)
				}
				board := fmt.Sprintf("%016x", session.Board())
				if session.Score() != want.Score || session.Streak() != want.Streak ||
					board != want.Board || session.Tray() != want.Tray {
					t.Fatalf("hamle %d: skor %d, seri %d, tahta %s, parçalar %q; beklenen %+v",
						i, session.Score(), session.Streak(), board, session.Tray(), want)
				}
			}
		})
	}
}

func TestSequencesMatchTheContract(t *testing.T) {
	var cases []struct {
		Seed string // 16 haneli onaltılık sayı
		Sets []Set
	}
	load(t, "sequence.json", &cases)
	if len(cases) == 0 {
		t.Fatal("örnek yok")
	}
	for _, c := range cases {
		seed, err := strconv.ParseUint(c.Seed, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		for i, got := range Sequence(seed, len(c.Sets)) {
			if got != c.Sets[i] {
				t.Fatalf("tohum %s, üçlü %d: %q, beklenen %q", c.Seed, i, got, c.Sets[i])
			}
		}
	}
}

// Bozuk parça listesi maç başlamadan reddedilmeli.
func TestBadPieceListsAreRejected(t *testing.T) {
	for _, sets := range [][]Set{
		nil,                             // hiç parça yok
		{{"single", "single", "yok"}},   // tanınmayan ad
		{{"single", "", "horizontal2"}}, // eksik parça
	} {
		if _, err := NewSession(sets); err == nil {
			t.Errorf("%q kabul edildi", sets)
		}
	}
}
