// Komut duel-server düello sunucusunu başlatır.
//
// Burada oyun kodu yoktur. Bu dosyanın işi parçaları birleştirmek (ayarlar → lobi → WebSocket)
// ve programı düzgün açıp kapatmaktır.
//
// Ayarlar ortam değişkenlerinden okunur; hepsinin varsayılanı vardır:
//
//	ADDR           dinlenecek adres            (varsayılan ":8080")
//	MAX_ROOMS      aynı anda en çok oda        (varsayılan 2000)
//	MATCH_SECONDS  oyun süresi; denemeler için (varsayılan 120)
//	TRUST_PROXY    Render'da "cloudflare", Caddy arkasındaysa "true" (varsayılan "false")
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/apidocs"
	"github.com/muhammedeminalan/blocknova-server/internal/lobby"
	"github.com/muhammedeminalan/blocknova-server/internal/room"
	"github.com/muhammedeminalan/blocknova-server/internal/ws"
)

// shutdownTimeout kapanırken süren maçlara tanınan süredir. En uzun tur 3 + 120 + 10 = 133 saniyedir.
const shutdownTimeout = 170 * time.Second

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("sunucu durdu", "error", err)
		os.Exit(1)
	}
}

// run asıl iştir. main'den ayrıdır, çünkü os.Exit defer'leri çalıştırmadan çıkar;
// burada return edince defer'ler çalışır.
func run(log *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	rooms := lobby.New(cfg.room, cfg.maxRooms, log)

	mux := http.NewServeMux()
	mux.Handle("GET /v1/duel", ws.NewHandler(rooms, log, cfg.ipHeader))
	mux.Handle("GET /docs", apidocs.Handler())
	mux.Handle("GET /docs/", apidocs.Handler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	server := &http.Server{
		Addr: cfg.addr, Handler: mux,
		// Başlıkları damla damla gönderip bağlantı tüketen istemcilere karşı.
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Ctrl+C (Interrupt) ya da "docker stop" (SIGTERM) gelince bu context iptal olur.
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	log.Info("sunucu dinliyor", "addr", cfg.addr, "match", cfg.room.Duration.String())

	select {
	case err := <-failed:
		return fmt.Errorf("dinlenemedi: %w", err)
	case <-stop.Done():
	}

	cancel() // ikinci Ctrl+C beklemeden kapatsın
	log.Info("kapanıyor, süren maçlar bekleniyor")
	ctx, cancelTimeout := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelTimeout()
	// Sıra önemli: ÖNCE maçlar biter, SONRA kapı kapanır. Tersi olsaydı bu sırada bağlantısı
	// kopan oyuncu geri dönemez ve kaybederdi.
	rooms.Shutdown(ctx)
	if err := server.Shutdown(ctx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("kapatılamadı: %w", err)
	}
	return nil
}

type config struct {
	addr     string
	maxRooms int
	ipHeader string // oyuncunun gerçek IP'sini taşıyan başlık; boşsa bağlantının kendi adresi kullanılır
	room     room.Config
}

// loadConfig ayarları okur. Hatalı ayarda sunucu hiç açılmaz; yanlış ayarla sessizce
// çalışmasından iyidir. getenv dışarıdan verilir, böylece test gerçek ortama dokunmaz.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{addr: ":8080", maxRooms: 2000, room: room.DefaultConfig()}
	if addr := getenv("ADDR"); addr != "" {
		cfg.addr = addr
	}
	if err := readPositive(getenv, "MAX_ROOMS", &cfg.maxRooms); err != nil {
		return cfg, err
	}
	seconds := int(cfg.room.Duration.Seconds())
	if err := readPositive(getenv, "MATCH_SECONDS", &seconds); err != nil {
		return cfg, err
	}
	cfg.room.Duration = time.Duration(seconds) * time.Second
	header, err := readProxy(getenv("TRUST_PROXY"))
	if err != nil {
		return cfg, err
	}
	cfg.ipHeader = header
	return cfg, nil
}

// readProxy önümüzdeki vekilin gerçek IP'yi hangi başlığa yazdığını döner; vekil yoksa boştur.
func readProxy(text string) (string, error) {
	switch text {
	case "", "false":
		return "", nil
	case "true":
		return "X-Forwarded-For", nil
	case "cloudflare":
		return "CF-Connecting-IP", nil
	default:
		return "", fmt.Errorf("TRUST_PROXY true, false ya da cloudflare olmalı: %q", text)
	}
}

// readPositive ayar verilmişse sıfırdan büyük bir sayı olarak okur; verilmemişse dokunmaz.
func readPositive(getenv func(string) string, name string, into *int) error {
	text := getenv(name)
	if text == "" {
		return nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value <= 0 {
		return fmt.Errorf("%s sıfırdan büyük bir sayı olmalı: %q", name, text)
	}
	*into = value
	return nil
}
