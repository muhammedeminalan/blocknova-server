// Package bot sahte bir oyuncudur: gerçek telefon gibi sunucuya bağlanır ve bir tur oynar.
//
// İki işe yarar: telefon olmadan sunucuyu denemek ve tek telefonla düello denemek.
// Sunucunun iç paketlerini kullanmaz; yalnızca telefonun bildiğini bilir. Böylece bot
// çalışıyorsa protokol gerçekten yeterli demektir.
package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// maxReconnects bir turda en çok kaç kez yeniden bağlanılacağıdır.
const maxReconnects = 5

// Options botun nasıl oynayacağıdır.
type Options struct {
	URL       string
	Name      string
	Code      string        // boşsa oda kurar, doluysa o odaya girer
	MoveEvery time.Duration // hamleler arası süre
	DropAfter time.Duration // sıfırdan büyükse oyunun bu anında bağlantıyı bilerek koparır
	OnCode    func(code string)
	OnDrop    func(err error) // bağlantı kopup yeniden bağlanılırken çağrılır; kopma gizli kalmasın

	// Yük testi içindir (cmd/duelload).
	Header http.Header              // bağlanırken eklenen başlıklar
	OnAck  func(wait time.Duration) // hamlenin gönderilmesi ile sunucunun "aldım" demesi arasındaki süre
}

// bot bir oyuncunun durumudur. Tek goroutine kullanır.
type bot struct {
	Options
	socket *websocket.Conn

	code, token string
	round       int
	session     *rules.Session
	seq         int
	unacked     []protocol.ClientMessage // sunucunun henüz "aldım" demediği hamleler
	movedAt     time.Time                // son hamlenin zamanı
	playAt      time.Time
	endAt       time.Time
	dropAt      time.Time
	done        bool
	resuming    bool // yeniden bağlandık, sunucunun nerede kaldığını bekliyoruz
}

// Play bir tur oynar ve sunucunun ilan ettiği sonucu döner.
func Play(ctx context.Context, options Options) (protocol.ServerMessage, error) {
	b := &bot{Options: options}
	hello := protocol.ClientMessage{Type: protocol.Create, Name: options.Name}
	if options.Code != "" {
		hello.Type, hello.Code = protocol.Join, options.Code
	}
	for range maxReconnects {
		if err := b.connect(ctx, hello); err != nil {
			return protocol.ServerMessage{}, err
		}
		result, err := b.run(ctx)
		b.socket.CloseNow()
		if err == nil || ctx.Err() != nil || b.token == "" {
			return result, err
		}
		if options.OnDrop != nil {
			options.OnDrop(err)
		}
		// Bağlantı koptu ama koltuğumuz duruyor: anahtarla geri dön.
		b.resuming = b.round > 0
		hello = protocol.ClientMessage{Type: protocol.Resume, Code: b.code, Token: b.token}
	}
	return protocol.ServerMessage{}, errors.New("çok fazla kopma")
}

func (b *bot) connect(ctx context.Context, hello protocol.ClientMessage) error {
	socket, _, err := websocket.Dial(ctx, b.URL, &websocket.DialOptions{HTTPHeader: b.Header})
	if err != nil {
		return fmt.Errorf("sunucuya bağlanılamadı: %w", err)
	}
	b.socket = socket
	hello.Proto, hello.Rules = protocol.Version, rules.Version
	return b.send(ctx, hello)
}

func (b *bot) send(ctx context.Context, m protocol.ClientMessage) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return b.socket.Write(ctx, websocket.MessageText, data)
}

// run sonuç gelene ya da bağlantı kopana kadar oynar.
func (b *bot) run(ctx context.Context) (protocol.ServerMessage, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Okuma ayrı goroutine'dedir: mesaj beklerken hamle zamanını kaçırmayalım.
	messages := make(chan protocol.ServerMessage)
	failed := make(chan error, 1)
	go func() { failed <- b.receive(ctx, messages) }()

	ticker := time.NewTicker(b.MoveEvery)
	defer ticker.Stop()
	for {
		select {
		case m := <-messages:
			if m.Type == protocol.Result {
				// Sonuç elimizde; vedalaşma gitmese de olur, sunucu odayı kendisi kapatır.
				_ = b.send(ctx, protocol.ClientMessage{Type: protocol.Leave})
				return m, nil
			}
			if err := b.handle(ctx, m); err != nil {
				return m, err
			}
		case <-ticker.C:
			if err := b.tick(ctx); err != nil {
				return protocol.ServerMessage{}, err
			}
		case err := <-failed:
			return protocol.ServerMessage{}, err
		}
	}
}

