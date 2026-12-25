package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/muhammedeminalan/blocknova-server/internal/bot"
	"github.com/muhammedeminalan/blocknova-server/internal/lobby"
	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
	"github.com/muhammedeminalan/blocknova-server/internal/room"
	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// Buradaki testler gerçek ağ kullanır: gerçek sunucu, gerçek WebSocket. Süreler kısaltılmıştır.

func startServer(t *testing.T) string {
	t.Helper()
	return startServerBehind(t, "", slog.New(slog.DiscardHandler))
}

// startServerBehind bir vekil sunucunun arkasındaymış gibi başlatır: oyuncunun IP'si ipHeader başlığından okunur.
func startServerBehind(t *testing.T, ipHeader string, log *slog.Logger) string {
	t.Helper()
	cfg := room.DefaultConfig()
	cfg.Countdown, cfg.Duration, cfg.Grace = 100*time.Millisecond, 1500*time.Millisecond, 2*time.Second
	l := lobby.New(cfg, 100, log)
	server := httptest.NewServer(NewHandler(l, log, ipHeader))
	t.Cleanup(func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		l.Shutdown(ctx)
		server.Close()
	})
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

// playMatch iki botu oda koduyla buluşturur ve sonuçlarını döner.
func playMatch(t *testing.T, url string, drop time.Duration) (owner, guest protocol.ServerMessage) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	type outcome struct {
		message protocol.ServerMessage
		err     error
	}
	code, first := make(chan string, 1), make(chan outcome, 1)
	go func() {
		m, err := bot.Play(ctx, bot.Options{
			URL: url, Name: "Ada", MoveEvery: 100 * time.Millisecond, DropAfter: drop,
			OnCode: func(c string) { code <- c },
			OnDrop: func(err error) {
				if drop == 0 {
					t.Error("Ada'nın bağlantısı beklenmedik biçimde koptu:", err)
				}
			},
		})
		first <- outcome{m, err}
	}()
	options := bot.Options{
		URL: url, Name: "Efe", MoveEvery: 130 * time.Millisecond,
		OnDrop: func(err error) { t.Error("Efe'nin bağlantısı beklenmedik biçimde koptu:", err) },
	}
	select {
	case options.Code = <-code:
	case failed := <-first: // oda kurulamadı; kodu beklemek testi sonsuza dek kilitlerdi
		t.Fatal("Ada:", failed.err)
	}
	guest, err := bot.Play(ctx, options)
	if err != nil {
		t.Fatal("Efe:", err)
	}
	result := <-first
	if result.err != nil {
		t.Fatal("Ada:", result.err)
	}
	return result.message, guest
}

// En önemli söz: iki telefon asla çelişen sonuç görmez.
func expectAgreement(t *testing.T, owner, guest protocol.ServerMessage) {
	t.Helper()
	opposite := map[string]string{"won": "lost", "lost": "won", "draw": "draw"}
	if owner.Reason != "score" || opposite[owner.Outcome] != guest.Outcome ||
		owner.Score != guest.OpponentScore || owner.OpponentScore != guest.Score || owner.Score == 0 {
		t.Fatalf("sonuçlar çelişiyor:\n%+v\n%+v", owner, guest)
	}
}

func TestTwoPhonesPlayAWholeMatch(t *testing.T) {
	t.Parallel()
	owner, guest := playMatch(t, startServer(t), 0)
	expectAgreement(t, owner, guest)
}

// Bağlantı oyunun ortasında kopsa bile maç normal biter, hamle kaybolmaz.
func TestMatchSurvivesADroppedConnection(t *testing.T) {
	t.Parallel()
	owner, guest := playMatch(t, startServer(t), 500*time.Millisecond)
	expectAgreement(t, owner, guest)
}

func TestManyMatchesAtOnce(t *testing.T) {
	t.Parallel()
	url := startServer(t)
	for range 25 {
		t.Run("maç", func(t *testing.T) {
			t.Parallel()
			owner, guest := playMatch(t, url, 0)
			expectAgreement(t, owner, guest)
		})
	}
}

// dial bağlanıp ham metin yollar ve ilk cevabı döner. Bağlantı cevapsız kapanırsa ok false olur.
func dial(t *testing.T, url, first string) (reply protocol.ServerMessage, ok bool) {
	t.Helper()
	return dialWith(t, url, first, nil)
}

