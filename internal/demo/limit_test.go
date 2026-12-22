package demo

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimiterRefillsOverTime(t *testing.T) {
	now := time.Now()
	l := newLimiter(2, time.Minute, func() time.Time { return now })
	if !l.allow("a") || !l.allow("a") || l.allow("a") {
		t.Fatal("burst isn't 2")
	}
	if !l.allow("b") {
		t.Fatal("one visitor's limit reached another")
	}
	now = now.Add(time.Minute)
	if !l.allow("a") || l.allow("a") {
		t.Fatal("a minute should buy exactly one more")
	}
	now = now.Add(time.Hour)
	if l.prune(); len(l.buckets) != 0 {
		t.Fatalf("%d full buckets kept", len(l.buckets))
	}
}

func TestClientKey(t *testing.T) {
	tests := []struct {
		name, remote, forwarded string
		proxies                 int
		want                    string
	}{
		{"no proxy ignores the header", "203.0.113.9:4000", "10.0.0.1", 0, "203.0.113.9"},
		{"one proxy", "10.0.0.2:4000", "203.0.113.9", 1, "203.0.113.9"},
		{"a made-up address in front", "10.0.0.2:4000", "1.2.3.4, 203.0.113.9", 1, "203.0.113.9"},
		{"two proxies", "10.0.0.2:4000", "1.2.3.4, 203.0.113.9, 10.0.0.3", 2, "203.0.113.9"},
		{"a proxy that sent nothing", "10.0.0.2:4000", "", 1, "10.0.0.2"},
		{"IPv6 by /64", "[2001:db8:1:2:3:4:5:6]:4000", "", 0, "2001:db8:1:2::/64"},
		{"IPv4 in IPv6", "[::ffff:203.0.113.9]:4000", "", 0, "203.0.113.9"},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("POST", "/api/demo", nil)
		r.RemoteAddr = tt.remote
		if tt.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tt.forwarded)
		}
		if got := clientKey(r, tt.proxies); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
