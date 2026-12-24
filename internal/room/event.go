package room

import (
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// Link odanın bir telefona giden yoludur.
//
// Interface burada, yani KULLANAN tarafta tanımlı. ws paketi buna uyan gerçek bağlantıyı,
// testler ise sahtesini verir. Oda ikisi arasındaki farkı bilmez.
type Link interface {
	// Send olayı telefona yollar. ASLA beklememelidir; beklerse bütün oda durur.
	Send(Event)
	// Close sırada bekleyen olaylar gittikten sonra bağlantıyı kapatır.
	Close()
}

// Event odanın telefona söylediği bir şeydir. isEvent yöntemi yalnızca aşağıdaki tiplerin
// Event sayılmasını sağlar; yanlışlıkla başka bir şey gönderilemez.
type Event interface{ isEvent() }

// Joined "odadasın" demektir. Odaya girince ve kopup geri dönünce ilk gelen olaydır.
type Joined struct {
	Code      string        // arkadaşına vereceği oda kodu
	Token     string        // koltuğun gizli anahtarı; kopunca geri dönmek için
	ExpiresIn time.Duration // arkadaşı gelmezse oda ne kadar sonra kapanır
}

// Opponent rakibin durumudur.
type Opponent struct {
	Name      string
	Connected bool
	Left      bool // kendi isteğiyle çıktı, geri gelmeyecek
}

// Check "orada mısın?" sorusudur. Telefon hemen Ready demelidir.
type Check struct{}

// Start yeni turu başlatır.
type Start struct {
	Round     int
	Countdown time.Duration // oyunun başlamasına kalan süre
	Duration  time.Duration // oyunun süresi
	Pieces    []rules.Set   // bütün parça sırası; iki oyuncuda aynı
}

// Ack "bu numaraya kadar bütün hamlelerini aldım" demektir.
type Ack struct{ Seq int }

// Progress rakibin puanı ve tahtasıdır.
type Progress struct {
	Score int
	Board uint64
}

// Result turun sonucudur. Kazananı yalnızca sunucu ilan eder.
type Result struct {
	Outcome Outcome
	Mine    int
	Theirs  int
	Reason  Reason
}

// RematchOffer rakibin tekrar oynamak istediğini söyler.
type RematchOffer struct{}

// Closed odanın kapandığını söyler; ardından bağlantı kapanır.
type Closed struct{ Reason Reason }

func (Joined) isEvent()       {}
func (Opponent) isEvent()     {}
func (Check) isEvent()        {}
func (Start) isEvent()        {}
func (Ack) isEvent()          {}
func (Progress) isEvent()     {}
func (Result) isEvent()       {}
func (RematchOffer) isEvent() {}
func (Closed) isEvent()       {}

// Outcome turun bir oyuncu açısından sonucudur.
type Outcome string

const (
	Won  Outcome = "won"
	Lost Outcome = "lost"
	Draw Outcome = "draw"
	Void Outcome = "void" // maç sayılmadı
)

// Reason sonucun ya da kapanmanın nedenidir. Telefon buna göre açıklama yazar.
type Reason string

const (
	ByScore          Reason = "score"             // süre doldu, puanlara bakıldı
	OpponentLeft     Reason = "opponent_left"     // rakip çıktı
	OpponentDropped  Reason = "opponent_dropped"  // rakibin bağlantısı koptu, dönmedi
	BothDropped      Reason = "both_dropped"      // ikisi de koptu; sorun büyük olasılıkla bizde
	RuleMismatch     Reason = "rule_mismatch"     // telefon ile sunucu farklı puan hesapladı
	Expired          Reason = "expired"           // bekleme süresi doldu
	ServerRestarting Reason = "server_restarting" // sunucu güncelleniyor
	ServerError      Reason = "server_error"      // beklenmeyen hata
)
