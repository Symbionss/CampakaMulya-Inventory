package service

import (
	"strings"
	"sync"
	"time"
)

// LoginLimiter membatasi percobaan login yang gagal agar password tidak bisa
// ditebak berulang-ulang. Data disimpan di memori: cukup untuk satu instance
// backend, dan akan kosong kembali bila server dimulai ulang.
//
// Ada tiga hitungan yang dijaga sekaligus:
//   - per IP + username: batas utama (mis. 5x salah → dikunci sementara)
//   - per IP: mencegah satu perangkat mencoba banyak username
//   - per username: mencegah tebakan dari banyak IP ke satu akun
type LoginLimiter struct {
	mu sync.Mutex

	maxPerIPUser   int
	maxPerIP       int
	maxPerUsername int
	window         time.Duration
	lockDuration   time.Duration
	now            func() time.Time

	entries map[string]*loginAttempt
	calls   int
}

type loginAttempt struct {
	failures    int
	windowStart time.Time
	lockedUntil time.Time
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{
		maxPerIPUser:   5,
		maxPerIP:       20,
		maxPerUsername: 20,
		window:         15 * time.Minute,
		lockDuration:   15 * time.Minute,
		now:            time.Now,
		entries:        make(map[string]*loginAttempt),
	}
}

func limiterKeys(ip, username string) []string {
	username = strings.ToLower(strings.TrimSpace(username))
	return []string{"iu|" + ip + "|" + username, "ip|" + ip, "u|" + username}
}

func (l *LoginLimiter) limitFor(key string) int {
	switch {
	case strings.HasPrefix(key, "iu|"):
		return l.maxPerIPUser
	case strings.HasPrefix(key, "ip|"):
		return l.maxPerIP
	default:
		return l.maxPerUsername
	}
}

// Check mengembalikan lama waktu tunggu bila percobaan login sedang dikunci.
func (l *LoginLimiter) Check(ip, username string) (locked bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	for _, key := range limiterKeys(ip, username) {
		if e, ok := l.entries[key]; ok && now.Before(e.lockedUntil) {
			if wait := e.lockedUntil.Sub(now); wait > retryAfter {
				retryAfter = wait
			}
		}
	}
	return retryAfter > 0, retryAfter
}

// RecordFailure mencatat login gagal dan mengembalikan sisa percobaan untuk
// pasangan IP + username, serta lama kunci bila batas baru saja terlampaui.
func (l *LoginLimiter) RecordFailure(ip, username string) (remaining int, lockedFor time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	remaining = l.maxPerIPUser
	for _, key := range limiterKeys(ip, username) {
		e, ok := l.entries[key]
		if !ok || now.Sub(e.windowStart) > l.window {
			e = &loginAttempt{windowStart: now}
			l.entries[key] = e
		}
		e.failures++

		limit := l.limitFor(key)
		if e.failures >= limit {
			e.lockedUntil = now.Add(l.lockDuration)
			e.failures = 0
			e.windowStart = now
			lockedFor = l.lockDuration
		}
		if strings.HasPrefix(key, "iu|") {
			remaining = limit - e.failures
			if e.failures == 0 {
				remaining = 0
			}
		}
	}
	return remaining, lockedFor
}

// RecordSuccess menghapus hitungan gagal untuk pasangan IP + username.
// Hitungan per IP dan per username tetap disimpan agar tidak bisa "direset"
// hanya dengan login benar ke akun lain.
func (l *LoginLimiter) RecordSuccess(ip, username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, limiterKeys(ip, username)[0])
}

// sweep membuang data lama secara berkala agar memori tidak terus bertambah.
func (l *LoginLimiter) sweep(now time.Time) {
	l.calls++
	if l.calls%100 != 0 {
		return
	}
	for key, e := range l.entries {
		if now.After(e.lockedUntil) && now.Sub(e.windowStart) > l.window {
			delete(l.entries, key)
		}
	}
}
