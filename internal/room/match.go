package room

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

const (
	// setCount bir turda gönderilen üçlü sayısıdır. 120 × 3 = 360 parça; 2 dakikada kimse bitiremez.
	setCount = 120

	// maxMoves bir turda kabul edilen en çok hamledir. Yalnızca bozuk bir uygulama buna ulaşır.
	maxMoves = 600

	// earlyStart telefonun saati biraz ileriyse kabul edilen erken hamle payıdır.
	earlyStart = 500 * time.Millisecond
)

// set kısa addır; Room'un alanlarında okunması kolay olsun diye.
type set = rules.Set

// player odadaki bir oyuncudur.
type player struct {
	name  string
	token string
	link  Link // nil: şu an bağlı değil

	dropAt time.Time // bu ana kadar dönmezse düşer; sıfırsa süre işlemiyor
	left   bool      // kendi isteğiyle çıktı

	ready   bool // "orada mısın?" sorusuna cevap verdi
	session *rules.Session
	lastSeq int  // işlenen son hamlenin numarası
	done    bool // süresi bitti, başka hamlesi yok
	again   bool // tekrar oynamak istiyor
	result  Result
}

// entry hata kaydı için saklanan bir hamledir.
type entry struct {
	Player int
	Move   Move
}

// send olayı oyuncu bağlıysa yollar; değilse atar. Dönünce welcome gerekeni yeniden anlatır.
func (p *player) send(event Event) {
	if p != nil && p.link != nil {
		p.link.Send(event)
	}
}

// other rakibi verir. Rakip yoksa nil döner.
func (r *Room) other(p *player) *player {
	if r.players[0] == p {
		return r.players[1]
	}
	return r.players[0]
}

// inRound tur sürüyor mu? Bu aşamalarda kopmak ve çıkmak maçın sonucunu etkiler.
func (r *Room) inRound() bool {
	return r.phase == countdown || r.phase == playing || r.phase == finishing
}

// --- Odaya giriş ---

// welcome odaya giren ya da geri dönen oyuncuya durumu baştan anlatır.
func (r *Room) welcome(p *player) {
	p.send(Joined{Code: r.code, Token: p.token, ExpiresIn: time.Until(r.phaseEnd)})
	if other := r.other(p); other != nil {
		p.send(Opponent{Name: other.name, Connected: other.link != nil, Left: other.left})
		other.send(Opponent{Name: p.name, Connected: true})
	}

	switch {
	case r.phase == waiting:
		r.checkIfBothHere()
	case r.inRound():
		// Kopukken tur başlamış olabilir. Telefon bu turu zaten biliyorsa Start'ı yok sayar.
		now := time.Now()
		start := Start{Round: r.round, Pieces: r.pieces}
		if r.phase == countdown {
			start.Countdown, start.Duration = r.phaseEnd.Sub(now), r.cfg.Duration
		} else if r.phase == playing {
			start.Duration = r.phaseEnd.Sub(now)
		}
		p.send(start)
		p.send(Ack{Seq: p.lastSeq}) // telefon yalnızca bundan sonrakileri yeniden gönderir
		p.send(r.progressOf(r.other(p)))
	case r.phase == finished:
		p.send(p.result)
		if r.other(p).again {
			p.send(RematchOffer{})
		}
	}
}

// checkIfBothHere iki oyuncu da bağlıysa "orada mısınız?" diye sorar.
//
// Neden soruyoruz? Odayı kuran kişi kodu göndermek için WhatsApp'a geçmiş olabilir. Telefon
// bağlantıyı sessizce kesmişse sunucu bunu birkaç saniye bilmez; sormadan başlasak oyuncu
// ekranda yokken maç başlar ve kaybederdi.
func (r *Room) checkIfBothHere() {
	for _, p := range r.players {
		if p == nil || p.link == nil {
			return
		}
	}
	r.setPhase(checking, r.cfg.Check)
	for _, p := range r.players {
		p.ready = false
		p.send(Check{})
	}
}

// backToWaiting eksik oyuncu yüzünden beklemeye döner. Odanın kapanma anı uzamaz.
func (r *Room) backToWaiting() {
	r.phase = waiting
	r.phaseEnd = r.expires
}

// ready bir oyuncunun "buradayım" cevabını işler; ikisi de cevap verdiyse tur başlar.
func (r *Room) ready(p *player) {
	if r.phase != checking {
		return
	}
	p.ready = true
	if r.players[0].ready && r.players[1].ready {
		r.startRound()
	}
}

