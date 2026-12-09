package security

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Limiter implements a thread-safe in-memory sliding-window rate limiter.
type Limiter struct {
	mu        sync.Mutex
	failures  map[string][]time.Time
	lastPrune time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{
		failures:  map[string][]time.Time{},
		lastPrune: time.Now(),
	}
}

func (l *Limiter) pruneLocked(now time.Time) {
	if now.Sub(l.lastPrune) < 5*time.Minute && len(l.failures) < 1000 {
		return
	}
	l.lastPrune = now
	cutoff := now.Add(-15 * time.Minute)
	for k, list := range l.failures {
		recent := list[:0]
		for _, ts := range list {
			if ts.After(cutoff) {
				recent = append(recent, ts)
			}
		}
		if len(recent) == 0 {
			delete(l.failures, k)
		} else {
			l.failures[k] = recent
		}
	}
}

func (l *Limiter) Blocked(key string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	cutoff := now.Add(-15 * time.Minute)
	recent := l.failures[key][:0]
	for _, ts := range l.failures[key] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) == 0 {
		delete(l.failures, key)
		return false
	}
	l.failures[key] = recent
	return len(recent) >= 10
}

func (l *Limiter) Allow(key string, limit int, window time.Duration) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	cutoff := now.Add(-window)
	recent := l.failures[key][:0]
	for _, ts := range l.failures[key] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) >= limit {
		l.failures[key] = recent
		return false
	}
	l.failures[key] = append(recent, now)
	return true
}

func (l *Limiter) RecordFailure(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	l.failures[key] = append(l.failures[key], now)
}

func (l *Limiter) Reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func ClientKey(r *http.Request, scope string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	ip := host
	if parsed := net.ParseIP(host); parsed != nil && parsed.IsLoopback() {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				if candidate := strings.TrimSpace(parts[i]); candidate != "" {
					ip = candidate
					break
				}
			}
		}
	}
	return scope + ":" + ip
}
