package lobby

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/room"
)

// link olayları biriktiren sahte bağlantıdır.
type link struct{ events chan room.Event }

func newLink() *link                    { return &link{events: make(chan room.Event, 32)} }
func (l *link) Send(event room.Event)   { l.events <- event }
func (l *link) Close()                  {}
func (l *link) joined() (j room.Joined) { return (<-l.events).(room.Joined) }

func newLobby(maxRooms int) *Lobby {
	return New(room.DefaultConfig(), maxRooms, slog.New(slog.DiscardHandler))
}

func shutdownNow(l *Lobby) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l.Shutdown(ctx)
}

// Kod küçük harfle yazılsa da odayı bulmalı.
func TestCodeLeadsToTheSameRoom(t *testing.T) {
	l := newLobby(10)
	defer shutdownNow(l)
	owner, guest := newLink(), newLink()
	if _, err := l.Create("Ada", owner); err != nil {
		t.Fatal(err)
	}
	code := owner.joined().Code
	if _, err := l.Join(strings.ToLower(code), "Efe", guest); err != nil {
		t.Fatal(err)
	}
	if got := guest.joined().Code; got != code {
		t.Fatalf("oda %s, beklenen %s", got, code)
	}
	if _, err := l.Join(code, "Can", newLink()); err != room.ErrFull {
		t.Fatalf("hata %v, beklenen %v", err, room.ErrFull)
	}
	if _, err := l.Join("YANLIS", "Can", newLink()); err != ErrNotFound {
		t.Fatalf("hata %v, beklenen %v", err, ErrNotFound)
	}
}

func TestRoomLimit(t *testing.T) {
	l := newLobby(1)
	defer shutdownNow(l)
	if _, err := l.Create("Ada", newLink()); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Create("Efe", newLink()); err != ErrTooManyRooms {
		t.Fatalf("hata %v, beklenen %v", err, ErrTooManyRooms)
	}
}

// Süresi dolan oda bellekte kalmamalı; yoksa sunucu günler içinde dolar.
func TestExpiredRoomIsForgotten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLobby(1)
		owner := newLink()
		if _, err := l.Create("Ada", owner); err != nil {
			t.Fatal(err)
		}
		time.Sleep(room.DefaultConfig().Waiting)
		synctest.Wait()
		if _, err := l.Join(owner.joined().Code, "Efe", newLink()); err != ErrNotFound {
			t.Fatalf("hata %v, beklenen %v", err, ErrNotFound)
		}
		if _, err := l.Create("Efe", newLink()); err != nil {
			t.Fatalf("yer açılmadı: %v", err)
		}
		shutdownNow(l)
	})
}

func TestShutdownRefusesNewRooms(t *testing.T) {
	l := newLobby(10)
	if _, err := l.Create("Ada", newLink()); err != nil {
		t.Fatal(err)
	}
	l.Shutdown(t.Context()) // bekleyen oda hemen kapandığı için beklemeden döner
	if _, err := l.Create("Efe", newLink()); err != ErrDraining {
		t.Fatalf("hata %v, beklenen %v", err, ErrDraining)
	}
}

func TestCodesAreReadable(t *testing.T) {
	for range 1000 {
		code := newCode()
		if len(code) != CodeLength || strings.ContainsAny(code, "ILO01") {
			t.Fatalf("kötü kod: %q", code)
		}
	}
}
