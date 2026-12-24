package rules

// size tahtanın kenarıdır: 8 satır, 8 sütun, toplam 64 hücre.
const size = 8

// board tahtanın dolu ve boş hücreleridir.
//
// Tahtada tam 64 hücre var, uint64 de tam 64 bitlik bir sayı. Bu yüzden 64 elemanlı bir dizi
// yerine tek bir sayı tutuyoruz: her bit bir hücredir, 1 dolu, 0 boş demektir.
//
// Hangi bit hangi hücre?  bit numarası = satır*8 + sütun
//
//	satır 0, sütun 0  → bit 0
//	satır 0, sütun 7  → bit 7
//	satır 1, sütun 0  → bit 8
//	satır 7, sütun 7  → bit 63
//
// Bunun kazancı: "parça buraya sığar mı?" sorusu 64 adımlık döngü yerine tek bir işlemdir.
// Parçanın rengi tutulmaz, çünkü puanı etkilemez.
type board uint64

// Kullanılan bit işlemleri:
//
//	a & b    ikisinde de 1 olan bitler      → "çakışıyor mu?"
//	a | b    en az birinde 1 olan bitler    → "parçayı tahtaya ekle"
//	a &^ b   a'dan b'deki bitleri sil       → "dolan çizgileri temizle"
//	1 << n   yalnızca n numaralı bit 1      → "n numaralı hücre"

// fits parça tahtaya sığıyorsa true döner: parçanın hücrelerinden hiçbiri dolu olmamalı.
func (b board) fits(piece board) bool {
	return b&piece == 0
}

// placing parçayı koyar, dolan satır ve sütunları siler. Yeni tahtayı ve kaç çizgi kırıldığını döner.
//
// Çizgiler hemen silinmez, önce hepsi "cleared" içinde toplanır. Sebep: bir satır ile bir sütun
// aynı anda dolabilir ve ortak bir hücreleri vardır. Satırı hemen silseydik o hücre boşalır,
// sütun artık dolu görünmez ve oyuncu ikinci çizginin puanını kaybederdi.
func (b board) placing(piece board) (result board, lineCount int) {
	filled := b | piece
	var cleared board
	for _, line := range lines {
		// Çizginin 8 hücresi de doluysa "&" sonucu çizginin kendisine eşit çıkar.
		if filled&line == line {
			cleared |= line
			lineCount++
		}
	}
	return filled &^ cleared, lineCount
}

// lines 16 çizginin hepsidir: ilk 8'i satırlar, son 8'i sütunlar.
//
// Sondaki "()" fonksiyonu hemen çalıştırır. Yani bu tablo program açılırken bir kez hesaplanır,
// her hamlede yeniden hesaplanmaz.
var lines = func() (all [2 * size]board) {
	for i := range size {
		// 0xFF ikilik düzende 11111111'dir: yan yana 8 hücre. i satır aşağı kaydırılır.
		all[i] = 0xFF << (i * size)
		// Bu sayıda her 8 bitin ilki 1'dir: ilk sütun. i sütun sağa kaydırılır.
		all[size+i] = 0x0101010101010101 << i
	}
	return all
}()

// placements her parçanın, her başlangıç hücresindeki halidir. Bu da açılışta bir kez hesaplanır.
//
//	placements["miniL"][10] → miniL'nin sol üst köşesi 10 numaralı hücredeyken kapladığı hücreler
//
// Değer 0 ise parça oradan tahtanın dışına taşıyor demektir.
var placements = func() map[string][size * size]board {
	table := make(map[string][size * size]board, len(patterns))
	for name, pattern := range patterns {
		var all [size * size]board
		for origin := range all {
			// Bit numarasından satır ve sütuna dönüş: bölüm satırı, kalan sütunu verir.
			all[origin] = pieceAt(pattern, origin/size, origin%size)
		}
		table[name] = all
	}
	return table
}()

// pieceAt çizimi, sol üst köşesi (row, col) olacak şekilde tahtaya yerleştirir. Taşıyorsa 0 döner.
func pieceAt(pattern []string, row, col int) board {
	if row+len(pattern) > size || col+len(pattern[0]) > size {
		return 0
	}
	var piece board
	for r, line := range pattern {
		for c, mark := range line {
			if mark == 'X' {
				piece |= 1 << ((row+r)*size + col + c)
			}
		}
	}
	return piece
}
