package rules

// Sequence bir turun parça sırasını üretir: count tane üçlü.
//
// seed (tohum) sıranın başlangıç sayısıdır. Aynı tohum her zaman aynı sırayı verir. Sunucu her tur
// için rastgele bir tohum seçer, sırayı bir kez üretir ve İKİ oyuncuya da gönderir. Böylece kimse
// "ona kolay parça geldi" diyemez.
//
// Neden Go'nun math/rand paketi değil? Çünkü iOS'taki SharedPieceSequence.swift ile aynı sonucu
// vermeli ve Go sürümü değişince değişmemeli. Hesap bu yüzden elle yazılıdır.
func Sequence(seed uint64, count int) []Set {
	sets := make([]Set, count)
	for i := range sets {
		for filled := 0; filled < traySize; {
			name := nextName(&seed)
			// Bir üçlüde aynı parça iki kez gelmez. Aynısı çıkarsa atılır, yenisi çekilir.
			if name == sets[i][0] || name == sets[i][1] {
				continue
			}
			sets[i][filled] = name
			filled++
		}
	}
	return sets
}

// nextName ağırlıklara göre bir parça seçer.
//
// Bir çarkıfelek düşün: her parçanın dilimi, ağırlığı kadar geniştir. target çarkın durduğu
// yerdir. Dilimleri sırayla çıkarırız; sayı eksiye düştüğü anda doğru dilimdeyizdir.
func nextName(state *uint64) string {
	target := int(splitMix64(state) % uint64(totalWeight))
	for _, w := range weights {
		target -= w.weight
		if target < 0 {
			return w.name
		}
	}
	// target toplamdan küçük olduğu için buraya gelinemez. Gelinirse kod yanlış demektir.
	panic("rules: ağırlıkların toplamı yanlış")
}

// splitMix64 bilinen, küçük bir rastgele sayı üretecidir. Sabit sayılar yöntemin tanımından gelir,
// değiştirilmez. Taşan bitlerin atılması hata değildir, yöntem buna dayanır.
//
// state işaretçidir (*uint64), çünkü her çağrı durumu ilerletir; sıradaki çağrı kaldığı yerden sürer.
func splitMix64(state *uint64) uint64 {
	*state += 0x9E3779B97F4A7C15
	z := *state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// weights parçaların gelme sıklığıdır. Sayı büyüdükçe parça sık gelir.
//
// Düelloda parçanın sığacağı garanti edilemez, bu yüzden küçük parçalar öndedir ve en büyükler
// (square4x4 gibi) hiç gelmez.
//
// DİKKAT: satırların sırası da önemlidir. Yer değiştirirlerse aynı tohum başka parça verir.
var weights = []struct {
	name   string
	weight int
}{
	{"single", 4}, {"horizontal2", 7}, {"vertical2", 7},
	{"horizontal3", 10}, {"vertical3", 10}, {"horizontal4", 6}, {"vertical4", 6},
	{"horizontal5", 3}, {"vertical5", 3},
	{"square2x2", 10}, {"rect2x3", 4}, {"rect3x2", 4}, {"square3x3", 3},
	{"miniL", 5}, {"miniJ", 5}, {"miniLUp", 5}, {"cornerShape", 5},
	{"lShape", 2}, {"jShape", 2}, {"lShapeUp", 2}, {"lShapeUpLeft", 2},
	{"lFlat", 2}, {"jFlat", 2}, {"lFlatDown", 2}, {"jFlatDown", 2},
	{"tUp", 2}, {"tDown", 2}, {"tLeft", 2}, {"tRight", 2},
	{"sShape", 1}, {"zShape", 1}, {"sVertical", 1}, {"zVertical", 1},
	{"diagonal2Down", 1}, {"diagonal2Up", 1},
}

// totalWeight bütün ağırlıkların toplamıdır; çarkın çevresi.
var totalWeight = func() (sum int) {
	for _, w := range weights {
		sum += w.weight
	}
	return sum
}()
