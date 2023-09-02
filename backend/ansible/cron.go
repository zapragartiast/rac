package ansible

import (
	"fmt"
	"strconv"
	"strings"
)

var cronDays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// OnCalendar converts a five-field cron expression to a systemd calendar
// expression. It covers numbers, *, lists, ranges and steps.
func OnCalendar(cron string) (string, error) {
	f := strings.Fields(cron)
	if len(f) != 5 {
		return "", fmt.Errorf("cron %q must have five fields", cron)
	}
	minute, err := cronField(f[0], 0)
	if err != nil {
		return "", fmt.Errorf("cron %q minute: %w", cron, err)
	}
	hour, err := cronField(f[1], 0)
	if err != nil {
		return "", fmt.Errorf("cron %q hour: %w", cron, err)
	}
	day, err := cronField(f[2], 1)
	if err != nil {
		return "", fmt.Errorf("cron %q day: %w", cron, err)
	}
	month, err := cronField(f[3], 1)
	if err != nil {
		return "", fmt.Errorf("cron %q month: %w", cron, err)
	}
	out := fmt.Sprintf("*-%s-%s %s:%s:00", month, day, hour, minute)
	if f[4] == "*" {
		return out, nil
	}
	dow, err := cronWeekday(f[4])
	if err != nil {
		return "", fmt.Errorf("cron %q weekday: %w", cron, err)
	}
	return dow + " " + out, nil
}

func cronField(f string, first int) (string, error) {
	parts := strings.Split(f, ",")
	for i, p := range parts {
		switch {
		case p == "*":
		case strings.HasPrefix(p, "*/"):
			if _, err := strconv.Atoi(p[2:]); err != nil {
				return "", fmt.Errorf("unsupported %q", p)
			}
			parts[i] = strconv.Itoa(first) + "/" + p[2:]
		case strings.Contains(p, "-"):
			lo, hi, _ := strings.Cut(p, "-")
			if !isNumber(lo) || !isNumber(hi) {
				return "", fmt.Errorf("unsupported %q", p)
			}
			parts[i] = lo + ".." + hi
		case isNumber(p):
			if len(p) == 1 {
				parts[i] = "0" + p
			}
		default:
			return "", fmt.Errorf("unsupported %q", p)
		}
	}
	return strings.Join(parts, ","), nil
}

func cronWeekday(f string) (string, error) {
	parts := strings.Split(f, ",")
	for i, p := range parts {
		lo, hi, isRange := strings.Cut(p, "-")
		a, err := day(lo)
		if err != nil {
			return "", err
		}
		parts[i] = a
		if isRange {
			b, err := day(hi)
			if err != nil {
				return "", err
			}
			parts[i] = a + ".." + b
		}
	}
	return strings.Join(parts, ","), nil
}

func day(s string) (string, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n >= len(cronDays) {
		return "", fmt.Errorf("unsupported %q", s)
	}
	return cronDays[n], nil
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
