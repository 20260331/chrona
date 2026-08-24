package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chrona/chrona/internal/domain"
)

// NextCron supports the documented five-field cron form with '*', integers,
// comma lists, ranges, and step values such as */15 or 1-10/2.
func NextCron(expression, timezone string, after time.Time) (time.Time, error) {
	parts := strings.Fields(expression)
	if len(parts) != 5 {
		return time.Time{}, fmt.Errorf("cron expression needs five fields")
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}
	sets := make([]map[int]bool, 5)
	limits := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}
	for i := range parts {
		sets[i], err = parseField(parts[i], limits[i][0], limits[i][1])
		if err != nil {
			return time.Time{}, fmt.Errorf("cron field %d: %w", i+1, err)
		}
	}
	candidate := after.In(loc).Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < 527040; i++ { // one leap year of minutes
		if sets[0][candidate.Minute()] && sets[1][candidate.Hour()] && sets[2][candidate.Day()] && sets[3][int(candidate.Month())] && sets[4][domain.CronWeekday(candidate.Weekday())] {
			return candidate.UTC(), nil
		}
		candidate = candidate.Add(time.Minute)
	}
	return time.Time{}, fmt.Errorf("no next cron occurrence in one year")
}

func parseField(raw string, min, max int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, token := range strings.Split(raw, ",") {
		step := 1
		base := token
		if before, after, ok := strings.Cut(token, "/"); ok {
			base = before
			var err error
			step, err = strconv.Atoi(after)
			if err != nil || step < 1 {
				return nil, fmt.Errorf("invalid step %q", token)
			}
		}
		start, end := min, max
		if base != "*" {
			if left, right, ok := strings.Cut(base, "-"); ok {
				var err error
				start, err = strconv.Atoi(left)
				if err != nil {
					return nil, err
				}
				end, err = strconv.Atoi(right)
				if err != nil {
					return nil, err
				}
			} else {
				var err error
				start, err = strconv.Atoi(base)
				if err != nil {
					return nil, err
				}
				end = start
			}
		}
		if start < min || end > max || start > end {
			return nil, fmt.Errorf("value %q outside %d..%d", token, min, max)
		}
		for v := start; v <= end; v += step {
			out[v] = true
		}
	}
	return out, nil
}
