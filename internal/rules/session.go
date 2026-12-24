package rules

import (
	"errors"
	"fmt"
	"math/bits"
)

// Version kuralların sürümüdür. Puan, ceza ya da parça sırası değişirse artırılır.
// Kural sürümü farklı iki uygulama birbiriyle eşleştirilmez.
const Version = 1

const (
	// traySize oyuncunun önündeki parça sayısıdır. Üçü de bitince yeni üçlü gelir.
	traySize = 3

	// pointsPerCell konan her hücrenin puanıdır. 4 hücrelik parça 20 puan eder.
	pointsPerCell = 5

	// boardClearBonus tahtayı tamamen boşaltmanın ödülüdür.
	boardClearBonus = 1000

	// maxMultiplier seri çarpanının üst sınırıdır. Sınır olmasaydı uzun bir seri maçı tek başına bitirirdi.
	maxMultiplier = 8

	// streakGraceMoves: üst üste bu kadar hamlede hiç çizgi kırılmazsa seri biter.
	streakGraceMoves = 3

	// stuckPenalty hiçbir parça sığmayınca kesilen puandır. Düelloda oyun bitmez; tahta boşalır, ceza düşer.
	stuckPenalty = 250
)

// Set birlikte dağıtılan üç parçanın adıdır. Boş metin, o yerdeki parçanın kullanıldığını gösterir.
type Set [traySize]string

// Session bir oyuncunun bir turdaki oyunudur. Her maçta iki tane olur, birbirlerini bilmezler.
//
// Aynı anda birden çok goroutine'den kullanılamaz, içinde kilit yoktur. Buna gerek de yok:
// bir maça ait her şeye yalnızca o maçın odası dokunacak.
type Session struct {
	sets  []Set // dağıtılacak bütün üçlüler; iki oyuncuda da aynıdır
	dealt int   // şimdiye kadar kaç üçlü dağıtıldı

	board  board
	tray   Set // oyuncunun önündeki parçalar
	score  int
	streak int // üst üste kaç kırılma oldu; puan çarpanını belirler

	movesSinceClear int // son kırılmadan beri kaç hamle yapıldı
}

// NewSession boş tahtayla yeni oyun başlatır ve ilk üçlüyü dağıtır.
//
// Liste boşsa ya da içinde tanınmayan bir parça varsa hata döner. Bunu baştan denetlemek,
// maçın ortasında beklenmedik bir durumla karşılaşmaktan iyidir.
func NewSession(sets []Set) (*Session, error) {
	if len(sets) == 0 {
		return nil, errors.New("parça listesi boş")
	}
	for _, set := range sets {
		for _, name := range set {
			if _, known := placements[name]; !known {
				return nil, fmt.Errorf("bilinmeyen parça: %q", name)
			}
		}
	}
	session := &Session{sets: sets}
	session.deal()
	return session, nil
}

// Score oyuncunun puanıdır.
func (s *Session) Score() int { return s.score }

// Streak üst üste kaç kırılma olduğudur.
func (s *Session) Streak() int { return s.streak }

// Board tahtanın dolu hücreleridir. Bit sırası için board tipine bak.
func (s *Session) Board() uint64 { return uint64(s.board) }

// Tray oyuncunun önündeki parçalardır.
func (s *Session) Tray() Set { return s.tray }

// Place bir hamleyi baştan sona uygular. slot önündeki kaçıncı parça olduğudur (0, 1, 2);
// row ve col parçanın sol üst köşesinin geleceği hücredir.
//
// Hamle geçersizse false döner ve HİÇBİR ŞEY değişmez. Bu değerler internetten geldiği için
// hiçbirine güvenilmez; eksi ya da çok büyük sayı gelse bile program çökmemelidir.
//
// Adımların sırası önemlidir, iOS'taki sırayla aynıdır:
//
//  1. Parça konur, dolan çizgiler silinir.
//  2. Seri güncellenir.
//  3. Puan yazılır.
//  4. Üç parça da bittiyse yenileri gelir.
//  5. Hiçbir parça sığmıyorsa tahta boşalır, ceza düşer.
func (s *Session) Place(slot, row, col int) bool {
	if slot < 0 || slot >= traySize || row < 0 || row >= size || col < 0 || col >= size {
		return false
	}
	// Parça daha önce kullanıldıysa adı boştur. Go'da map'te olmayan anahtar sıfır değer verir,
	// yani piece 0 çıkar. Tahtadan taşan parça da 0'dır; ikisi birlikte burada elenir.
	piece := placements[s.tray[slot]][row*size+col]
	if piece == 0 || !s.board.fits(piece) {
		return false
	}

	// 1. Buradan sonra hamle geçerlidir.
	s.tray[slot] = ""
	var lineCount int
	s.board, lineCount = s.board.placing(piece)

	// 2 ve 3. Seri puandan ÖNCE güncellenir: ilk kırılmada seri 1 olur ve çarpan 1'dir.
	s.updateStreak(lineCount > 0)
	cellCount := bits.OnesCount64(uint64(piece)) // kaç bit 1? = parça kaç hücre?
	s.score += cellCount*pointsPerCell + linePoints(lineCount)*s.multiplier()
	if lineCount > 0 && s.board == 0 {
		// Ödül çarpanla çarpılmaz.
		s.score += boardClearBonus
	}

	// 4. Set{} üç boş metindir: önünde parça kalmadı demek.
	if s.tray == (Set{}) {
		s.deal()
	}

	// 5. Yeni parçalar geldikten SONRA bakılır, çünkü yeni parçalar da sığmayabilir.
	if !s.hasMove() {
		s.resetStuckBoard()
	}
	return true
}

// linePoints aynı anda kırılan çizgilerin puanıdır: 1 → 100, 2 → 300, 3 → 600, 4 → 1000.
// Çizgileri birlikte kırmak, tek tek kırmaktan daha kazançlıdır.
func linePoints(count int) int {
	return 100 * count * (count + 1) / 2
}

// multiplier serinin puan çarpanıdır: en az 1, en çok maxMultiplier.
func (s *Session) multiplier() int {
	return min(max(1, s.streak), maxMultiplier)
}

// deal sıradaki üçlüyü oyuncunun önüne koyar. Liste biterse "%" sayesinde başa dönülür.
func (s *Session) deal() {
	s.tray = s.sets[s.dealt%len(s.sets)]
	s.dealt++
}

// updateStreak seriyi her hamleden sonra günceller. Kırılma seriyi uzatır; kırılmasız
// geçen ilk iki hamle affedilir, üçüncüsü seriyi bitirir.
func (s *Session) updateStreak(didClear bool) {
	if didClear {
		s.streak++
		s.movesSinceClear = 0
		return
	}
	s.movesSinceClear++
	if s.movesSinceClear >= streakGraceMoves {
		s.streak = 0
	}
}

// hasMove öndeki parçalardan en az biri tahtada bir yere sığıyorsa true döner.
func (s *Session) hasMove() bool {
	for _, name := range s.tray {
		for _, piece := range placements[name] {
			if piece != 0 && s.board.fits(piece) {
				return true
			}
		}
	}
	return false
}

// resetStuckBoard oyuncu sıkışınca tahtayı boşaltır ve cezayı keser. Parçalar değişmez;
// hepsi boş tahtaya sığar. Puan sıfırın altına inmez.
func (s *Session) resetStuckBoard() {
	s.board = 0
	s.score = max(0, s.score-stuckPenalty)
	s.streak = 0
	s.movesSinceClear = 0
}
