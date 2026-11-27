package app

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// rule allows max hits per key within one window.
type rule struct {
	name   string
	max    int
	window time.Duration
}

var (
	authRule   = rule{"auth", 10, time.Minute}
	signupRule = rule{"signup", 5, time.Hour}
	// wrong passwords for one account: tight from one address, looser in total,
	// so a stranger cannot easily lock the owner out
	failureRule        = rule{"failure", 10, 15 * time.Minute}
	accountFailureRule = rule{"account-failure", 100, 15 * time.Minute}
	// links of one kind mailed to one address
	mailRule = rule{"mail", 5, 24 * time.Hour}
)

// A flood of different keys must not grow the table without bound.
const maxBuckets = 100_000

// ponytail: in-memory fixed windows, reset on restart; move them to the
// database or the proxy when more than one process serves requests.
type limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	ends time.Time
	hits int
}

func newLimiter() *limiter { return &limiter{buckets: map[string]*bucket{}} }

// The key starts with what identifies the account, so forget can find it.
func (l *limiter) bucket(r rule, key string) *bucket {
	now := time.Now()
	name := r.name + "|" + key
	b := l.buckets[name]
	if b == nil || now.After(b.ends) {
		if len(l.buckets) >= maxBuckets {
			clear(l.buckets)
		}
		b = &bucket{ends: now.Add(r.window)}
		l.buckets[name] = b
	}
	return b
}

// allow counts a hit and reports whether it is within the limit.
func (l *limiter) allow(r rule, key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.bucket(r, key)
	b.hits++
	return b.hits <= r.max
}

// full reports whether the limit is used up, without counting.
func (l *limiter) full(r rule, key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.bucket(r, key).hits >= r.max
}

// refund gives a hit back, for a request that did not do the limited thing.
func (l *limiter) refund(r rule, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.bucket(r, key).hits--
}

// forget clears the failures of an account, from every address.
func (l *limiter) forget(from, total rule, account string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, total.name+"|"+account)
	for name := range l.buckets {
		if strings.HasPrefix(name, from.name+"|"+account+" ") {
			delete(l.buckets, name)
		}
	}
}

// purge forgets finished windows, and the addresses in them.
func (l *limiter) purge() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, b := range l.buckets {
		if time.Now().After(b.ends) {
			delete(l.buckets, key)
		}
	}
}

// clientAddress is the connection address, or the header a trusted reverse proxy
// sets. Setting the header name without such a proxy lets anyone fake it. A
// repeated or listed value is ignored: part of it may come from the client.
func (a *App) clientAddress(r *http.Request) string {
	if a.cfg.ClientIPHeader != "" {
		if values := r.Header.Values(a.cfg.ClientIPHeader); len(values) == 1 {
			if address, err := netip.ParseAddr(strings.TrimSpace(values[0])); err == nil {
				return network(address)
			}
		}
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if address, err := netip.ParseAddr(host); err == nil {
		return network(address)
	}
	return host
}

// network groups IPv6 by /64, which one subscriber usually holds whole.
func network(address netip.Addr) string {
	address = address.Unmap()
	if address.Is6() {
		if prefix, err := address.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return address.String()
}

var errTooMany = &problem{http.StatusTooManyRequests, "Too many attempts, try again later"}

// open serves a route that needs no session, limited per address.
func (a *App) open(next func(http.ResponseWriter, *http.Request) error, rules ...rule) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		address := a.clientAddress(r)
		for _, rule := range rules {
			if !a.limit.allow(rule, address) {
				fail(w, errTooMany)
				return
			}
		}
		if err := next(w, r); err != nil {
			fail(w, err)
		}
	}
}
