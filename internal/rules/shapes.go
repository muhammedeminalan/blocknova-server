package rules

// patterns bütün parçaların çizimidir: parça adı → satır satır görüntüsü.
//
// "X" dolu hücre, "." boş hücredir. Örneğin miniL şöyle görünür:
//
//	X.
//	XX
//
// Adlar ve çizimler BlockNova'daki BlockShape.swift ile birebir aynıdır. Adlar telefona da
// gönderilir; burada bir ad değişirse telefon parçayı tanımaz.
var patterns = map[string][]string{
	// Tek hücre. İkisi aynı şekildir; uygulamada yalnızca renkleri farklıdır.
	"single":     {"X"},
	"singleGold": {"X"},

	// Yatay çubuklar. Sondaki sayı uzunluktur.
	"horizontal2": {"XX"},
	"horizontal3": {"XXX"},
	"horizontal4": {"XXXX"},
	"horizontal5": {"XXXXX"},

	// Dikey çubuklar.
	"vertical2": {"X", "X"},
	"vertical3": {"X", "X", "X"},
	"vertical4": {"X", "X", "X", "X"},
	"vertical5": {"X", "X", "X", "X", "X"},

	// Dolu dikdörtgenler. Adlarda önce satır, sonra sütun sayısı yazar.
	"square2x2": {"XX", "XX"},
	"rect2x3":   {"XXX", "XXX"},
	"rect3x2":   {"XX", "XX", "XX"},
	"square3x3": {"XXX", "XXX", "XXX"},
	"square4x4": {"XXXX", "XXXX", "XXXX", "XXXX"},
	"rect3x4":   {"XXXX", "XXXX", "XXXX"},
	"rect4x3":   {"XXX", "XXX", "XXX", "XXX"},

	// Küçük köşeler: 3 hücre.
	"miniL":       {"X.", "XX"},
	"miniJ":       {".X", "XX"},
	"miniLUp":     {"XX", "X."},
	"cornerShape": {"XX", ".X"},

	// L ve J harfleri: dik duranlar.
	"lShape":       {"X.", "X.", "XX"},
	"jShape":       {".X", ".X", "XX"},
	"lShapeUp":     {"XX", "X.", "X."},
	"lShapeUpLeft": {"XX", ".X", ".X"},
	"lShape4":      {"X.", "X.", "X.", "XX"},
	"jShape4":      {".X", ".X", ".X", "XX"},

	// L ve J harfleri: yatık duranlar.
	"lFlat":     {"X..", "XXX"},
	"jFlat":     {"..X", "XXX"},
	"lFlatDown": {"XXX", "X.."},
	"jFlatDown": {"XXX", "..X"},

	// T harfi. Ad, çıkıntının baktığı yönü söyler.
	"tUp":    {".X.", "XXX"},
	"tDown":  {"XXX", ".X."},
	"tLeft":  {".X", "XX", ".X"},
	"tRight": {"X.", "XX", "X."},

	// S ve Z harfleri.
	"sShape":    {".XX", "XX."},
	"zShape":    {"XX.", ".XX"},
	"sVertical": {"X.", "XX", ".X"},
	"zVertical": {".X", "XX", "X."},

	// Büyük köşeler: 3x3'lük alanın iki kenarı. Ad, köşenin yerini söyler.
	"bigCornerTopLeft":     {"XXX", "X..", "X.."},
	"bigCornerTopRight":    {"XXX", "..X", "..X"},
	"bigCornerBottomLeft":  {"X..", "X..", "XXX"},
	"bigCornerBottomRight": {"..X", "..X", "XXX"},

	// Çaprazlar. Hücreler birbirine yalnızca köşeden değer.
	"diagonal2Down": {"X.", ".X"},
	"diagonal2Up":   {".X", "X."},
	"diagonal3Down": {"X..", ".X.", "..X"},
	"diagonal3Up":   {"..X", ".X.", "X.."},
}
