package ws

import (
	"sync"
	"time"
)

// bucket hız sınırıdır ("token bucket" yöntemi).
//
// Bir kova düşün: her saniye rate kadar jeton eklenir, en çok burst kadar birikir. Her mesaj bir
// jeton harcar, jeton yoksa mesaj reddedilir. Böylece kısa süreli yoğunluğa izin verilir
// (kopunca biriken hamleler gibi) ama sürekli yağdırmaya izin verilmez.
type bucket struct {
	rate   float64 // saniyede eklenen jeton
	burst  float64 // kovanın büyüklüğü
	tokens float64
	last   time.Time
}

func newBucket(rate, burst float64) *bucket {
	return &bucket{rate: rate, burst: burst, tokens: burst, last: time.Now()}
}

// allow bir jeton harcar; jeton yoksa false döner.
func (b *bucket) allow() bool {
	b.refill()
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (b *bucket) refill() {
	now := time.Now()
	b.tokens = min(b.burst, b.tokens+now.Sub(b.last).Seconds()*b.rate)
	b.last = now
}

const (
	// attemptsPerMinute bir IP'nin dakikada yapabileceği odaya girme denemesidir. Kod tahminini
	// yavaşlatır. Daha sıkı olamaz: mobil operatörler çok sayıda kişiyi aynı IP'den çıkarır.
	attemptsPerMinute = 60

	// maxTracked hafızada tutulan en çok IP sayısıdır.
	maxTracked = 10_000
)

// ipLimiter her IP için ayrı kova tutar.
type ipLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
}

func newIPLimiter() *ipLimiter { return &ipLimiter{buckets: map[string]*bucket{}} }

func (l *ipLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[ip]
	if b == nil {
		if len(l.buckets) >= maxTracked {
			l.forgetIdle()
		}
		if len(l.buckets) >= maxTracked {
			return false // çok sayıda IP'den saldırı var; bellek dolmasın
		}
		b = newBucket(attemptsPerMinute/60.0, attemptsPerMinute)
		l.buckets[ip] = b
	}
	return b.allow()
}

// forgetIdle kovası yeniden dolmuş, yani bir süredir gelmeyen IP'leri siler.
func (l *ipLimiter) forgetIdle() {
	for ip, b := range l.buckets {
		if b.refill(); b.tokens >= b.burst {
			delete(l.buckets, ip)
		}
	}
}