// startRound yeni turu başlatır: bir parça sırası üretir ve İKİ oyuncuya da aynısını verir.
func (r *Room) startRound() {
	r.round++
	r.seed = randomSeed()
	r.pieces = rules.Sequence(r.seed, setCount)
	r.history = nil
	r.setPhase(countdown, r.cfg.Countdown)
	for _, p := range r.players {
		session, err := rules.NewSession(r.pieces)
		if err != nil {
			// Sırayı kendimiz ürettik; hata çıkması kodun yanlış olduğunu gösterir.
			panic(err)
		}
		p.session, p.lastSeq, p.done, p.again = session, 0, false, false
		p.send(Start{Round: r.round, Countdown: r.cfg.Countdown, Duration: r.cfg.Duration, Pieces: r.pieces})
		if p.link == nil {
			p.dropAt = time.Now().Add(r.cfg.Grace)
		}
	}
	r.log.Info("tur başladı", "round", r.round)
}

// randomSeed tahmin edilemeyen bir tohum üretir.
func randomSeed() uint64 {
	var bytes [8]byte
	rand.Read(bytes[:]) // Go'da bu çağrı hata dönmez; rastgelelik yoksa program durur
	return binary.LittleEndian.Uint64(bytes[:])
}

// --- Oyun ---

// move bir hamleyi doğrular, puanlar ve rakibe bildirir.
func (r *Room) move(p *player, m Move) {
	early := r.phase == countdown && time.Until(r.phaseEnd) <= earlyStart
	if m.Round != r.round || p.done || (r.phase != playing && r.phase != finishing && !early) {
		return // eski tur ya da zamansız hamle
	}
	if m.Seq <= p.lastSeq {
		// Kopunca aynı hamle iki kez gelebilir. İkincisi puan vermez, yalnızca "aldım" denir.
		p.send(Ack{Seq: p.lastSeq})
		return
	}
	if m.Seq != p.lastSeq+1 {
		r.kick(p) // arada hamle eksik; telefon yeniden bağlanıp baştan göndersin
		return
	}

	r.history = append(r.history, entry{Player: r.indexOf(p), Move: m})
	valid := p.session.Place(m.Slot, m.Row, m.Col)
	if !valid || p.session.Score() != m.Score || p.session.Board() != m.Board || m.Seq > maxMoves {
		r.log.Error("kural uyuşmazlığı", "valid", valid, "seed", r.seed,
			"score", p.session.Score(), "board", p.session.Board(), "history", r.history)
		r.voidRound(RuleMismatch)
		return
	}
	p.lastSeq = m.Seq
	p.send(Ack{Seq: m.Seq})
	r.other(p).send(r.progressOf(p))
}

// progressOf bir oyuncunun rakibine gösterilecek durumudur.
func (r *Room) progressOf(p *player) Progress {
	return Progress{Score: p.session.Score(), Board: p.session.Board()}
}

func (r *Room) indexOf(p *player) int {
	if r.players[0] == p {
		return 0
	}
	return 1
}

// finishPlayer oyuncunun süresinin bittiğini işler. İkisi de bittiyse sonuç açıklanır.
func (r *Room) finishPlayer(p *player, round, seq int) {
	if round != r.round || p.done || (r.phase != playing && r.phase != finishing) {
		return
	}
	if seq != p.lastSeq {
		r.kick(p) // yolda kaybolan hamle var
		return
	}
	p.done = true
	p.dropAt = time.Time{}
	if r.other(p).done {
		r.finishByScore()
	}
}

// --- Süreler ---

// onDeadline dolan süreleri işler: önce kopan oyuncular, sonra aşamanın kendisi.
func (r *Room) onDeadline(now time.Time) {
	for _, p := range r.players {
		if p != nil && !p.dropAt.IsZero() && !now.Before(p.dropAt) {
			p.dropAt = time.Time{}
			r.dropped(p)
			return // durum değişti; kalan süreler bir sonraki turda yeniden hesaplanır
		}
	}
	if now.Before(r.phaseEnd) {
		return
	}
	switch r.phase {
	case waiting, finished:
		r.close(Expired)
	case checking:
		r.dropSilentPlayers()
	case countdown:
		r.setPhase(playing, r.cfg.Duration)
	case playing:
		r.setPhase(finishing, r.cfg.Grace)
	case finishing:
		r.finishWithoutSilentPlayers()
	}
}

// dropSilentPlayers "orada mısın?" sorusuna cevap vermeyenlerin bağlantısını keser.
// Kesilen telefon ekrana dönünce yeniden bağlanır ve soru tekrar sorulur.
func (r *Room) dropSilentPlayers() {
	for _, p := range r.players {
		if p != nil && !p.ready {
			r.kick(p)
		}
	}
}

