package room

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// Buradaki testler sahte saatle çalışır (testing/synctest): "120 saniye geçti" demek bir an sürer.
// Bütün goroutine'ler beklemeye geçince saat kendiliğinden ileri atlar.

// phone testteki sahte telefondur: gelen olayları biriktirir ve gerçek uygulama gibi cevap verir.
type phone struct {
	seat   *Seat
	events []Event
	closed bool
	asked  bool // "orada mısın?" diye soruldu
	silent bool // true: "orada mısın?" sorusuna cevap vermez (ekranda olmayan telefon)

	round   int
	session *rules.Session // telefonun kendi hesabı
	seq     int
}

func (p *phone) Send(event Event) {
	p.events = append(p.events, event)
	switch event := event.(type) {
	case Check:
		p.asked = true // cevabı table.answer verir
	case Start:
		if event.Round != p.round {
			p.round, p.seq = event.Round, 0
			p.session, _ = rules.NewSession(event.Pieces)
		}
	}
}

func (p *phone) Close() { p.closed = true }

// play sığan ilk yere bir parça koyar ve sunucuya bildirir.
func (p *phone) play() {
	m := p.nextMove()
	p.seat.Move(m)
	synctest.Wait()
}

func (p *phone) nextMove() Move {
	for slot := range 3 {
		for cell := range 64 {
			if p.session.Place(slot, cell/8, cell%8) {
				p.seq++
				return Move{
					Round: p.round, Seq: p.seq, Slot: slot, Row: cell / 8, Col: cell % 8,
					Score: p.session.Score(), Board: p.session.Board(),
				}
			}
		}
	}
	panic("hamle yok")
}

func (p *phone) finish() {
	p.seat.Finish(p.round, p.seq)
	synctest.Wait()
}

// last verilen tipteki son olayı döner; yoksa test kalır.
func last[E Event](t *testing.T, p *phone) E {
	t.Helper()
	for _, event := range slices.Backward(p.events) {
		if found, ok := event.(E); ok {
			return found
		}
	}
	var none E
	t.Fatalf("%T gelmedi; gelenler: %#v", none, p.events)
	return none
}

// has verilen tipte bir olay geldi mi?
func has[E Event](p *phone) bool {
	return slices.ContainsFunc(p.events, func(event Event) bool { _, ok := event.(E); return ok })
}

// table bir oda ve iki telefondur.
type table struct {
	room     *Room
	ada, efe *phone
	seated   []*phone // odaya girmiş bütün telefonlar
}

// sit telefonu koltuğuna oturtur ve sorulan "orada mısın?" sorularını cevaplar.
func (tb *table) sit(p *phone, seat *Seat) {
	p.seat = seat
	tb.seated = append(tb.seated, p)
	synctest.Wait()
	for _, p := range tb.seated {
		if p.asked && !p.silent {
			p.asked = false
			p.seat.Ready()
		}
	}
	synctest.Wait()
}

// inRoom testi sahte saatin içinde, çalışan bir odayla yürütür.
func inRoom(t *testing.T, test func(*testing.T, *table)) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		room := New("ABC234", DefaultConfig(), slog.New(slog.DiscardHandler))
		go room.Run(ctx)
		test(t, &table{room: room, ada: &phone{}, efe: &phone{}})
		cancel()
		<-room.Done() // oda kapanmazsa synctest "kilitlendi" diye testi bitirir
	})
}

func (tb *table) join(t *testing.T, p *phone, name string) {
	t.Helper()
	seat, err := tb.room.Join(name, p)
	if err != nil {
		t.Fatal(err)
	}
	tb.sit(p, seat)
}

// reconnect telefonu koparmadan ya da koptuktan sonra yeni bir bağlantıyla geri getirir.
func (tb *table) reconnect(t *testing.T, old *phone) *phone {
	t.Helper()
	fresh := &phone{round: old.round, session: old.session, seq: old.seq}
	seat, err := tb.room.Resume(last[Joined](t, old).Token, fresh)
	if err != nil {
		t.Fatal(err)
	}
	tb.sit(fresh, seat)
	return fresh
}

