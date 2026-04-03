package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dstart := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dstart == "" || repeat == "" {
		http.Error(w, "missing date or repeat parameter", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateLayout, nowStr)
		if err != nil {
			http.Error(w, "invalid now parameter", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprintln(w, next)
}

// Сравнение только по дате (год, месяц, день)
func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()

	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

// Количество дней в месяце
func daysInMonth(t time.Time) int {
	y, m, _ := t.Date()
	last := time.Date(y, m+1, 0, 0, 0, 0, 0, t.Location())
	_, _, d := last.Date()
	return d
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	date, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid dstart: %w", err)
	}

	parts := strings.Split(repeat, " ")

	// -------------------------
	// ПРАВИЛО "y" — ежегодно
	// -------------------------
	if len(parts) == 1 && parts[0] == "y" {
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				return date.Format(dateLayout), nil
			}
		}
	}

	// -------------------------
	// ПРАВИЛО "d N" — каждые N дней
	// -------------------------
	if len(parts) == 2 && parts[0] == "d" {
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("invalid day interval: %w", err)
		}
		if interval <= 0 || interval > 400 {
			return "", fmt.Errorf("day interval out of range")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				return date.Format(dateLayout), nil
			}
		}
	}

	// -------------------------
	// ПРАВИЛО "w 1,4,5" — дни недели
	// -------------------------
	if len(parts) == 2 && parts[0] == "w" {
		var wdAllowed [8]bool // 1..7

		for _, s := range strings.Split(parts[1], ",") {
			s = strings.TrimSpace(s)
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 7 {
				return "", fmt.Errorf("invalid weekday: %s", s)
			}
			wdAllowed[n] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}

			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7 // воскресенье
			}

			if wdAllowed[wd] {
				return date.Format(dateLayout), nil
			}
		}
	}

	// -------------------------
	// ПРАВИЛО "m ..." — дни месяца
	// -------------------------
	if parts[0] == "m" && (len(parts) == 2 || len(parts) == 3) {

		daysPart := parts[1]
		var monthsPart string
		if len(parts) == 3 {
			monthsPart = parts[2]
		}

		var dayAllowed [32]bool
		var monthAllowed [13]bool

		hasMinus1 := false
		hasMinus2 := false

		// Разбор дней
		for _, s := range strings.Split(daysPart, ",") {
			s = strings.TrimSpace(s)

			if s == "-1" {
				hasMinus1 = true
				continue
			}
			if s == "-2" {
				hasMinus2 = true
				continue
			}

			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 31 {
				return "", fmt.Errorf("invalid day of month: %s", s)
			}
			dayAllowed[n] = true
		}

		// Разбор месяцев
		limitMonths := false
		if monthsPart != "" {
			limitMonths = true
			for _, s := range strings.Split(monthsPart, ",") {
				s = strings.TrimSpace(s)
				n, err := strconv.Atoi(s)
				if err != nil || n < 1 || n > 12 {
					return "", fmt.Errorf("invalid month: %s", s)
				}
				monthAllowed[n] = true
			}
		}

		// Проверка даты
		isAllowed := func(t time.Time) bool {
			y, m, d := t.Date()
			_ = y

			if limitMonths && !monthAllowed[int(m)] {
				return false
			}

			if dayAllowed[d] {
				return true
			}

			if hasMinus1 && d == daysInMonth(t) {
				return true
			}

			if hasMinus2 && d == daysInMonth(t)-1 {
				return true
			}

			return false
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			if isAllowed(date) {
				return date.Format(dateLayout), nil
			}
		}
	}

	return "", fmt.Errorf("unsupported repeat format: %s", repeat)
}