// finishWithoutSilentPlayers son hamleleri hiç gelmeyen oyuncuyu düşmüş sayar.
func (r *Room) finishWithoutSilentPlayers() {
	first, second := r.players[0], r.players[1]
	switch {
	case first.done:
		r.finishWinner(first, OpponentDropped)
	case second.done:
		r.finishWinner(second, OpponentDropped)
	default:
		r.voidRound(BothDropped)
	}
}

// --- Kopma ve çıkma ---

// kick bağlantıyı keser ama oyuncuyu odadan atmaz; geri dönebilir.
func (r *Room) kick(p *player) {
	if p.link != nil {
		p.link.Close()
		r.disconnected(p)
	}
}

// disconnected bağlantısı kopan oyuncu için süreyi başlatır.
func (r *Room) disconnected(p *player) {
	p.link = nil
	r.log.Info("oyuncu koptu", "player", r.indexOf(p), "round", r.round)
	switch {
	case r.phase == waiting || r.phase == checking:
		if r.phase == checking {
			r.backToWaiting()
		}
		// Odayı kuran beklenir: kodu göndermek için uygulamadan çıkmış olabilir.
		// Arkadaşının koltuğu ise boşalır, yoksa oda dolu kalırdı.
		if p == r.players[1] {
			p.dropAt = time.Now().Add(r.cfg.Grace)
		}
	case r.inRound() && !p.done:
		p.dropAt = time.Now().Add(r.cfg.Grace)
	}
	r.other(p).send(Opponent{Name: p.name, Connected: false})
}

// dropped süresi içinde dönmeyen oyuncuyu düşürür.
func (r *Room) dropped(p *player) {
	if !r.inRound() {
		if p == r.players[1] && r.phase == waiting {
			r.players[1] = nil
		}
		return
	}
	other := r.other(p)
	if other.link == nil && !other.done {
		r.voidRound(BothDropped)
		return
	}
	r.finishWinner(other, OpponentDropped)
}

// leave oyuncunun kendi isteğiyle çıkmasıdır.
func (r *Room) leave(p *player) {
	link := p.link
	p.link, p.left = nil, true
	link.Close()
	other := r.other(p)
	other.send(Opponent{Name: p.name, Left: true})

	switch {
	case p == r.players[0] && (r.phase == waiting || r.phase == checking), r.phase == countdown:
		r.close(OpponentLeft)
	case r.phase == waiting || r.phase == checking:
		if r.phase == checking {
			r.backToWaiting()
		}
		r.players[1] = nil
	case r.inRound() && !p.done:
		r.finishWinner(other, OpponentLeft)
	case r.phase == finished && other.left:
		r.close(OpponentLeft) // odada kimse kalmadı
	}
	// Süresi bittikten sonra çıkan kaybetmez; rakibi de bitirince puanlara bakılır.
}

// --- Sonuç ---

// finishByScore puanlara bakarak sonucu açıklar.
func (r *Room) finishByScore() {
	first, second := r.players[0], r.players[1]
	switch a, b := first.session.Score(), second.session.Score(); {
	case a > b:
		r.finishWinner(first, ByScore)
	case b > a:
		r.finishWinner(second, ByScore)
	default:
		r.announce(Draw, Draw, ByScore)
	}
}

// finishWinner kazananı ilan eder.
func (r *Room) finishWinner(winner *player, reason Reason) {
	if winner == r.players[0] {
		r.announce(Won, Lost, reason)
	} else {
		r.announce(Lost, Won, reason)
	}
}

// voidRound maçı saymaz.
func (r *Room) voidRound(reason Reason) { r.announce(Void, Void, reason) }

// announce sonucu iki oyuncuya birden bildirir. İkisi aynı yerden çıktığı için çelişemez.
//
// Sonuç ayrıca saklanır: tam bu anda kopan oyuncu dönünce welcome ona yeniden söyler.
func (r *Room) announce(first, second Outcome, reason Reason) {
	for i, outcome := range [2]Outcome{first, second} {
		p := r.players[i]
		p.dropAt = time.Time{}
		p.result = Result{
			Outcome: outcome, Mine: p.session.Score(), Theirs: r.other(p).session.Score(), Reason: reason,
		}
		p.send(p.result)
	}
	r.setPhase(finished, r.cfg.Rematch)
	r.log.Info("tur bitti", "round", r.round, "outcome", first, "reason", reason)
	if r.draining {
		r.close(ServerRestarting)
	}
}

// rematch tekrar oynama isteğini işler; ikisi de isterse yeni tur başlar.
func (r *Room) rematch(p *player) {
	other := r.other(p)
	if r.phase != finished || other.left {
		return
	}
	p.again = true
	if other.again {
		r.startRound()
		return
	}
	other.send(RematchOffer{})
}