// start iki oyuncuyu odaya alır ve 3-2-1'in bitmesini bekler.
func (tb *table) start(t *testing.T) {
	t.Helper()
	tb.join(t, tb.ada, "Ada")
	tb.join(t, tb.efe, "Efe")
	pass(DefaultConfig().Countdown)
}

// pass sahte saati ilerletir ve odanın işini bitirmesini bekler.
func pass(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

func expectResult(t *testing.T, p *phone, outcome Outcome, reason Reason) {
	t.Helper()
	if got := last[Result](t, p); got.Outcome != outcome || got.Reason != reason {
		t.Fatalf("sonuç %s/%s, beklenen %s/%s", got.Outcome, got.Reason, outcome, reason)
	}
}

// Kodu giren doğrudan odaya düşer, maç kendiliğinden başlar ve ikisi aynı parçaları görür.
func TestSecondPlayerStartsTheMatch(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		if has[Check](tb.ada) {
			t.Fatal("tek kişiyle maç başladı")
		}
		tb.join(t, tb.efe, "Efe")
		if got := last[Opponent](t, tb.ada).Name; got != "Efe" {
			t.Fatalf("Ada rakibini %q görüyor", got)
		}
		if got := last[Opponent](t, tb.efe).Name; got != "Ada" {
			t.Fatalf("Efe rakibini %q görüyor", got)
		}
		if !slices.Equal(last[Start](t, tb.ada).Pieces, last[Start](t, tb.efe).Pieces) {
			t.Fatal("parçalar farklı")
		}
	})
}

func TestThirdPlayerIsRejected(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		if _, err := tb.room.Join("Can", &phone{}); err != ErrFull {
			t.Fatalf("hata %v, beklenen %v", err, ErrFull)
		}
	})
}

func TestHigherScoreWinsAndBothAgree(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		tb.ada.play()
		tb.efe.play()
		if got := last[Progress](t, tb.efe).Score; got != tb.ada.session.Score() {
			t.Fatalf("Efe rakibinin puanını %d görüyor, doğrusu %d", got, tb.ada.session.Score())
		}
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		if has[Result](tb.ada) {
			t.Fatal("rakibin son hamleleri beklenmedi")
		}
		tb.efe.finish()
		expectResult(t, tb.ada, Won, ByScore)
		expectResult(t, tb.efe, Lost, ByScore)
		if a, b := last[Result](t, tb.ada), last[Result](t, tb.efe); a.Mine != b.Theirs || a.Theirs != b.Mine {
			t.Fatalf("puanlar çelişiyor: %+v %+v", a, b)
		}
	})
}

func TestEqualScoresAreADraw(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		tb.efe.finish()
		expectResult(t, tb.ada, Draw, ByScore)
		expectResult(t, tb.efe, Draw, ByScore)
	})
}

// Kodu paylaşmak için WhatsApp'a geçen oyuncunun odası silinmemeli.
func TestRoomWaitsForItsOwnerToComeBack(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		tb.ada.seat.Disconnect()
		pass(5 * time.Minute)
		tb.join(t, tb.efe, "Efe")
		if has[Start](tb.efe) {
			t.Fatal("oda sahibi yokken maç başladı")
		}
		ada := tb.reconnect(t, tb.ada)
		pass(DefaultConfig().Countdown)
		if !has[Start](ada) || !has[Start](tb.efe) {
			t.Fatal("oda sahibi dönünce maç başlamadı")
		}
	})
}

// Bağlantısı açık görünen ama ekranda olmayan oyuncuyla maç başlamamalı.
func TestSilentPhoneDoesNotStartTheMatch(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.ada.silent = true
		tb.join(t, tb.ada, "Ada")
		tb.join(t, tb.efe, "Efe")
		pass(DefaultConfig().Check)
		if has[Start](tb.efe) || !tb.ada.closed {
			t.Fatal("cevap vermeyen telefonun bağlantısı kesilmeliydi")
		}
		tb.reconnect(t, tb.ada)
		if !has[Start](tb.efe) {
			t.Fatal("telefon dönünce maç başlamadı")
		}
	})
}

