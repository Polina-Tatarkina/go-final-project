package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateLayout = "20060102"

func NextDate(now time.Time, startDate string, rule string) (string, error) {
	rule = strings.TrimSpace(rule)

	if rule == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.Parse(DateLayout, startDate)
	if err != nil {
		return "", fmt.Errorf("bad dstart: %w", err)
	}

	currentDay := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, now.Location(),
	)

	parts := strings.Fields(rule)

	switch parts[0] {

	case "y":
		if len(parts) != 1 {
			return "", errors.New("bad format for 'y'")
		}

		next := start
		for {
			next = next.AddDate(1, 0, 0)
			if next.After(currentDay) {
				return next.Format(DateLayout), nil
			}
		}

	case "d":
		if len(parts) != 2 {
			return "", errors.New("bad format for 'd'")
		}

		step, err := strconv.Atoi(parts[1])
		if err != nil || step < 1 || step > 400 {
			return "", errors.New("bad days interval (1..400)")
		}

		next := start
		for {
			next = next.AddDate(0, 0, step)
			if next.After(currentDay) {
				return next.Format(DateLayout), nil
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("bad format for 'w'")
		}

		allowedDays := make(map[int]bool)

		for _, s := range strings.Split(parts[1], ",") {
			v, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || v < 1 || v > 7 {
				return "", errors.New("weekday must be 1..7")
			}
			allowedDays[v] = true
		}

		cur := start
		for i := 0; i < 2000; i++ {
			cur = cur.AddDate(0, 0, 1)
			if cur.After(currentDay) {
				if allowedDays[weekday127(cur.Weekday())] {
					return cur.Format(DateLayout), nil
				}
			}
		}

		return "", errors.New("no next date found for 'w'")

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("bad format for 'm'")
		}

		type monthSet [13]bool
		type daySet struct {
			days       [32]bool
			last       bool
			beforeLast bool
		}

		var days daySet

		for _, s := range strings.Split(parts[1], ",") {
			s = strings.TrimSpace(s)

			switch s {
			case "-1":
				days.last = true
			case "-2":
				days.beforeLast = true
			default:
				v, err := strconv.Atoi(s)
				if err != nil || v < 1 || v > 31 {
					return "", errors.New("day must be 1..31 or -1/-2")
				}
				days.days[v] = true
			}
		}

		var months monthSet
		useMonths := false

		if len(parts) == 3 {
			useMonths = true
			for _, s := range strings.Split(parts[2], ",") {
				v, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil || v < 1 || v > 12 {
					return "", errors.New("month must be 1..12")
				}
				months[v] = true
			}
		}

		monthOK := func(m time.Month) bool {
			if !useMonths {
				return true
			}
			return months[int(m)]
		}

		dayOK := func(t time.Time) bool {
			if t.Day() <= 31 && days.days[t.Day()] {
				return true
			}
			last := lastDayOfMonth(t)
			if days.last && t.Day() == last {
				return true
			}
			if days.beforeLast && t.Day() == last-1 {
				return true
			}
			return false
		}

		cur := start
		for i := 0; i < 5000; i++ {
			cur = cur.AddDate(0, 0, 1)
			if cur.After(currentDay) && monthOK(cur.Month()) && dayOK(cur) {
				return cur.Format(DateLayout), nil
			}
		}

		return "", errors.New("no next date found for 'm'")

	default:
		return "", errors.New("unsupported repeat rule")
	}
}

func weekday127(w time.Weekday) int {
	if w == time.Sunday {
		return 7
	}
	return int(w)
}

func lastDayOfMonth(t time.Time) int {
	firstNext := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
	return firstNext.AddDate(0, 0, -1).Day()
}
