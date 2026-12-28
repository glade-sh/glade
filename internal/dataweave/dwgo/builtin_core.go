package dwgo

import (
	cryptorand "crypto/rand"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"strconv"
	"time"
)

type unsupportedCoreFeature string

func (e unsupportedCoreFeature) Error() string { return string(e) }

func coreUnavailable(name string) value {
	return value{kind: "function", call: func([]value) (value, error) {
		return value{}, unsupportedCoreFeature(name + " is unavailable in Glade")
	}}
}

func builtinNow([]value) (value, error) {
	return evalTemporalValue("datetime", time.Now(), true)
}

func builtinTypeOf(args []value) (value, error) {
	arg := args[0]
	var name string
	switch arg.kind {
	case "integer", "long", "decimal":
		name = "Number"
	case "list", "query-list":
		name = "Array"
	case "object", "map":
		name = "Object"
	case "string":
		name = "String"
	case "key":
		name = "Key"
	case "boolean":
		name = "Boolean"
	case "null":
		name = "Null"
	case "blob":
		name = "Binary"
	case "period":
		name = "Period"
	case "regex":
		name = "Regex"
	case "function":
		name = "Function"
	case "type":
		name = "Type"
	case "date":
		name = "Date"
	case "datetime":
		name = "LocalDateTime"
		if evalHasZone(arg) {
			name = "DateTime"
		}
	case "time":
		name = "LocalTime"
		if evalHasZone(arg) {
			name = "Time"
		}
	default:
		return value{}, fmt.Errorf("typeOf cannot describe %s", arg.kind)
	}
	return value{kind: "type", text: name}, nil
}

func builtinObjectParts(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		obj := args[0]
		if obj.kind == "null" {
			return obj, nil
		}
		if !evalIsObject(obj) {
			return value{}, fmt.Errorf("%s expects an Object or Null", name)
		}
		if len(obj.fields) > evalMaxItems {
			return value{}, evalCollectionLimit()
		}
		items := make([]value, len(obj.fields))
		for i, item := range obj.fields {
			switch name {
			case "keysOf":
				items[i] = value{kind: "key", text: item.name}
			case "namesOf":
				items[i] = evalText(item.name)
			case "valuesOf":
				items[i] = item.value
			case "entriesOf":
				items[i] = value{kind: "map", fields: []field{
					{name: "key", value: value{kind: "key", text: item.name}},
					{name: "value", value: item.value},
					{name: "attributes", value: value{kind: "map", fields: item.attrs}},
				}}
			}
		}
		return value{kind: "list", items: items}, nil
	}
}

func builtinNumberPredicate(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		n, err := evalNumber(args[0])
		if err != nil {
			return value{}, err
		}
		switch name {
		case "isInteger":
			return evalBool(n.IsInt()), nil
		case "isDecimal":
			return evalBool(!n.IsInt()), nil
		case "isEven":
			return evalBool(n.IsInt() && n.Num().Bit(0) == 0), nil
		default:
			return evalBool(n.IsInt() && n.Num().Bit(0) == 1), nil
		}
	}
}

func builtinPow(args []value) (value, error) {
	base, err := evalNumber(args[0])
	if err != nil {
		return value{}, err
	}
	exponent, err := evalNumber(args[1])
	if err != nil {
		return value{}, err
	}
	if exponent.IsInt() {
		if exponent.Sign() < 0 {
			if base.Sign() == 0 {
				return value{}, fmt.Errorf("zero cannot be raised to a negative power")
			}
			base.Inv(base)
		}
		power := new(big.Int).Abs(exponent.Num())
		if base.IsInt() && base.Num().BitLen() <= 1 {
			switch {
			case power.Sign() == 0:
				return evalInteger(1), nil
			case base.Sign() < 0 && power.Bit(0) == 0:
				return evalInteger(1), nil
			default:
				return evalFromNumber(base)
			}
		}
		bits := max(base.Num().BitLen(), base.Denom().BitLen())
		if !power.IsInt64() || power.Int64() > int64(7*evalMaxNumberDigits/(bits-1)) {
			return value{}, fmt.Errorf("numeric precision limit exceeded")
		}
		numerator := new(big.Int).Exp(base.Num(), power, nil)
		denominator := new(big.Int).Exp(base.Denom(), power, nil)
		return evalFromNumber(new(big.Rat).SetFrac(numerator, denominator))
	}
	b, _ := base.Float64()
	p, _ := exponent.Float64()
	result := math.Pow(b, p)
	if math.IsInf(b, 0) || math.IsInf(p, 0) || b == 0 && base.Sign() != 0 || result == 0 && base.Sign() != 0 {
		return value{}, unsupportedCoreFeature("fractional pow is outside the supported numeric range")
	}
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return value{}, fmt.Errorf("pow result is not a finite real Number")
	}
	return value{kind: "decimal", text: strconv.FormatFloat(result, 'g', -1, 64)}, nil
}

