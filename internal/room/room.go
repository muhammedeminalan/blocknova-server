package room

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"runtime/debug"
	"time"
)

var (
	// ErrFull odada zaten iki kişi varsa döner.
	ErrFull = errors.New("oda dolu")
	// ErrClosed oda kapandıysa döner.
	ErrClosed = errors.New("oda kapalı")
	// ErrBadToken geri dönmek isteyenin anahtarı yanlışsa döner.
	ErrBadToken = errors.New("anahtar yanlış")
)

// Config odanın süreleridir. Testler kısa süreler verir.
type Config struct {
	Waiting   time.Duration // arkadaşın gelmesi için
	Check     time.Duration // "orada mısın?" cevabı için
	Countdown time.Duration // 3-2-1
	Duration  time.Duration // oyun
	Grace     time.Duration // kopan oyuncunun dönmesi ve son hamlelerin gelmesi için
	Rematch   time.Duration // sonuç ekranında tekrar oynama kararı için
}

// DefaultConfig gerçek maçın süreleridir.
func DefaultConfig() Config {
	return Config{
		Waiting:   10 * time.Minute,
		Check:     5 * time.Second,
		Countdown: 3 * time.Second,
		Duration:  120 * time.Second,
		Grace:     10 * time.Second,
		Rematch:   60 * time.Second,
	}
}

// phase maçın hangi aşamada olduğudur.
type phase int

const (
	waiting   phase = iota // ikinci oyuncu bekleniyor
	checking               // iki oyuncuya "orada mısın?" soruldu
	countdown              // 3-2-1
	playing                // oyun sürüyor
	finishing              // süre bitti, yoldaki son hamleler bekleniyor
	finished               // sonuç ekranı
)

// Room bir maçtır. Alanlarına yalnızca Run'ın goroutine'i dokunur; inbox ve done hariç.
type Room struct {
	code string
	cfg  Config
	log  *slog.Logger

	inbox chan func()   // yapılacak işler
	done  chan struct{} // oda kapanınca kapatılır; bekleyen herkes bunu görür

	phase    phase
	phaseEnd time.Time  // bu aşama en geç ne zaman biter?
	expires  time.Time  // arkadaş gelmezse odanın kapanacağı an
	players  [2]*player // 0: odayı kuran, 1: arkadaşı. Boş koltuk nil'dir.
	round    int
	seed     uint64 // bu turun parça tohumu; yalnızca hata kaydı için saklanır
	pieces   []set
	history  []entry // bu turun hamleleri; kural uyuşmazlığında log'a yazılır

	draining bool // sunucu kapanıyor: bu tur bitsin, yenisi başlamasın
	closed   bool
}

// New bir oda hazırlar. Çalışması için Run çağrılmalıdır.
func New(code string, cfg Config, log *slog.Logger) *Room {
	expires := time.Now().Add(cfg.Waiting)
	return &Room{
		code: code,
		cfg:  cfg,
		// Oda kodu gizlidir, log'a yazılmaz. Onun yerine rastgele bir numara kullanılır.
		log:      log.With("room", rand.Text()[:8]),
		inbox:    make(chan func(), 16),
		done:     make(chan struct{}),
		phaseEnd: expires,
		expires:  expires,
	}
}

// Done oda kapanınca kapanan kanaldır.
func (r *Room) Done() <-chan struct{} { return r.done }

// Run odanın kalbidir: oda kapanana kadar döner. Kendi goroutine'inde çalıştırılmalıdır.
//
// Her turda üç şeyden birini bekler: yapılacak iş, dolan süre ya da sunucunun kapanması.
func (r *Room) Run(ctx context.Context) {
	defer close(r.done)
	defer r.recoverPanic() // defer'ler tersten çalışır: önce bu, sonra close

	timer := time.NewTimer(time.Until(r.nextDeadline()))
	defer timer.Stop()
	for !r.closed {
		timer.Reset(time.Until(r.nextDeadline()))
		select {
		case action := <-r.inbox:
			action()
		case <-timer.C:
			r.onDeadline(time.Now())
		case <-ctx.Done():
			r.close(ServerRestarting)
		}
	}
}

// recoverPanic bir odadaki programlama hatasının bütün sunucuyu düşürmesini önler.
// Yalnızca bu maç biter, hata ayrıntısıyla log'a yazılır.
func (r *Room) recoverPanic() {
	if problem := recover(); problem != nil {
		r.log.Error("oda çöktü", "error", problem, "stack", string(debug.Stack()))
		r.close(ServerError)
	}
}

// post işi odanın kanalına bırakır. Oda kapandıysa false döner.
//
// select ikisinden hangisi önce olursa onu seçer. "done" olmasaydı, kapanmış bir odaya iş
// bırakmaya çalışan goroutine sonsuza dek beklerdi.
func (r *Room) post(action func()) bool {
	select {
	case r.inbox <- action:
		return true
	case <-r.done:
		return false
	}
}

// call işi bırakır ve BİTMESİNİ bekler. Cevap gereken yerlerde kullanılır (odaya girmek gibi).
func (r *Room) call(action func()) bool {
	finished := make(chan struct{})
	if !r.post(func() { action(); close(finished) }) {
		return false
	}
	select {
	case <-finished:
		return true
	case <-r.done:
		return false
	}
}

// Drain sunucu kapanırken çağrılır: bekleyen oda hemen kapanır, süren tur sonuna kadar oynanır.
func (r *Room) Drain() {
	r.post(func() {
		r.draining = true
		if r.phase == waiting || r.phase == checking || r.phase == finished {
			r.close(ServerRestarting)
		}
	})
}

// nextDeadline en yakın bitiş anıdır: aşamanın sonu ya da kopan bir oyuncunun son şansı.
func (r *Room) nextDeadline() time.Time {
	next := r.phaseEnd
	for _, p := range r.players {
		if p != nil && !p.dropAt.IsZero() && p.dropAt.Before(next) {
			next = p.dropAt
		}
	}
	return next
}

// setPhase aşamayı değiştirir ve en geç ne zaman biteceğini yazar.
func (r *Room) setPhase(next phase, length time.Duration) {
	r.phase = next
	r.phaseEnd = time.Now().Add(length)
}

// close odayı kapatır: herkese nedenini söyler, bağlantıları kapatır.
func (r *Room) close(reason Reason) {
	if r.closed {
		return
	}
	r.closed = true
	for _, p := range r.players {
		if p != nil && p.link != nil {
			p.link.Send(Closed{Reason: reason})
			p.link.Close()
			p.link = nil
		}
	}
	r.log.Info("oda kapandı", "reason", reason, "rounds", r.round)
}