// dialWith dial gibidir ama bağlanırken başlık da ekler.
func dialWith(t *testing.T, url, first string, header http.Header) (reply protocol.ServerMessage, ok bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()
	if err := socket.Write(ctx, websocket.MessageText, []byte(first)); err != nil {
		t.Fatal(err)
	}
	_, data, err := socket.Read(ctx)
	if err != nil {
		return reply, false
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	return reply, true
}

func TestBadGreetingsAreRefused(t *testing.T) {
	t.Parallel()
	url := startServer(t)
	for text, reason := range map[string]string{
		`bozuk`:                                                               protocol.BadMessage,
		`{"type":"create","proto":99,"rules":1}`:                              protocol.UpgradeRequired,
		`{"type":"create","proto":1,"rules":99}`:                              protocol.UpgradeRequired,
		`{"type":"move","proto":1,"rules":1}`:                                 protocol.BadMessage,
		`{"type":"join","proto":1,"rules":1,"code":"YANLIS"}`:                 protocol.RoomNotFound,
		`{"type":"resume","proto":1,"rules":1,"code":"YANLIS","token":"yok"}`: protocol.RoomNotFound,
	} {
		if reply, _ := dial(t, url, text); reply.Type != protocol.Error || reply.Reason != reason {
			t.Errorf("%s → %+v, beklenen %s", text, reply, reason)
		}
	}
	if reply, ok := dial(t, url, `{"type":"create","name":"`+strings.Repeat("a", 2000)+`"}`); ok && reply.Type != protocol.Error {
		t.Errorf("büyük mesaj kabul edildi: %+v", reply)
	}
}

// Sınırı aşan telefonun bağlantısı kesilmeli; yoksa tek kişi sunucuyu meşgul edebilir.
func TestFloodingClosesTheConnection(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, startServer(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()
	hello := `{"type":"create","proto":1,"rules":1,"name":"Ada"}`
	if err := socket.Write(ctx, websocket.MessageText, []byte(hello)); err != nil {
		t.Fatal(err)
	}
	for range 3 * messageBurst {
		if socket.Write(ctx, websocket.MessageText, []byte(`{"type":"ready"}`)) != nil {
			break // sunucu kesti
		}
	}
	for err == nil {
		_, _, err = socket.Read(ctx)
	}
	if ctx.Err() != nil {
		t.Fatal("bağlantı kesilmedi")
	}
}

func TestCodeGuessingIsSlowedDown(t *testing.T) {
	limiter := newIPLimiter()
	for range attemptsPerMinute {
		if !limiter.allow("1.2.3.4") {
			t.Fatal("sınırın altında reddedildi")
		}
	}
	if limiter.allow("1.2.3.4") {
		t.Fatal("sınırın üstünde kabul edildi")
	}
	if !limiter.allow("5.6.7.8") {
		t.Fatal("başka IP de engellendi")
	}
}

// Render'da bütün bağlantılar aynı vekil sunucudan gelir. Sınır gerçek IP'ye göre sayılmazsa
// tek kişi herkesin giriş hakkını bitirir.
func TestPlayersBehindCloudflareHaveSeparateLimits(t *testing.T) {
	t.Parallel()
	url := startServerBehind(t, "CF-Connecting-IP", slog.New(slog.DiscardHandler))
	join := func(ip, forwarded string) string {
		header := http.Header{"Cf-Connecting-Ip": {ip}, "X-Forwarded-For": {forwarded}}
		reply, _ := dialWith(t, url, `{"type":"join","proto":1,"rules":1,"code":"YANLIS"}`, header)
		return reply.Reason
	}
	// Biraz fazladan dene: test sürerken kovaya birkaç jeton eklenir.
	for range attemptsPerMinute + 10 {
		join("1.2.3.4", "9.9.9.9")
	}
	if reason := join("5.6.7.8", "9.9.9.9"); reason != protocol.RoomNotFound {
		t.Errorf("başka oyuncu da engellendi: %s", reason)
	}
	if reason := join("1.2.3.4", "8.8.8.8"); reason != protocol.RateLimited {
		t.Errorf("uydurma X-Forwarded-For ile sınır aşıldı: %s", reason)
	}
}

// Ayar açıkken başlık gelmiyorsa herkes yine tek IP sayılır. Bu sessizce olmamalı.
func TestMissingIPHeaderIsLogged(t *testing.T) {
	t.Parallel()
	for name, header := range map[string]http.Header{"var": {"Cf-Connecting-Ip": {"1.2.3.4"}}, "yok": nil} {
		var logs bytes.Buffer
		h := NewHandler(nil, slog.New(slog.NewTextHandler(&logs, nil)), "CF-Connecting-IP")
		ip := h.clientIP(&http.Request{Header: header, RemoteAddr: "10.0.0.1:5000"})
		if warned := strings.Contains(logs.String(), "level=WARN"); warned != (header == nil) {
			t.Errorf("başlık %s: uyarı %v, günlük %q", name, warned, logs.String())
		}
		if want := map[string]string{"var": "1.2.3.4", "yok": "10.0.0.1"}[name]; ip != want {
			t.Errorf("başlık %s: IP %q, beklenen %q", name, ip, want)
		}
		if header == nil && strings.Contains(logs.String(), "10.0.0.1") {
			t.Error("günlüğe IP adresi yazıldı")
		}
	}
}

func TestNamesAreCleaned(t *testing.T) {
	for name, want := range map[string]string{
		"  Ayşe  ":              "Ayşe",
		"":                      defaultName,
		"\n\t\u202e":            defaultName, // görünmeyen ve yazı yönünü çeviren karakterler
		"Ada\nLovelace":         "AdaLovelace",
		strings.Repeat("ş", 30): strings.Repeat("ş", maxNameLength),
	} {
		if got := cleanName(name); got != want {
			t.Errorf("%q → %q, beklenen %q", name, got, want)
		}
	}
}

func FuzzClientMessage(f *testing.F) {
	f.Add([]byte(`{"type":"move","seq":1,"board":"0000000000000007"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var m protocol.ClientMessage
		if json.Unmarshal(data, &m) != nil {
			return
		}
		cleanName(m.Name)
		protocol.ParseBoard(m.Board)
		if session, err := rules.NewSession(rules.Sequence(1, 1)); err == nil {
			session.Place(m.Slot, m.Row, m.Col)
		}
	})
}