func builtinSqrt(args []value) (value, error) {
	n, err := evalNumber(args[0])
	if err != nil {
		return value{}, err
	}
	if n.Sign() < 0 {
		return value{}, gapf("unsettled non-finite result for sqrt")
	}
	num, den := new(big.Int).Sqrt(n.Num()), new(big.Int).Sqrt(n.Denom())
	if new(big.Int).Mul(num, num).Cmp(n.Num()) == 0 && new(big.Int).Mul(den, den).Cmp(n.Denom()) == 0 {
		return evalFromNumber(new(big.Rat).SetFrac(num, den))
	}
	// Core prints the shortest decimal for the floating-point root.
	// Keep the existing fallback outside the floating-point range.
	if x, _ := n.Float64(); x != 0 && !math.IsInf(x, 0) {
		return value{kind: "decimal", text: strconv.FormatFloat(math.Sqrt(x), 'g', -1, 64)}, nil
	}
	root := new(big.Float).SetPrec(160).SetRat(n)
	approx, _ := root.Sqrt(root).Rat(nil)
	return evalRoundDivision(approx)
}

func builtinUUID([]value) (value, error) {
	var id [16]byte
	if _, err := cryptorand.Read(id[:]); err != nil {
		return value{}, err
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return evalText(fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])), nil
}

func builtinRandom([]value) (value, error) {
	return value{kind: "decimal", text: strconv.FormatFloat(rand.Float64(), 'f', -1, 64)}, nil
}

func builtinRandomInt(args []value) (value, error) {
	n, err := evalNumber(args[0])
	if err != nil {
		return value{}, err
	}
	if n.Sign() <= 0 {
		return value{}, fmt.Errorf("randomInt expects a positive upper bound")
	}
	bound, remainder := new(big.Int), new(big.Int)
	bound.QuoRem(n.Num(), n.Denom(), remainder)
	if remainder.Sign() != 0 {
		bound.Add(bound, big.NewInt(1))
	}
	result, err := cryptorand.Int(cryptorand.Reader, bound)
	if err != nil {
		return value{}, err
	}
	return value{kind: "decimal", text: result.String()}, nil
}

func builtinCalendarDate(arg value) (time.Time, error) {
	switch arg.kind {
	case "date", "datetime":
		return evalParseTemporal(arg.kind, arg.text, "")
	case "string":
		if t, err := evalParseTemporal("date", arg.text, ""); err == nil {
			return t, nil
		}
		return evalParseTemporal("datetime", arg.text, "")
	default:
		return time.Time{}, fmt.Errorf("expected a Date or DateTime")
	}
}

func builtinDaysBetween(args []value) (value, error) {
	day := func(arg value) (int64, error) {
		date, err := builtinCalendarDate(arg)
		if err != nil {
			return 0, err
		}
		year, month, day := date.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400, nil
	}
	from, err := day(args[0])
	if err != nil {
		return value{}, err
	}
	to, err := day(args[1])
	if err != nil {
		return value{}, err
	}
	return evalInteger(to - from), nil
}

func builtinIsLeapYear(args []value) (value, error) {
	date, err := builtinCalendarDate(args[0])
	if err != nil {
		return value{}, err
	}
	year := date.Year()
	return evalBool(year%4 == 0 && (year%100 != 0 || year%400 == 0)), nil
}

func builtinZip(args []value) (value, error) {
	if !evalIsList(args[0]) || !evalIsList(args[1]) {
		return value{}, fmt.Errorf("zip expects two Arrays")
	}
	count := min(len(args[0].items), len(args[1].items))
	if count > evalMaxItems/2 {
		return value{}, evalCollectionLimit()
	}
	items := make([]value, count)
	for i := range items {
		items[i] = value{kind: "list", items: []value{args[0].items[i], args[1].items[i]}}
	}
	return value{kind: "list", items: items}, nil
}

func builtinUnzip(args []value) (value, error) {
	if !evalIsList(args[0]) {
		return value{}, fmt.Errorf("unzip expects an Array of Arrays")
	}
	rows := args[0].items
	width := 0
	if len(rows) > 0 {
		width = len(rows[0].items)
	}
	for _, row := range rows {
		if !evalIsList(row) {
			return value{}, fmt.Errorf("unzip expects an Array of Arrays")
		}
		width = min(width, len(row.items))
	}
	if width > 0 && len(rows) > evalMaxItems/width {
		return value{}, evalCollectionLimit()
	}
	items := make([]value, width)
	for column := range items {
		part := make([]value, len(rows))
		for i, row := range rows {
			part[i] = row.items[column]
		}
		items[column] = value{kind: "list", items: part}
	}
	return value{kind: "list", items: items}, nil
}