func TestGuestWhoDisappearsFreesTheSeat(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.ada.silent = true // maç başlamasın
		tb.join(t, tb.ada, "Ada")
		tb.join(t, tb.efe, "Efe")
		tb.efe.seat.Disconnect()
		pass(DefaultConfig().Grace)
		if _, err := tb.room.Join("Can", &phone{silent: true}); err != nil {
			t.Fatalf("boşalan koltuğa oturulamadı: %v", err)
		}
	})
}

func TestEmptyRoomExpires(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		pass(DefaultConfig().Waiting)
		if got := last[Closed](t, tb.ada).Reason; got != Expired || !tb.ada.closed {
			t.Fatalf("neden %s", got)
		}
	})
}

// Kısa kopmada hamleler kaybolmamalı ve iki kez sayılmamalı.
func TestShortDropLosesNothing(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		first := tb.ada.session.Score()

		tb.ada.seat.Disconnect()
		offline := []Move{tb.ada.nextMove(), tb.ada.nextMove()} // kopukken oynamayı sürdürür
		pass(5 * time.Second)
		if last[Opponent](t, tb.efe).Connected {
			t.Fatal("Efe kopmayı görmedi")
		}
		if got := last[Progress](t, tb.efe).Score; got != first {
			t.Fatalf("kopukken puan değişti: %d", got)
		}

		ada := tb.reconnect(t, tb.ada)
		if got := last[Ack](t, ada).Seq; got != 1 {
			t.Fatalf("sunucu son hamleyi %d sanıyor", got)
		}
		for _, m := range append(offline, offline...) { // ikinci kez gelenler yok sayılmalı
			ada.seat.Move(m)
		}
		synctest.Wait()
		if got := last[Progress](t, tb.efe).Score; got != ada.session.Score() {
			t.Fatalf("puan %d, beklenen %d", got, ada.session.Score())
		}
		pass(DefaultConfig().Duration)
		if has[Result](ada) {
			t.Fatal("geri dönen oyuncu yine de düştü")
		}
	})
}

func TestLongDropLoses(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		tb.ada.play()
		tb.ada.seat.Disconnect()
		pass(DefaultConfig().Grace)
		expectResult(t, tb.efe, Won, OpponentDropped) // puanı düşük olsa da
		// Sonradan dönen oyuncu "kazandın" değil, aynı sonucu görür.
		expectResult(t, tb.reconnect(t, tb.ada), Lost, OpponentDropped)
	})
}

// İkisi de koptuysa sorun büyük olasılıkla bizdedir; kimse kaybetmez.
func TestBothDroppedCountsForNobody(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.seat.Disconnect()
		pass(8 * time.Second)
		tb.efe.seat.Disconnect()
		pass(2 * time.Second)
		expectResult(t, tb.reconnect(t, tb.ada), Void, BothDropped)
		expectResult(t, tb.reconnect(t, tb.efe), Void, BothDropped)
	})
}

// Wi-Fi'dan hücresele geçişte eski bağlantının geç gelen "koptu" haberi yenisini düşürmemeli.
func TestOldConnectionCannotHurtTheNewOne(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		fresh := tb.reconnect(t, tb.ada)
		if !tb.ada.closed {
			t.Fatal("eski bağlantı kapatılmadı")
		}
		tb.ada.seat.Disconnect()
		tb.ada.seat.Leave()
		pass(DefaultConfig().Grace + time.Second)
		if has[Result](fresh) || !last[Opponent](t, tb.efe).Connected {
			t.Fatal("eski bağlantı maçı etkiledi")
		}
	})
}

func TestResumeNeedsTheRightToken(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		if _, err := tb.room.Resume("tahmin", &phone{}); err != ErrBadToken {
			t.Fatalf("hata %v, beklenen %v", err, ErrBadToken)
		}
	})
}

func TestLeavingGivesTheWinToTheOther(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		tb.ada.seat.Leave()
		synctest.Wait()
		expectResult(t, tb.efe, Won, OpponentLeft)
		if !last[Opponent](t, tb.efe).Left {
			t.Fatal("Efe rakibinin çıktığını bilmiyor")
		}
	})
}

