package runner

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Next returns the first time after from that matches a five-field cron expression.
func Next(expr, zone string, from time.Time) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, fmt.Errorf("unknown time zone %q", zone)
	}
	f := strings.Fields(expr)
	if len(f) != 5 {
		return time.Time{}, fmt.Errorf("use five fields: minute hour day month weekday")
	}
	lim, sets := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}, make([]map[int]bool, 5)
	for i, p := range f {
		if sets[i], err = cronField(p, lim[i][0], lim[i][1]); err != nil {
			return time.Time{}, err
		}
	}
	if sets[4][7] {
		sets[4][0] = true
	}
	t := from.In(loc).Truncate(time.Minute).Add(time.Minute)
	for end := from.AddDate(5, 0, 0); t.Before(end); {
		day, wd := sets[2][t.Day()], sets[4][int(t.Weekday())]
		ok := day && wd
		if f[2] != "*" && f[4] != "*" {
			ok = day || wd
		}
		switch {
		case !sets[3][int(t.Month())] || !ok:
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, loc)
		case !sets[1][t.Hour()]:
			t = t.Truncate(time.Minute).Add(time.Duration(60-t.Minute()) * time.Minute)
		case !sets[0][t.Minute()]:
			t = t.Add(time.Minute)
		default:
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("this schedule never runs")
}

func cronField(s string, lo, hi int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		rng, step, hasStep := strings.Cut(part, "/")
		n, err := 1, error(nil)
		if hasStep {
			if n, err = strconv.Atoi(step); err != nil || n < 1 {
				return nil, fmt.Errorf("invalid step in %q", part)
			}
		}
		a, b := lo, hi
		if rng != "*" {
			x, y, isRange := strings.Cut(rng, "-")
			if a, err = strconv.Atoi(x); err != nil {
				return nil, fmt.Errorf("invalid value %q", part)
			}
			b = a
			if isRange {
				if b, err = strconv.Atoi(y); err != nil {
					return nil, fmt.Errorf("invalid range %q", part)
				}
			} else if hasStep {
				b = hi
			}
		}
		if a < lo || b > hi || a > b {
			return nil, fmt.Errorf("%q is outside %d to %d", part, lo, hi)
		}
		for v := a; v <= b; v += n {
			out[v] = true
		}
	}
	return out, nil
}
