package ws

import (
	"fmt"

	"github.com/muhammedeminalan/blocknova-server/internal/protocol"
	"github.com/muhammedeminalan/blocknova-server/internal/room"
)

// encode odanın olayını telefona gidecek mesaja çevirir.
//
// Oda JSON bilmesin diye çeviri buradadır. Mesaj biçimi değişirse yalnızca bu dosya değişir.
func encode(event room.Event) protocol.ServerMessage {
	switch e := event.(type) {
	case room.Joined:
		return protocol.ServerMessage{
			Type: protocol.Room, Code: e.Code, Token: e.Token, ExpiresMs: e.ExpiresIn.Milliseconds(),
		}
	case room.Opponent:
		return protocol.ServerMessage{Type: protocol.Opponent, Name: e.Name, Connected: e.Connected, Left: e.Left}
	case room.Check:
		return protocol.ServerMessage{Type: protocol.Check}
	case room.Start:
		return protocol.ServerMessage{
			Type: protocol.Start, Round: e.Round, Pieces: e.Pieces,
			CountdownMs: e.Countdown.Milliseconds(), DurationMs: e.Duration.Milliseconds(),
		}
	case room.Ack:
		return protocol.ServerMessage{Type: protocol.Ack, Seq: e.Seq}
	case room.Progress:
		return protocol.ServerMessage{Type: protocol.Progress, Score: e.Score, Board: protocol.FormatBoard(e.Board)}
	case room.Result:
		return protocol.ServerMessage{
			Type: protocol.Result, Outcome: string(e.Outcome), Reason: string(e.Reason),
			Score: e.Mine, OpponentScore: e.Theirs,
		}
	case room.RematchOffer:
		return protocol.ServerMessage{Type: protocol.Rematch}
	case room.Closed:
		return protocol.ServerMessage{Type: protocol.Closed, Reason: string(e.Reason)}
	default:
		panic(fmt.Sprintf("ws: çevrilmeyen olay %T", event)) // yeni olay eklenip burası unutulmuş
	}
}