// Süresi bitip sonucu beklemeden çıkan oyuncu, puanı yüksekse yine kazanır.
func TestLeavingAfterTheEndKeepsTheScore(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		tb.ada.seat.Leave()
		tb.efe.finish()
		expectResult(t, tb.efe, Lost, ByScore)
	})
}

func TestOwnerLeavingClosesTheWaitingRoom(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		tb.ada.seat.Leave()
		<-tb.room.Done()
	})
}

// Son hamlelerini hiç göndermeyen telefon rakibini sonsuza dek bekletmemeli.
func TestMissingFinishDoesNotHangTheMatch(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		pass(DefaultConfig().Duration)
		tb.efe.finish()
		pass(DefaultConfig().Grace)
		expectResult(t, tb.efe, Won, OpponentDropped)
	})
}

// Telefonun söylediği puan sunucununkinden farklıysa maç sayılmaz.
func TestFakeScoreVoidsTheMatch(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		m := tb.ada.nextMove()
		m.Score += 1_000_000
		tb.ada.seat.Move(m)
		synctest.Wait()
		expectResult(t, tb.ada, Void, RuleMismatch)
		expectResult(t, tb.efe, Void, RuleMismatch)
	})
}

// Arada eksik hamle varsa telefon yeniden bağlanıp baştan göndermeli.
func TestMissingMoveForcesAReconnect(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		lost, next := tb.ada.nextMove(), tb.ada.nextMove()
		tb.ada.seat.Move(next)
		synctest.Wait()
		if !tb.ada.closed {
			t.Fatal("bağlantı kesilmedi")
		}
		ada := tb.reconnect(t, tb.ada)
		ada.seat.Move(lost)
		ada.seat.Move(next)
		synctest.Wait()
		if got := last[Ack](t, ada).Seq; got != 2 {
			t.Fatalf("işlenen hamle %d, beklenen 2", got)
		}
	})
}

func TestRematchNeedsBothAndStartsClean(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.ada.play()
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		tb.efe.finish()
		tb.ada.seat.Rematch()
		synctest.Wait()
		if !has[RematchOffer](tb.efe) || tb.ada.round != 1 {
			t.Fatal("tekrar için ikisi de istemeli")
		}
		tb.efe.seat.Rematch()
		pass(DefaultConfig().Countdown)
		if tb.ada.round != 2 || tb.efe.round != 2 {
			t.Fatal("ikinci tur başlamadı")
		}
		tb.efe.play()
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		tb.efe.finish()
		expectResult(t, tb.efe, Won, ByScore)
		if got := last[Result](t, tb.ada).Mine; got != 0 {
			t.Fatalf("önceki turun puanı kaldı: %d", got)
		}
	})
}

// Sunucu güncellenirken süren maç yarıda kesilmez, yeni tur başlamaz.
func TestDrainLetsTheRoundFinish(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.start(t)
		tb.room.Drain()
		pass(DefaultConfig().Duration)
		tb.ada.finish()
		tb.efe.finish()
		expectResult(t, tb.ada, Draw, ByScore)
		if got := last[Closed](t, tb.ada).Reason; got != ServerRestarting {
			t.Fatalf("neden %s", got)
		}
		<-tb.room.Done()
	})
}

func TestDrainClosesTheWaitingRoom(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		tb.room.Drain()
		<-tb.room.Done()
		if got := last[Closed](t, tb.ada).Reason; got != ServerRestarting {
			t.Fatalf("neden %s", got)
		}
	})
}

// Bir odadaki programlama hatası yalnızca o odayı kapatmalı.
func TestPanicStaysInTheRoom(t *testing.T) {
	inRoom(t, func(t *testing.T, tb *table) {
		tb.join(t, tb.ada, "Ada")
		tb.room.post(func() { panic("deneme") })
		<-tb.room.Done()
		if got := last[Closed](t, tb.ada).Reason; got != ServerError {
			t.Fatalf("neden %s", got)
		}
	})
}
