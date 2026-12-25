// Komut duelload yük testidir: aynı anda çok sayıda bot maçı yapar ve sunucunun nasıl dayandığını yazar.
//
//	duelload -rooms 200                 200 oda (400 oyuncu)
//	duelload -rooms 40 -ramp 40s        odaları 40 saniyeye yayarak açar
//
// Sınır üç işaretle anlaşılır: maçlar tamamlanmaz, bağlantılar kopar ya da cevap süresi uzar.
// Yalnızca kendi sunucunda kullan. Canlı sunucuda az oda dene: gerçek oyuncular etkilenir.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"sync"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/bot"
	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
)

func main() {
	url := flag.String("url", "ws://localhost:8080/v1/duel", "sunucu adresi")
	rooms := flag.Int("rooms", 50, "aynı anda oynanan maç sayısı")
	ramp := flag.Duration("ramp", 10*time.Second, "odaların açılmasına yayılan süre")
	every := flag.Duration("every", 2*time.Second, "hamleler arası süre")
	fakeIPs := flag.Bool("fake-ips", false, "her bota ayrı IP uydur; sunucu TRUST_PROXY=true ile çalışmalı")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	report := &report{errors: map[string]int{}}
	var matches sync.WaitGroup
	for i := range *rooms {
		matches.Go(func() {
			options := bot.Options{URL: *url, MoveEvery: *every, OnAck: report.ack, OnDrop: report.drop}
			// Gerçek oyuncular aynı anda gelmez; hepsi bir saniyede bağlansa ölçtüğümüz şey kapı olurdu.
			select {
			case <-time.After(*ramp * time.Duration(i) / time.Duration(*rooms)):
				report.match(playMatch(ctx, options, i, *fakeIPs))
			case <-ctx.Done():
			}
		})
	}
	matches.Wait()
	report.print(*rooms)
	if report.completed < *rooms {
		os.Exit(1)
	}
}

// playMatch iki botu bir odada oynatır. İki taraf aynı sonucu görmediyse hata döner.
func playMatch(ctx context.Context, options bot.Options, index int, fakeIPs bool) error {
	// Bir taraf düşerse diğeri odada boşuna beklemesin.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type outcome struct {
		result protocol.ServerMessage
		err    error
	}
	code := make(chan string, 1)
	owned := make(chan outcome, 1)
	go func() {
		owner := options
		owner.Name, owner.Header = "Robot Ada", header(fakeIPs, index*2)
		owner.OnCode = func(c string) { code <- c }
		result, err := bot.Play(ctx, owner)
		owned <- outcome{result, err}
	}()

	guest := options
	guest.Name, guest.Header = "Robot Efe", header(fakeIPs, index*2+1)
	select {
	case guest.Code = <-code:
	case first := <-owned:
		return fmt.Errorf("oda kurulamadı: %w", first.err)
	}
	second, err := bot.Play(ctx, guest)
	if err != nil {
		return fmt.Errorf("katılan oyuncu: %w", err)
	}
	first := <-owned
	switch {
	case first.err != nil:
		return fmt.Errorf("odayı kuran oyuncu: %w", first.err)
	case first.result.Reason != "score":
		return fmt.Errorf("maç normal bitmedi: %s", first.result.Reason)
	case first.result.Score != second.OpponentScore || first.result.OpponentScore != second.Score:
		return fmt.Errorf("iki taraf farklı sonuç gördü")
	}
	return nil
}

// header her bota ayrı bir IP uydurur; yoksa hepsi tek IP'nin giriş sınırına takılırdı.
func header(fakeIPs bool, player int) http.Header {
	if !fakeIPs {
		return nil
	}
	return http.Header{"X-Forwarded-For": {fmt.Sprintf("10.%d.%d.%d", player>>16&255, player>>8&255, player&255)}}
}

// report bütün maçların ortak sonucudur. Birçok goroutine yazar, bu yüzden kilitlidir.
type report struct {
	mu        sync.Mutex
	completed int
	drops     int
	waits     []time.Duration
	errors    map[string]int
}

func (r *report) ack(wait time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.waits = append(r.waits, wait)
}

func (r *report) drop(error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.drops++
}

func (r *report) match(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.errors[err.Error()]++
		return
	}
	r.completed++
}

func (r *report) print(rooms int) {
	fmt.Printf("Tamamlanan maç: %d / %d (%d oyuncu)\n", r.completed, rooms, rooms*2)
	fmt.Printf("Kopan bağlantı: %d\n", r.drops)
	if len(r.waits) > 0 {
		slices.Sort(r.waits)
		at := func(percent int) time.Duration {
			return r.waits[(len(r.waits)-1)*percent/100].Round(time.Millisecond)
		}
		fmt.Printf("Hamle cevabı:   ortanca %v, %%95 %v, %%99 %v, en uzun %v (%d hamle)\n",
			at(50), at(95), at(99), at(100), len(r.waits))
	}
	for text, count := range r.errors {
		fmt.Printf("Hata: %d kez %s\n", count, text)
	}
}
