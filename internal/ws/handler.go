package ws

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/coder/websocket"

	"github.com/muhammedeminalan/blocknova-server/internal/lobby"
	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
	"github.com/muhammedeminalan/blocknova-server/internal/room"
	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

const (
	// maxMessageSize gelen mesajın en büyük boyudur. Gerçek mesajlar 200 baytı geçmez.
	maxMessageSize = 1024

	// helloTimeout bağlanan telefonun ilk mesajı göndermesi için süredir. Bağlanıp susan
	// istemciler sunucuyu dolduramasın.
	helloTimeout = 10 * time.Second

	// messagesPerSecond ve messageBurst bir bağlantının mesaj sınırıdır. Ani yük payı geniştir:
	// kopuk telefon geri dönünce biriken hamlelerini bir anda yollar.
	messagesPerSecond = 10
	messageBurst      = 60

	maxNameLength = 20
	defaultName   = "Oyuncu"
)

// Handler telefon bağlantılarını karşılar.
type Handler struct {
	lobby    *lobby.Lobby
	log      *slog.Logger
	attempts *ipLimiter
	ipHeader string
}

// NewHandler kurucudur. ipHeader, oyuncunun gerçek IP'sini taşıyan başlığın adıdır.
//
// Sunucunun önünde bir vekil (proxy) varsa bütün bağlantılar o vekilin IP'sinden gelir. Gerçek IP'yi
// vekil bir başlığa yazar: Cloudflare "CF-Connecting-IP", Caddy "X-Forwarded-For" kullanır.
// Vekil yoksa boş bırakılmalıdır: yoksa herkes bu başlığı uydurup giriş sınırını aşabilir.
func NewHandler(l *lobby.Lobby, log *slog.Logger, ipHeader string) *Handler {
	return &Handler{lobby: l, log: log, attempts: newIPLimiter(), ipHeader: ipHeader}
}

// ServeHTTP bir telefonun bağlantısı boyunca çalışır; bağlantı bitince döner.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	socket, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept hatayı telefona zaten yazdı
	}
	defer socket.CloseNow()
	socket.SetReadLimit(maxMessageSize)

	// Bu context bağlantının ömrüdür. r.Context() kullanılmaz: WebSocket'e geçildikten sonra
	// HTTP isteğinin context'ine güvenilmez.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := newConn(socket, cancel)

	written := make(chan struct{})
	go func() { defer close(written); c.write(ctx) }()
	go c.ping(ctx)

	if seat := h.enter(ctx, c, h.clientIP(r)); seat != nil {
		h.read(ctx, c, seat)
		seat.Disconnect() // Leave dediyse oda bunu yok sayar
	}
	c.Close()
	<-written // son mesaj gitmeden bağlantıyı kapatma
}

// enter ilk mesajı okur ve oyuncuyu odaya sokar. Olmazsa nedenini yollar ve nil döner.
func (h *Handler) enter(ctx context.Context, c *conn, ip string) *room.Seat {
	helloCtx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	m, err := readMessage(helloCtx, c.socket)
	if err != nil {
		c.reject(protocol.BadMessage)
		return nil
	}
	if m.Proto != protocol.Version || m.Rules != rules.Version {
		c.reject(protocol.UpgradeRequired)
		return nil
	}
	if !h.attempts.allow(ip) {
		c.reject(protocol.RateLimited)
		return nil
	}

	var seat *room.Seat
	switch m.Type {
	case protocol.Create:
		seat, err = h.lobby.Create(cleanName(m.Name), c)
	case protocol.Join:
		seat, err = h.lobby.Join(m.Code, cleanName(m.Name), c)
	case protocol.Resume:
		seat, err = h.lobby.Resume(m.Code, m.Token, c)
	default:
		c.reject(protocol.BadMessage)
		return nil
	}
	if err != nil {
		c.reject(reasonFor(err))
		return nil
	}
	return seat
}

// reject odaya alınmayan telefona nedenini söyler.
func (c *conn) reject(reason string) {
	c.enqueue(protocol.ServerMessage{Type: protocol.Error, Reason: reason})
}

// reasonFor içerideki hatayı telefonun anlayacağı nedene çevirir.
func reasonFor(err error) string {
	switch {
	case errors.Is(err, room.ErrFull):
		return protocol.RoomFull
	case errors.Is(err, lobby.ErrDraining):
		return protocol.Draining
	case errors.Is(err, lobby.ErrTooManyRooms):
		return protocol.ServerFull
	default:
		// Yanlış anahtar da "oda bulunamadı"dır: tahmin eden kişi kodun doğru olduğunu öğrenmesin.
		return protocol.RoomNotFound
	}
}

// read bağlantı bitene kadar mesajları sırayla odaya iletir.
func (h *Handler) read(ctx context.Context, c *conn, seat *room.Seat) {
	limit := newBucket(messagesPerSecond, messageBurst)
	for {
		m, err := readMessage(ctx, c.socket)
		if err != nil || !limit.allow() {
			return
		}
		switch m.Type {
		case protocol.Ready:
			seat.Ready()
		case protocol.Move:
			board, err := protocol.ParseBoard(m.Board)
			if err != nil {
				return
			}
			seat.Move(room.Move{
				Round: m.Round, Seq: m.Seq, Slot: m.Slot, Row: m.Row, Col: m.Col, Score: m.Score, Board: board,
			})
		case protocol.Done:
			seat.Finish(m.Round, m.Seq)
		case protocol.Rematch:
			seat.Rematch()
		case protocol.Leave:
			seat.Leave()
			return
		default:
			// Tanınmayan tür yok sayılır: yeni uygulama eski sunucuya fazladan bir şey söylemiş olabilir.
		}
	}
}

// readMessage bir mesajı okur ve çözer.
func readMessage(ctx context.Context, socket *websocket.Conn) (protocol.ClientMessage, error) {
	var m protocol.ClientMessage
	_, data, err := socket.Read(ctx)
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(data, &m)
}

// clientIP telefonun IP adresidir.
func (h *Handler) clientIP(r *http.Request) string {
	if h.ipHeader != "" {
		// Başlık bir liste olabilir. SONUNDAKİ adresi vekil yazmıştır; öncekileri istemci uydurmuş olabilir.
		list := strings.Split(r.Header.Get(h.ipHeader), ",")
		if ip := strings.TrimSpace(list[len(list)-1]); ip != "" {
			return ip
		}
		// Bu durumda bütün oyuncular tek IP sayılır ve giriş sınırını paylaşır.
		h.log.Warn("gerçek IP başlığı gelmedi", "header", h.ipHeader)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// cleanName takma adı temizler: görünmeyen karakterler atılır, uzun ad kısaltılır.
// Ad rakibin ekranında göründüğü için satır sonu gibi karakterler ekranı bozabilirdi.
func cleanName(name string) string {
	visible := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1 // -1: bu karakteri at
		}
		return r
	}, name)
	// []rune: Türkçe harfler birden çok bayttır; bayttan kesseydik "ş" ortadan bölünebilirdi.
	letters := []rune(strings.TrimSpace(visible))
	if len(letters) > maxNameLength {
		letters = letters[:maxNameLength]
	}
	if len(letters) == 0 {
		return defaultName
	}
	return string(letters)
}
