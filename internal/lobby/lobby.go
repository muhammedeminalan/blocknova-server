// Package lobby oda kodlarını üretir ve koddan odayı bulur. Oyun kurallarını bilmez.
//
// Odalar bellekte bir map içinde durur, hiçbir yere kaydedilmez. Oda kapanınca map'ten silinir.
package lobby

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"github.com/muhammedeminalan/blocknova-server/internal/room"
)

var (
	// ErrNotFound kod yanlışsa ya da odanın süresi dolduysa döner.
	ErrNotFound = errors.New("oda bulunamadı")
	// ErrDraining sunucu kapanırken yeni oda istenirse döner.
	ErrDraining = errors.New("sunucu kapanıyor")
	// ErrTooManyRooms sunucu oda sınırına ulaştıysa döner.
	ErrTooManyRooms = errors.New("sunucu dolu")
)

const (
	// codeAlphabet kodda geçebilen karakterlerdir. Okurken karışan I, L, O, 0 ve 1 yoktur.
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

	// CodeLength kodun uzunluğudur. 31^6 ≈ 887 milyon farklı kod eder.
	CodeLength = 6
)

// Lobby açık odaların listesidir. Birçok bağlantı aynı anda kullanır, bu yüzden kilitlidir.
type Lobby struct {
	cfg      room.Config
	maxRooms int
	log      *slog.Logger

	open sync.WaitGroup // açık odaları sayar; kapanırken hepsinin bitmesi beklenir

	mu       sync.Mutex // aşağıdaki iki alanı korur
	rooms    map[string]entry
	draining bool
}

// entry listedeki bir odadır.
type entry struct {
	room *room.Room
	stop context.CancelFunc // odayı maçın bitmesini beklemeden kapatır
}

// New boş bir lobi hazırlar.
func New(cfg room.Config, maxRooms int, log *slog.Logger) *Lobby {
	return &Lobby{cfg: cfg, maxRooms: maxRooms, log: log, rooms: map[string]entry{}}
}

// Create yeni oda açar ve oyuncuyu ilk koltuğa oturtur.
func (l *Lobby) Create(name string, link room.Link) (*room.Seat, error) {
	created, err := l.openRoom()
	if err != nil {
		return nil, err
	}
	// Kilit burada bırakılmış olur: odaya girmek o odayı bekler, bütün lobi beklememelidir.
	return created.Join(name, link)
}

// openRoom kullanılmayan bir kodla oda açar ve goroutine'ini başlatır.
func (l *Lobby) openRoom() (*room.Room, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.draining {
		return nil, ErrDraining
	}
	if len(l.rooms) >= l.maxRooms {
		return nil, ErrTooManyRooms
	}
	code := newCode()
	for l.rooms[code].room != nil {
		code = newCode() // çakışma çok nadirdir ama iki oda aynı kodu asla paylaşmamalı
	}
	created := room.New(code, l.cfg, l.log)
	ctx, stop := context.WithCancel(context.Background())
	l.rooms[code] = entry{room: created, stop: stop}
	// Go, sayacı artırır, işi yeni goroutine'de çalıştırır ve bitince sayacı azaltır.
	l.open.Go(func() {
		defer stop() // context'in kendi kaynaklarını da bırakır
		created.Run(ctx)
		l.remove(code)
	})
	return created, nil
}

func (l *Lobby) remove(code string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.rooms, code)
}

// Join kodu girilen odaya oturtur.
func (l *Lobby) Join(code, name string, link room.Link) (*room.Seat, error) {
	found, err := l.find(code)
	if err != nil {
		return nil, err
	}
	return found.Join(name, link)
}

// Resume kopan oyuncuyu odasına geri oturtur. Sunucu kapanırken de çalışır: süren maç bitmelidir.
func (l *Lobby) Resume(code, token string, link room.Link) (*room.Seat, error) {
	found, err := l.find(code)
	if err != nil {
		return nil, err
	}
	return found.Resume(token, link)
}

func (l *Lobby) find(code string) (*room.Room, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if found := l.rooms[strings.ToUpper(code)]; found.room != nil {
		return found.room, nil
	}
	return nil, ErrNotFound
}

// Shutdown yeni oda açmayı durdurur ve süren maçların bitmesini bekler. ctx'in süresi dolarsa
// kalan odaları zorla kapatır.
func (l *Lobby) Shutdown(ctx context.Context) {
	l.mu.Lock()
	l.draining = true
	for _, open := range l.rooms {
		// Ayrı goroutine: Drain odayı bekleyebilir, biz kilidi tutarken beklememeliyiz.
		go open.room.Drain()
	}
	l.mu.Unlock()

	allClosed := make(chan struct{})
	go func() {
		l.open.Wait()
		close(allClosed)
	}()
	select {
	case <-allClosed:
	case <-ctx.Done():
		l.stopAll()
		<-allClosed
	}
}

// stopAll kalan bütün odaları hemen kapatır.
func (l *Lobby) stopAll() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, open := range l.rooms {
		open.stop()
	}
}

// newCode rastgele bir oda kodu üretir.
//
// Bir bayt 0-255 arasıdır, 31'e tam bölünmez. Doğrudan "%31" alsaydık ilk harfler biraz daha sık
// çıkardı. Bu yüzden 248 ve üstü (31'in son tam katı) atılır, yenisi çekilir.
func newCode() string {
	const limit = 256 - 256%len(codeAlphabet)
	code := make([]byte, 0, CodeLength)
	for len(code) < CodeLength {
		var b [1]byte
		rand.Read(b[:])
		if int(b[0]) < limit {
			code = append(code, codeAlphabet[int(b[0])%len(codeAlphabet)])
		}
	}
	return string(code)
}
