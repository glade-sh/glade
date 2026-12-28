package dwgo

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const (
	datesModule   = "dw::core::Dates"
	periodsModule = "dw::core::Periods"
	timerModule   = "dw::util::Timer"
)

func init() {
	dates := map[string]builtinSpec{"date": {1, 1, projectDate}}
	for _, unit := range []string{"Hour", "Day", "Week", "Month", "Year"} {
		dates["atBeginningOf"+unit] = builtinSpec{1, 1, func(args []value) (value, error) { return beginningOf(unit, args[0]) }}
	}
	projectBuiltinRegistry[datesModule] = dates
	periods := make(map[string]builtinSpec)
	for _, unit := range []string{"years", "months", "days", "hours", "minutes", "seconds"} {
		periods[unit] = builtinSpec{1, 1, func(args []value) (value, error) { return projectPeriod(unit, args[0]) }}
	}
	projectBuiltinRegistry[periodsModule] = periods
	projectBuiltinRegistry[timerModule] = map[string]builtinSpec{
		"toMilliseconds":      {1, 1, projectMilliseconds},
		"currentMilliseconds": {0, 0, func([]value) (value, error) { return evalInteger(time.Now().UnixMilli()), nil }},
	}
}

func projectDate(args []value) (value, error) {
	v := args[0]
	if !evalIsObject(v) || len(v.fields) != 3 {
		return value{}, gapf("date requires year, month and day")
	}
	var y, m, d int
	for _, f := range v.fields {
		n, err := evalIndex(f.value)
		if err != nil || n < 0 || n > 9999 {
			return value{}, fmt.Errorf("invalid date component")
		}
		switch f.name {
		case "year":
			y = int(n)
		case "month":
			m = int(n)
		case "day":
			d = int(n)
		default:
			return value{}, gapf("unsupported date component %s", f.name)
		}
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if t.Year() != y || int(t.Month()) != m || t.Day() != d {
		return value{}, fmt.Errorf("invalid Date")
	}
	return evalTemporalValue("date", t, false)
}

func beginningOf(unit string, v value) (value, error) {
	if v.kind == "null" {
		return value{}, fmt.Errorf("atBeginningOf%s requires a date", unit)
	}
	if v.kind != "datetime" && (v.kind != "date" || unit == "Hour" || unit == "Day") {
		return value{}, gapf("unsupported atBeginningOf%s argument %s", unit, v.kind)
	}
	t, err := evalParseTemporal(v.kind, v.text, "")
	if err != nil {
		return value{}, err
	}
	year, month, day := t.Date()
	hour := 0
	switch unit {
	case "Hour":
		hour = t.Hour()
	case "Week":
		day -= int(t.Weekday())
	case "Month":
		day = 1
	case "Year":
		day, month = 1, time.January
	}
	return evalTemporalValue(v.kind, time.Date(year, month, day, hour, 0, 0, 0, t.Location()), evalHasZone(v))
}

func projectMilliseconds(args []value) (value, error) {
	v := args[0]
	if v.kind == "null" {
		return value{}, fmt.Errorf("toMilliseconds requires a DateTime")
	}
	if v.kind != "datetime" || !evalHasZone(v) {
		return value{}, gapf("toMilliseconds requires a zoned DateTime")
	}
	t, err := evalParseTemporal(v.kind, v.text, "")
	if err != nil {
		return value{}, err
	}
	return evalInteger(t.UnixMilli()), nil
}

func projectPeriod(unit string, v value) (value, error) {
	n, err := evalNumber(v)
	if err != nil {
		return value{}, err
	}
	if unit == "years" || unit == "months" || unit == "days" && n.IsInt() {
		if !n.IsInt() {
			return value{}, fmt.Errorf("%s expects a whole number", unit)
		}
		if !n.Num().IsInt64() || n.Num().Int64() > 4000000 || n.Num().Int64() < -4000000 {
			return value{}, gapf("period exceeds size limit")
		}
		suffix := strings.ToUpper(unit[:1])
		if n.Sign() == 0 {
			suffix = "D"
		}
		return value{kind: "period", text: "P" + n.Num().String() + suffix}, nil
	}
	scale := map[string]time.Duration{"days": 24 * time.Hour, "hours": time.Hour, "minutes": time.Minute, "seconds": time.Second}[unit]
	n.Mul(n, big.NewRat(int64(scale), 1))
	if !n.IsInt() || !n.Num().IsInt64() {
		return value{}, gapf("period exceeds nanosecond precision or clock range")
	}
	return value{kind: "period", text: durationText(time.Duration(n.Num().Int64()))}, nil
}

// Each component carries its own sign. Whole days are calendar periods,
// but fractional days and all smaller units are clock durations.
func durationText(d time.Duration) string {
	var b strings.Builder
	b.WriteString("PT")
	for _, p := range []struct {
		unit   time.Duration
		suffix string
	}{{time.Hour, "H"}, {time.Minute, "M"}} {
		if q := d / p.unit; q != 0 {
			b.WriteString(strconv.FormatInt(int64(q), 10))
			b.WriteString(p.suffix)
		}
		d %= p.unit
	}
	if d != 0 || b.Len() == 2 {
		if d < 0 {
			b.WriteByte('-')
			d = -d
		}
		b.WriteString(strconv.Itoa(int(d / time.Second)))
		if ns := d % time.Second; ns != 0 {
			b.WriteString(strings.TrimRight(fmt.Sprintf(".%09d", int64(ns)), "0"))
		}
		b.WriteByte('S')
	}
	return b.String()
}
