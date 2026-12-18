package service

import (
	"testing"
	"time"
)

func newTestLimiter(clock *time.Time) *LoginLimiter {
	l := NewLoginLimiter()
	l.now = func() time.Time { return *clock }
	return l
}

func TestLoginLimiterLocksAfterFiveFailures(t *testing.T) {
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := newTestLimiter(&clock)

	for i := 1; i <= 4; i++ {
		remaining, lockedFor := l.RecordFailure("10.0.0.1", "admin")
		if lockedFor != 0 {
			t.Fatalf("percobaan ke-%d: belum boleh dikunci", i)
		}
		if remaining != 5-i {
			t.Fatalf("percobaan ke-%d: sisa = %d, seharusnya %d", i, remaining, 5-i)
		}
	}
	if locked, _ := l.Check("10.0.0.1", "admin"); locked {
		t.Fatal("belum boleh dikunci setelah 4 kali gagal")
	}

	_, lockedFor := l.RecordFailure("10.0.0.1", "Admin ")
	if lockedFor != 15*time.Minute {
		t.Fatalf("percobaan ke-5 harus mengunci 15 menit, dapat %v", lockedFor)
	}
	if locked, wait := l.Check("10.0.0.1", "admin"); !locked || wait != 15*time.Minute {
		t.Fatalf("harus terkunci 15 menit, dapat locked=%v wait=%v", locked, wait)
	}

	// IP lain untuk username yang sama belum terkunci.
	if locked, _ := l.Check("10.0.0.2", "admin"); locked {
		t.Fatal("IP lain tidak boleh ikut terkunci")
	}

	clock = clock.Add(15*time.Minute + time.Second)
	if locked, _ := l.Check("10.0.0.1", "admin"); locked {
		t.Fatal("kunci harus terbuka setelah 15 menit")
	}
}

func TestLoginLimiterSuccessResetsCounter(t *testing.T) {
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := newTestLimiter(&clock)

	for i := 0; i < 4; i++ {
		l.RecordFailure("10.0.0.1", "admin")
	}
	l.RecordSuccess("10.0.0.1", "admin")

	remaining, lockedFor := l.RecordFailure("10.0.0.1", "admin")
	if lockedFor != 0 || remaining != 4 {
		t.Fatalf("setelah login berhasil hitungan harus mulai lagi, dapat sisa=%d kunci=%v", remaining, lockedFor)
	}
}

func TestLoginLimiterWindowExpires(t *testing.T) {
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := newTestLimiter(&clock)

	for i := 0; i < 4; i++ {
		l.RecordFailure("10.0.0.1", "admin")
	}
	clock = clock.Add(16 * time.Minute)

	remaining, lockedFor := l.RecordFailure("10.0.0.1", "admin")
	if lockedFor != 0 || remaining != 4 {
		t.Fatalf("kegagalan lama (>15 menit) tidak boleh dihitung, dapat sisa=%d kunci=%v", remaining, lockedFor)
	}
}

func TestLoginLimiterLocksIPTryingManyUsernames(t *testing.T) {
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := newTestLimiter(&clock)

	var lockedFor time.Duration
	for i := 0; i < 20; i++ {
		_, lockedFor = l.RecordFailure("10.0.0.9", "user"+string(rune('a'+i)))
	}
	if lockedFor == 0 {
		t.Fatal("IP yang mencoba 20 username berbeda harus dikunci")
	}
	if locked, _ := l.Check("10.0.0.9", "admin"); !locked {
		t.Fatal("IP yang terkunci tidak boleh mencoba username lain")
	}
}

func TestLoginLimiterLocksUsernameFromManyIPs(t *testing.T) {
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	l := newTestLimiter(&clock)

	for i := 0; i < 20; i++ {
		l.RecordFailure("10.0.1."+string(rune('0'+i%10))+string(rune('0'+i/10)), "admin")
	}
	if locked, _ := l.Check("10.9.9.9", "admin"); !locked {
		t.Fatal("username yang ditebak dari banyak IP harus dikunci")
	}
}
