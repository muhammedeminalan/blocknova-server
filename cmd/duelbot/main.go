// Komut duelbot sunucuyu telefon olmadan dener.
//
//	duelbot                  iki bot birbiriyle bir maç yapar
//	duelbot -code ABC234     telefonunda kurduğun odaya bot rakip gelir
//	duelbot -create          bot oda kurar; ekrana yazdığı kodu telefonda girersin
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/muhammedeminalan/blocknova-server/internal/bot"
	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
)

func main() {
	url := flag.String("url", "ws://localhost:8080/v1/duel", "sunucu adresi")
	code := flag.String("code", "", "girilecek odanın kodu")
	create := flag.Bool("create", false, "oda kur ve rakip bekle")
	every := flag.Duration("every", 2*time.Second, "hamleler arası süre")
	drop := flag.Duration("drop", 0, "oyunun bu anında bağlantıyı bilerek kopar")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	options := bot.Options{URL: *url, Name: "Robot Efe", Code: *code, MoveEvery: *every, DropAfter: *drop}
	options.OnDrop = func(err error) { fmt.Println("Bağlantı koptu, geri dönülüyor:", err) }
	var err error
	switch {
	case *code != "":
		err = play(ctx, options)
	case *create:
		options.OnCode = func(code string) { fmt.Println("Oda kodu:", code) }
		err = play(ctx, options)
	default:
		err = playBoth(ctx, options)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Hata:", err)
		os.Exit(1)
	}
}

// play tek botla oynar ve sonucu yazar.
func play(ctx context.Context, options bot.Options) error {
	result, err := bot.Play(ctx, options)
	if err != nil {
		return fmt.Errorf("%s: %w", options.Name, err)
	}
	fmt.Printf("%s: %s (%d - %d, %s)\n",
		options.Name, title(result), result.Score, result.OpponentScore, result.Reason)
	return nil
}

func title(result protocol.ServerMessage) string {
	return map[string]string{"won": "kazandı", "lost": "kaybetti", "draw": "berabere", "void": "maç sayılmadı"}[result.Outcome]
}

// playBoth iki botu aynı odada buluşturur.
func playBoth(ctx context.Context, options bot.Options) error {
	code := make(chan string, 1)
	finished := make(chan error, 1)
	go func() {
		owner := options
		owner.Name = "Robot Ada"
		owner.OnCode = func(c string) { fmt.Println("Oda kodu:", c); code <- c }
		finished <- play(ctx, owner)
	}()
	select {
	case options.Code = <-code:
	case err := <-finished:
		return err // oda kurulamadı
	}
	options.DropAfter = 0
	if err := play(ctx, options); err != nil {
		return err
	}
	return <-finished
}
