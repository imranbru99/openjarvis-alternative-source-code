package runner

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	from := time.Date(2026, 1, 2, 10, 30, 0, 0, time.UTC) // a Friday
	for expr, want := range map[string]string{"0 9 * * 1-5": "2026-01-05 09:00", "*/15 * * * *": "2026-01-02 10:45", "0 0 1 * *": "2026-02-01 00:00", "0 12 * * 7": "2026-01-04 12:00", "0 0 29 2 *": "2028-02-29 00:00"} {
		if got, err := Next(expr, "UTC", from); err != nil || got.Format("2006-01-02 15:04") != want {
			t.Errorf("%s: %v %v, want %s", expr, got, err, want)
		}
	}
	if got, _ := Next("0 9 * * *", "Asia/Dhaka", from); got.UTC().Format("15:04") != "03:00" {
		t.Errorf("time zone ignored: %v", got)
	}
	for _, bad := range []string{"", "* * * *", "60 * * * *", "*/0 * * * *", "5-1 * * * *", "0 0 31 2 *"} {
		if _, err := Next(bad, "UTC", from); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}