func (b *bot) receive(ctx context.Context, messages chan<- protocol.ServerMessage) error {
	for {
		_, data, err := b.socket.Read(ctx)
		if err != nil {
			return err
		}
		var m protocol.ServerMessage
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		select {
		case messages <- m:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// handle sunucudan gelen mesajı işler.
func (b *bot) handle(ctx context.Context, m protocol.ServerMessage) error {
	switch m.Type {
	case protocol.Room:
		if b.code == "" && b.OnCode != nil {
			b.OnCode(m.Code)
		}
		b.code, b.token = m.Code, m.Token
	case protocol.Check:
		return b.send(ctx, protocol.ClientMessage{Type: protocol.Ready})
	case protocol.Start:
		return b.start(m)
	case protocol.Ack:
		return b.acknowledged(ctx, m.Seq)
	case protocol.Error, protocol.Closed:
		b.token = "" // dönecek oda yok
		return fmt.Errorf("oda kapandı: %s", m.Reason)
	}
	return nil
}

func (b *bot) start(m protocol.ServerMessage) error {
	if m.Round == b.round {
		return nil // geri dönünce aynı tur yeniden anlatılır; biz zaten oynuyoruz
	}
	session, err := rules.NewSession(m.Pieces)
	if err != nil {
		return err
	}
	b.round, b.session, b.seq, b.unacked, b.done = m.Round, session, 0, nil, false
	b.playAt = time.Now().Add(time.Duration(m.CountdownMs) * time.Millisecond)
	b.endAt = b.playAt.Add(time.Duration(m.DurationMs) * time.Millisecond)
	if b.DropAfter > 0 {
		b.dropAt = b.playAt.Add(b.DropAfter)
	}
	return nil
}

// acknowledged onaylanan hamleleri listeden siler. Bağlantı yeni kurulduysa
// kalanları yeniden yollar; aynı hamle iki kez giderse sunucu ikincisini yok sayar.
func (b *bot) acknowledged(ctx context.Context, seq int) error {
	// Yalnızca son hamlenin cevabı ölçülür; kopup dönerken gelen cevap hız hakkında bir şey söylemez.
	if b.OnAck != nil && !b.resuming && len(b.unacked) > 0 && seq == b.seq {
		b.OnAck(time.Since(b.movedAt))
	}
	for len(b.unacked) > 0 && b.unacked[0].Seq <= seq {
		b.unacked = b.unacked[1:]
	}
	if !b.resuming {
		return nil
	}
	b.resuming = false
	for _, move := range b.unacked {
		if err := b.send(ctx, move); err != nil {
			return err
		}
	}
	if b.done {
		return b.sendDone(ctx)
	}
	return nil
}

func (b *bot) sendDone(ctx context.Context) error {
	return b.send(ctx, protocol.ClientMessage{Type: protocol.Done, Round: b.round, Seq: b.seq})
}

// tick sırası geldiyse hamle yapar, süre dolduysa bitirir.
func (b *bot) tick(ctx context.Context) error {
	now := time.Now()
	switch {
	case b.session == nil || b.done || b.resuming || now.Before(b.playAt):
		return nil
	case !b.dropAt.IsZero() && now.After(b.dropAt):
		b.dropAt = time.Time{}
		b.playOne() // bu hamle sunucuya gitmeden bağlantı kopar; dönünce gönderilmeli
		return errors.New("bağlantı bilerek koparıldı")
	case !now.Before(b.endAt):
		b.done = true
		return b.sendDone(ctx)
	}
	return b.send(ctx, b.playOne())
}

// playOne en çok çizgi kıran hamleyi yapar ve mesajını döner.
func (b *bot) playOne() protocol.ClientMessage {
	best, bestScore := [3]int{}, -1
	for _, i := range rand.Perm(3 * 64) { // karışık sıra: eşit hamlelerde hep aynı yer seçilmesin
		slot, row, col := i/64, i%64/8, i%8
		trial := *b.session // kopya üzerinde dene
		if trial.Place(slot, row, col) && trial.Score() > bestScore {
			best, bestScore = [3]int{slot, row, col}, trial.Score()
		}
	}
	b.session.Place(best[0], best[1], best[2])
	b.seq++
	move := protocol.ClientMessage{
		Type: protocol.Move, Round: b.round, Seq: b.seq, Slot: best[0], Row: best[1], Col: best[2],
		Score: b.session.Score(), Board: protocol.FormatBoard(b.session.Board()),
	}
	b.unacked = append(b.unacked, move)
	b.movedAt = time.Now()
	return move
}
