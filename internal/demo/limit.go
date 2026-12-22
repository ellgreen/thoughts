package demo

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

type bucket struct {
	left float64
	at   time.Time
}

// limiter allows burst at once for each key, then one more every every.
type limiter struct {
	mu      sync.Mutex
	burst   float64
	every   time.Duration
	now     func() time.Time
	buckets map[string]bucket
}

func newLimiter(burst int, every time.Duration, now func() time.Time) *limiter {
	return &limiter{burst: float64(burst), every: every, now: now, buckets: map[string]bucket{}}
}

func (l *limiter) filled(b bucket) float64 {
	return min(l.burst, b.left+float64(l.now().Sub(b.at))/float64(l.every))
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	left := l.burst
	if b, ok := l.buckets[key]; ok {
		left = l.filled(b)
	}
	ok := left >= 1
	if ok {
		left--
	}
	l.buckets[key] = bucket{left: left, at: l.now()}
	return ok
}

func (l *limiter) prune() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.buckets {
		if l.filled(b) >= l.burst {
			delete(l.buckets, k)
		}
	}
}

// clientKey is the address to rate limit. X-Forwarded-For is only believed
// as far as the proxies we were told about: each appends the address it saw,
// so anything further left could be made up by the visitor. IPv6 is limited
// by /64, which is what one connection is usually given.
func clientKey(r *http.Request, proxies int) string {
	addr := r.RemoteAddr
	if host, _, err := net.SplitHostPort(addr); err == nil {
		addr = host
	}
	if proxies > 0 {
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if i := len(hops) - proxies; i >= 0 && strings.TrimSpace(hops[i]) != "" {
			addr = strings.TrimSpace(hops[i])
		}
	}
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return addr
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		p, _ := ip.Prefix(64)
		return p.String()
	}
	return ip.String()
}
