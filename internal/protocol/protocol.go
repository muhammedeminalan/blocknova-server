// Package protocol telefon ile sunucu arasındaki mesajların biçimidir (JSON).
//
// Ayrı pakettir, çünkü iki taraf kullanır: sunucu (ws) ve sahte oyuncu (bot).
// Android'deki karşılığı BlockNova reposundadır. Alan adı değişirse eski uygulamalar bozulur;
// bu yüzden ad değiştirilmez, gerekiyorsa Version artırılır.
//
// Değeri sıfır, boş ya da false olan alanlar mesajda hiç yer almaz (omitempty).
// Okuyan taraf eksik alanı sıfır saymalıdır.
package protocol

import (
	"fmt"
	"strconv"

	"github.com/muhammedeminalan/blocknova-server/internal/rules"
)

// Version mesaj biçiminin sürümüdür.
const Version = 1

// Telefonun gönderdiği mesaj türleri.
const (
	Create  = "create"  // oda kur: proto, rules, name
	Join    = "join"    // koda katıl: proto, rules, name, code
	Resume  = "resume"  // kopunca geri dön: proto, rules, code, token
	Ready   = "ready"   // "orada mısın?" sorusunun cevabı
	Move    = "move"    // hamle: round, seq, slot, row, col, score, board
	Done    = "done"    // sürem bitti: round, seq (son hamlenin numarası)
	Rematch = "rematch" // tekrar oynamak istiyorum
	Leave   = "leave"   // çıkıyorum
)

// Sunucunun gönderdiği mesaj türleri.
const (
	Room     = "room"     // odadasın: code, token, expiresMs
	Opponent = "opponent" // rakibin durumu: name, connected, left
	Check    = "check"    // orada mısın?
	Start    = "start"    // tur başlıyor: round, countdownMs, durationMs, pieces
	Ack      = "ack"      // seq numarasına kadar aldım
	Progress = "progress" // rakibin puanı: score, board
	Result   = "result"   // sonuç: outcome, score, opponentScore, reason
	Closed   = "closed"   // oda kapandı: reason
	Error    = "error"    // odaya girilemedi: reason
	// Rematch iki yönde de kullanılır: sunucudan gelirse "rakibin tekrar istiyor" demektir.
)

// Error mesajının nedenleri.
const (
	RoomNotFound    = "room_not_found"
	RoomFull        = "room_full"
	UpgradeRequired = "upgrade_required" // uygulama eski
	Draining        = "server_restarting"
	ServerFull      = "server_full"
	RateLimited     = "rate_limited"
	BadMessage      = "bad_message"
)

// ClientMessage telefondan gelen mesajdır. Hangi alanların dolu olduğu Type'a bağlıdır.
type ClientMessage struct {
	Type  string `json:"type"`
	Proto int    `json:"proto,omitempty"`
	Rules int    `json:"rules,omitempty"`
	Name  string `json:"name,omitempty"`
	Code  string `json:"code,omitempty"`
	Token string `json:"token,omitempty"`
	Round int    `json:"round,omitempty"`
	Seq   int    `json:"seq,omitempty"`
	Slot  int    `json:"slot,omitempty"`
	Row   int    `json:"row,omitempty"`
	Col   int    `json:"col,omitempty"`
	Score int    `json:"score,omitempty"`
	Board string `json:"board,omitempty"`
}

// ServerMessage telefona giden mesajdır.
type ServerMessage struct {
	Type          string      `json:"type"`
	Code          string      `json:"code,omitempty"`
	Token         string      `json:"token,omitempty"`
	ExpiresMs     int64       `json:"expiresMs,omitempty"`
	Name          string      `json:"name,omitempty"`
	Connected     bool        `json:"connected,omitempty"`
	Left          bool        `json:"left,omitempty"`
	Round         int         `json:"round,omitempty"`
	CountdownMs   int64       `json:"countdownMs,omitempty"`
	DurationMs    int64       `json:"durationMs,omitempty"`
	Pieces        []rules.Set `json:"pieces,omitempty"`
	Seq           int         `json:"seq,omitempty"`
	Score         int         `json:"score,omitempty"`
	OpponentScore int         `json:"opponentScore,omitempty"`
	Board         string      `json:"board,omitempty"`
	Outcome       string      `json:"outcome,omitempty"`
	Reason        string      `json:"reason,omitempty"`
}

// FormatBoard tahtayı 16 haneli onaltılık metne çevirir.
//
// Sayı olarak göndermiyoruz: bazı JSON araçları 2^53'ten büyük sayıları yuvarlar, tahta bozulur.
func FormatBoard(board uint64) string { return fmt.Sprintf("%016x", board) }

// ParseBoard metni tahtaya çevirir.
func ParseBoard(text string) (uint64, error) {
	if len(text) != 16 {
		return 0, fmt.Errorf("tahta 16 haneli olmalı: %d", len(text))
	}
	return strconv.ParseUint(text, 16, 64)
}
