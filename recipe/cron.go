package recipe

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// cronDays names cron's weekdays, where both 0 and 7 are Sunday.
var cronDays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// OnCalendar converts a five-field cron expression to a systemd calendar
// expression. It covers numbers, *, lists, ranges and steps. It lives here so
// validate refuses what a deploy could not render, before a server exists.
func OnCalendar(cron string) (string, error) {
	f := strings.Fields(cron)
	if len(f) != 5 {
		return "", fmt.Errorf("%q must have five fields: minute, hour, day of month, month and day of week", cron)
	}
	fields := []struct {
		name          string
		first, lo, hi int
	}{
		{"minute", 0, 0, 59},
		{"hour", 0, 0, 23},
		{"day of month", 1, 1, 31},
		{"month", 1, 1, 12},
	}
	out := make([]string, len(fields))
	for i, spec := range fields {
		s, err := cronField(f[i], spec.first, spec.lo, spec.hi)
		if err != nil {
			return "", fmt.Errorf("%q %s: %w", cron, spec.name, err)
		}
		out[i] = s
	}
	calendar := fmt.Sprintf("*-%s-%s %s:%s:00", out[3], out[2], out[1], out[0])
	if f[4] == "*" {
		return calendar, nil
	}
	dow, err := cronWeekday(f[4])
	if err != nil {
		return "", fmt.Errorf("%q day of week: %w", cron, err)
	}
	return dow + " " + calendar, nil
}

func cronField(f string, first, lo, hi int) (string, error) {
	if f == "*" {
		return f, nil
	}
	parts := strings.Split(f, ",")
	for i, p := range parts {
		switch {
		case strings.HasPrefix(p, "*/"):
			step, err := cronNumber(p[2:], 1, hi)
			if err != nil {
				return "", fmt.Errorf("step: %w", err)
			}
			parts[i] = fmt.Sprintf("%d/%d", first, step)
		case strings.Contains(p, "-"):
			from, to, err := cronRange(p, lo, hi)
			if err != nil {
				return "", err
			}
			parts[i] = fmt.Sprintf("%d..%d", from, to)
		default:
			n, err := cronNumber(p, lo, hi)
			if err != nil {
				return "", err
			}
			parts[i] = fmt.Sprintf("%02d", n)
		}
	}
	return strings.Join(parts, ","), nil
}

func cronWeekday(f string) (string, error) {
	parts := strings.Split(f, ",")
	for i, p := range parts {
		if !strings.Contains(p, "-") {
			n, err := cronNumber(p, 0, 7)
			if err != nil {
				return "", err
			}
			parts[i] = cronDays[n]
			continue
		}
		from, to, err := cronRange(p, 0, 7)
		if err != nil {
			return "", err
		}
		if from == 0 && to == 7 {
			return "", errors.New("0-7 names Sunday at both ends; use *")
		}
		parts[i] = cronDays[from] + ".." + cronDays[to]
	}
	return strings.Join(parts, ","), nil
}

func cronRange(p string, lo, hi int) (from, to int, err error) {
	a, b, _ := strings.Cut(p, "-")
	if from, err = cronNumber(a, lo, hi); err != nil {
		return 0, 0, err
	}
	if to, err = cronNumber(b, lo, hi); err != nil {
		return 0, 0, err
	}
	if from > to {
		return 0, 0, fmt.Errorf("range %q runs backwards", p)
	}
	return from, to, nil
}

func cronNumber(s string, lo, hi int) (int, error) {
	if s == "" || len(s) > 2 || strings.Trim(s, "0123456789") != "" {
		return 0, fmt.Errorf("%q is not supported; use numbers, *, lists, ranges and */step", s)
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < lo || n > hi {
		return 0, fmt.Errorf("%d is outside %d-%d", n, lo, hi)
	}
	return n, nil
}
