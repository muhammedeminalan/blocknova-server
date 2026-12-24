package ws

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/muhammedeminalan/blocknova-server/internal/room"
)

const (
	// queueSize telefona gitmeyi bekleyebilecek mesaj sayısıdır.
	queueSize = 32

	// pingInterval yoklama aralığı, pingTimeout cevabın en geç geleceği süredir.
	// İkisi birlikte: ölü bağlantı en geç 10 saniyede anlaşılır.
	pingInterval = 5 * time.Second
	pingTimeout  = 5 * time.Second

	// writeTimeout tek bir mesajın gönderilmesi için tanınan süredir.
	writeTimeout = 5 * time.Second
)

// conn bir telefonun bağlantısıdır; room.Link'e uyar.
type conn struct {
	socket *websocket.Conn
	cancel context.CancelFunc // bağlantının bütün goroutine'lerini bitirir

	queue     chan []byte
	closing   chan struct{} // kapanınca: kuyruktakileri yolla ve bitir
	closeOnce sync.Once     // aynı kanalı iki kez kapatmak panic'tir; bunu önler
}

func newConn(socket *websocket.Conn, cancel context.CancelFunc) *conn {
	return &conn{
		socket: socket, cancel: cancel,
		queue: make(chan []byte, queueSize), closing: make(chan struct{}),
	}
}

// Send mesajı kuyruğa koyar ve hemen döner; odayı asla bekletmez.
//
// Kuyruk doluysa telefon yetişemiyor demektir. Beklemek bütün odayı durdururdu, mesajı atmak
// oyuncuya eksik bilgi verirdi. Bu yüzden bağlantı kesilir; telefon yeniden bağlanınca durumu
// baştan öğrenir.
func (c *conn) Send(event room.Event) { c.enqueue(encode(event)) }

func (c *conn) enqueue(message any) {
	data, err := json.Marshal(message)
	if err != nil {
		panic(err) // kendi tiplerimiz her zaman çevrilir; çevrilmiyorsa kod yanlıştır
	}
	select {
	case c.queue <- data:
	default:
		c.cancel()
	}
}

// Close kuyruktaki mesajlar gittikten sonra bağlantıyı kapatır.
func (c *conn) Close() { c.closeOnce.Do(func() { close(c.closing) }) }

// write kuyruktaki mesajları sırayla yollar. Bitince bağlantı da biter.
func (c *conn) write(ctx context.Context) {
	defer c.cancel()
	for {
		select {
		case data := <-c.queue:
			if c.writeOne(ctx, data) != nil {
				return
			}
		case <-c.closing:
			c.drain(ctx)
			return
		case <-ctx.Done():
			return
		}
	}
}

// drain kalan mesajları yollar ve kibarca kapatır. Bu olmasaydı "oda kapandı" gibi son
// mesaj telefona hiç ulaşmayabilirdi.
func (c *conn) drain(ctx context.Context) {
	for {
		select {
		case data := <-c.queue:
			if c.writeOne(ctx, data) != nil {
				return
			}
		default:
			c.socket.Close(websocket.StatusNormalClosure, "")
			return
		}
	}
}

func (c *conn) writeOne(ctx context.Context, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return c.socket.Write(ctx, websocket.MessageText, data)
}

// ping bağlantıyı düzenli yoklar. Telefon tünele girerse TCP bunu dakikalarca bildirmeyebilir;
// ping sayesinde saniyeler içinde anlarız.
func (c *conn) ping(ctx context.Context) {
	defer c.cancel()
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
			err := c.socket.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
