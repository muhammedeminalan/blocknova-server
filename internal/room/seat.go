package room

import (
	"crypto/rand"
	"crypto/subtle"
	"time"
)

// Seat bir BAĞLANTININ odadaki yeridir. ws paketi odayla yalnızca bunun üzerinden konuşur.
//
// Oyuncu kopup yeni bağlantıyla dönünce yeni bir Seat alır. Eski Seat'ten gelen her şey yok
// sayılır; böylece geç kalan "bağlantı koptu" haberi yeni bağlantıyı düşüremez.
type Seat struct {
	room   *Room
	player *player
	link   Link
}

// Move telefonun yaptığı bir hamledir.
type Move struct {
	Round int
	Seq   int // turdaki kaçıncı hamle: 1, 2, 3...
	Slot  int
	Row   int
	Col   int

	// Telefonun kendi hesabı. Puan buradan ALINMAZ; sunucunun hesabıyla karşılaştırılır.
	Score int
	Board uint64
}

// Join oyuncuyu boş koltuğa oturtur. İkinci oyuncu gelince maç kendiliğinden başlar;
// kodu girmek kabul etmektir.
func (r *Room) Join(name string, link Link) (*Seat, error) {
	seat, err := (*Seat)(nil), ErrClosed
	r.call(func() {
		if r.closed {
			return
		}
		index := 0
		if r.players[0] != nil {
			index = 1
		}
		if r.players[index] != nil {
			err = ErrFull
			return
		}
		p := &player{name: name, token: rand.Text(), link: link}
		r.players[index] = p
		seat, err = &Seat{room: r, player: p, link: link}, nil
		r.welcome(p)
	})
	return seat, err
}

// Resume kopan oyuncuyu yeni bağlantısıyla koltuğuna geri oturtur.
func (r *Room) Resume(token string, link Link) (*Seat, error) {
	seat, err := (*Seat)(nil), ErrClosed
	r.call(func() {
		if r.closed {
			return
		}
		err = ErrBadToken
		for _, p := range r.players {
			// ConstantTimeCompare: karşılaştırma süresinden anahtarın tahmin edilmesini önler.
			if p == nil || p.left || subtle.ConstantTimeCompare([]byte(p.token), []byte(token)) != 1 {
				continue
			}
			// Wi-Fi'dan hücresele geçişte eski bağlantı bir süre "açık" görünebilir.
			// Yenisi geldiyse eskisi ölmüştür; hemen yerini alır.
			if p.link != nil {
				p.link.Close()
			}
			p.link = link
			p.dropAt = time.Time{}
			r.log.Info("oyuncu döndü", "player", r.indexOf(p), "round", r.round)
			seat, err = &Seat{room: r, player: p, link: link}, nil
			r.welcome(p)
			return
		}
	})
	return seat, err
}

// do işi, bu bağlantı hâlâ geçerliyse yapar.
func (s *Seat) do(action func()) {
	s.room.post(func() {
		if !s.room.closed && s.player.link == s.link {
			action()
		}
	})
}

// Ready "buradayım" cevabıdır.
func (s *Seat) Ready() { s.do(func() { s.room.ready(s.player) }) }

// Move bir hamle gönderir.
func (s *Seat) Move(m Move) { s.do(func() { s.room.move(s.player, m) }) }

// Finish "sürem bitti, son hamlem seq numaralıydı" demektir.
func (s *Seat) Finish(round, seq int) { s.do(func() { s.room.finishPlayer(s.player, round, seq) }) }

// Rematch tekrar oynamak istediğini söyler.
func (s *Seat) Rematch() { s.do(func() { s.room.rematch(s.player) }) }

// Leave bilerek çıkmaktır; geri dönüşü yoktur.
func (s *Seat) Leave() { s.do(func() { s.room.leave(s.player) }) }

// Disconnect bağlantı koptuğunda çağrılır. Oyuncu Grace süresi içinde dönebilir.
func (s *Seat) Disconnect() { s.do(func() { s.room.disconnected(s.player) }) }
