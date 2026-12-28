package dwgo

import (
	"encoding/base64"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/tzdata"
)

const (
	evalMaxNumberDigits      = 4096
	evalMaxNumberFormatBytes = 256
	evalMaxBase64Bytes       = (evalMaxBytes + 2) / 3 * 4
)

var (
	evalNumberSyntax       = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE]([+-]?[0-9]+))?$`)
	evalNumberFormatSyntax = regexp.MustCompile(`^([#0]+(?:,[#0]+)*)?(?:\.(0*#*))?$`)
	evalPeriodSyntax       = regexp.MustCompile(`^([+-])?P(?:(-?[0-9]+)Y)?(?:(-?[0-9]+)M)?(?:(-?[0-9]+)D)?(?:T(?:(-?[0-9]+)H)?(?:(-?[0-9]+)M)?(?:(-?[0-9]+(?:\.[0-9]{1,9})?)S)?)?$`)
)

func evalIsNumber(v value) bool {
	return v.kind == "integer" || v.kind == "long" || v.kind == "decimal"
}

func evalIsTemporal(v value) bool {
	return v.kind == "date" || v.kind == "datetime" || v.kind == "time"
}

func evalIsType(v value, name string) bool {
	name = strings.ToLower(name)
	switch name {
	case "any":
		return true
	case "number":
		return evalIsNumber(v)
	case "array":
		return evalIsList(v)
	case "object":
		return evalIsObject(v)
	case "binary":
		return v.kind == "blob"
	case "localdatetime":
		return v.kind == "datetime" && !evalHasZone(v)
	case "localtime":
		return v.kind == "time" && !evalHasZone(v)
	default:
		return v.kind == name
	}
}

// evalKeyAsString returns a Key as a String. DataWeave coerces a Key to a
// String wherever a String is expected, so only type checks (typeOf, is) see
// the Key type. Operators, built-in calls and casts read values through this.
func evalKeyAsString(v value) value {
	if v.kind == "key" {
		// The String carries the key name only, never its attributes.
		v.kind, v.fields = "string", nil
	}
	return v
}

// evalKeysAsStrings applies evalKeyAsString to call arguments. It copies only
// when an argument changes, so callers can pass their own slices.
func evalKeysAsStrings(args []value) []value {
	for i, arg := range args {
		if arg.kind == "key" {
			out := append([]value(nil), args...)
			for j := i; j < len(out); j++ {
				out[j] = evalKeyAsString(out[j])
			}
			return out
		}
	}
	return args
}

func evalBoolean(v value) (bool, error) {
	v = evalKeyAsString(v)
	switch v.kind {
	case "boolean":
		return v.flag, nil
	case "string":
		if strings.EqualFold(v.text, "true") {
			return true, nil
		}
		if strings.EqualFold(v.text, "false") {
			return false, nil
		}
	}
	return false, fmt.Errorf("cannot coerce %s to Boolean", v.kind)
}

func evalArithmetic(op string, left, right value) (value, error) {
	a, err := evalNumber(left)
	if err != nil {
		return value{}, err
	}
	b, err := evalNumber(right)
	if err != nil {
		return value{}, err
	}
	switch op {
	case "+":
		a.Add(a, b)
	case "-":
		a.Sub(a, b)
	case "*":
		a.Mul(a, b)
	case "/", "%", "mod":
		if b.Sign() == 0 {
			return value{}, fmt.Errorf("Division by zero")
		}
		if op == "/" {
			a.Quo(a, b)
			break
		}
		ratio := new(big.Rat).Quo(a, b)
		quotient := new(big.Int).Quo(ratio.Num(), ratio.Denom())
		a.Sub(a, b.Mul(b, new(big.Rat).SetInt(quotient)))
	}
	return evalFromNumber(a)
}

func evalUnary(op string, v value) (value, error) {
	v = evalKeyAsString(v)
	switch op {
	case "!", "not":
		flag, err := evalBoolean(v)
		return evalBool(!flag), err
	case "+", "-":
		v, err := evalCastNumber(v, "Number")
		if err != nil {
			return value{}, err
		}
		if op == "+" {
			return v, nil
		}
		if strings.HasPrefix(v.text, "-") {
			v.text = v.text[1:]
		} else {
			v.text = "-" + strings.TrimPrefix(v.text, "+")
		}
		return v, nil
	default:
		return value{}, gapf("unsupported unary operator %s", op)
	}
}

func evalValidateNumber(s string) error {
	if len(s) > evalMaxNumberDigits {
		return gapf("numeric precision limit exceeded")
	}
	matches := evalNumberSyntax.FindStringSubmatch(s)
	if matches == nil {
		return fmt.Errorf("invalid Number")
	}
	if matches[1] != "" {
		exponent, err := strconv.Atoi(matches[1])
		if err != nil || exponent > evalMaxNumberDigits || exponent < -evalMaxNumberDigits {
			return gapf("numeric exponent limit exceeded")
		}
	}
	return nil
}

func evalNumber(v value) (*big.Rat, error) {
	if !evalIsNumber(v) && v.kind != "string" {
		return nil, fmt.Errorf("cannot coerce %s to Number", v.kind)
	}
	s := v.text
	if v.kind == "string" {
		s = strings.TrimSpace(s)
	}
	if err := evalValidateNumber(s); err != nil {
		return nil, err
	}
	n, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("invalid Number")
	}
	return n, nil
}

func evalIndex(v value) (int64, error) {
	n, err := evalNumber(v)
	if err != nil {
		return 0, err
	}
	if !n.IsInt() || !n.Num().IsInt64() {
		return 0, fmt.Errorf("index must be an integer within the supported range")
	}
	return n.Num().Int64(), nil
}

func evalFromNumber(n *big.Rat) (value, error) {
	if n.Sign() == 0 {
		return evalInteger(0), nil
	}
	// Bound decimal expansion before formatting it. A decimal denominator
	// factors into powers of two and five.
	denominator := new(big.Int).Set(n.Denom())
	twos := int(denominator.TrailingZeroBits())
	denominator.Rsh(denominator, uint(twos))
	five, one := big.NewInt(5), big.NewInt(1)
	fives := 0
	var quotient, remainder big.Int
	for denominator.Cmp(one) != 0 {
		quotient.QuoRem(denominator, five, &remainder)
		if remainder.Sign() != 0 {
			return evalRoundDivision(n)
		}
		denominator.Set(&quotient)
		fives++
		if fives > evalMaxNumberDigits {
			return value{}, gapf("numeric precision limit exceeded")
		}
	}
	scale := max(twos, fives)
	if scale > evalMaxNumberDigits || n.Num().BitLen() > 7*evalMaxNumberDigits {
		return value{}, gapf("numeric precision limit exceeded")
	}
	text := n.FloatString(scale)
	if len(text) > evalMaxNumberDigits {
		return value{}, gapf("numeric precision limit exceeded")
	}
	return value{kind: "decimal", text: evalTrimDecimal(text)}, nil
}

func evalRoundDivision(n *big.Rat) (value, error) {
	// Round a recurring expansion to 34 significant decimal digits, ties to even.
	a := new(big.Int).Abs(n.Num())
	b := new(big.Int).Set(n.Denom())
	exponent := len(a.String()) - len(b.String())
	if exponent >= 0 {
		if a.Cmp(new(big.Int).Mul(b, evalPowerOfTen(exponent))) < 0 {
			exponent--
		}
	} else if new(big.Int).Mul(a, evalPowerOfTen(-exponent)).Cmp(b) < 0 {
		exponent--
	}
	scale := 33 - exponent
	if scale > evalMaxNumberDigits || scale < -evalMaxNumberDigits {
		return value{}, gapf("numeric precision limit exceeded")
	}
	if scale >= 0 {
		a.Mul(a, evalPowerOfTen(scale))
	} else {
		b.Mul(b, evalPowerOfTen(-scale))
	}
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(a, b, r)
	if cmp := r.Lsh(r, 1).Cmp(b); cmp > 0 || (cmp == 0 && q.Bit(0) == 1) {
		q.Add(q, big.NewInt(1))
	}
	if n.Sign() < 0 {
		q.Neg(q)
	}
	result := new(big.Rat).SetInt(q)
	if scale >= 0 {
		result.Quo(result, new(big.Rat).SetInt(evalPowerOfTen(scale)))
		return value{kind: "decimal", text: evalTrimDecimal(result.FloatString(scale))}, nil
	}
	q.Mul(q, evalPowerOfTen(-scale))
	return value{kind: "decimal", text: q.String()}, nil
}

func evalPowerOfTen(exponent int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exponent)), nil)
}

func evalTrimDecimal(s string) string {
	if strings.Contains(s, ".") {
		return strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func evalCompare(left, right value) (int, error) {
	switch {
	case evalIsNumber(left):
		a, err := evalNumber(left)
		if err != nil {
			return 0, err
		}
		b, err := evalNumber(right)
		if err != nil {
			return 0, err
		}
		return a.Cmp(b), nil
	case left.kind == "string" || left.kind == "key":
		v, err := evalCast(right, "String", evalNull())
		if err != nil {
			return 0, err
		}
		return strings.Compare(left.text, v.text), nil
	case evalIsTemporal(left):
		a, err := evalParseTemporal(left.kind, left.text, "")
		if err != nil {
			return 0, err
		}
		b, err := evalCast(right, left.kind, evalNull())
		if err != nil {
			return 0, err
		}
		bt, err := evalParseTemporal(b.kind, b.text, "")
		if err != nil {
			return 0, err
		}
		return a.Compare(bt), nil
	}
	return 0, fmt.Errorf("cannot compare %s and %s", left.kind, right.kind)
}

func evalOption(options value, name string) (string, error) {
	return evalStringOption(options, name, false)
}

func evalStringOption(options value, name string, allowNull bool) (string, error) {
	for _, item := range options.fields {
		if item.name == name {
			if allowNull && item.value.kind == "null" {
				return "", nil
			}
			if item.value.kind != "string" {
				return "", fmt.Errorf("%s option must be a String", name)
			}
			return item.value.text, nil
		}
	}
	return "", nil
}

func evalCast(v value, typeName string, options value) (value, error) {
	if options.kind != "null" && !evalIsObject(options) {
		return value{}, fmt.Errorf("coercion options must be an Object")
	}
	if strings.EqualFold(typeName, "key") && v.kind == "key" && len(v.fields) != 0 {
		return value{}, unsupportedDataWeaveFeature("casts of attributed keys to Key")
	}
	v = evalKeyAsString(v)
	switch strings.ToLower(typeName) {
	case "any":
		return v, nil
	case "null":
		if v.kind == "null" {
			return v, nil
		}
	case "string":
		if evalIsNumber(v) {
			return evalFormatNumber(v, options)
		}
		return evalCastString(v, options)
	case "key":
		key, err := evalCastString(v, options)
		if err != nil {
			return value{}, err
		}
		key.kind = "key"
		return key, nil
	case "number", "decimal", "integer", "long":
		return evalCastNumber(v, typeName)
	case "boolean":
		flag, err := evalBoolean(v)
		return evalBool(flag), err
	case "array", "list", "query-list":
		if evalIsList(v) {
			return v, nil
		}
	case "object", "map":
		if evalIsObject(v) {
			class, err := evalOption(options, "class")
			if err != nil {
				return value{}, err
			}
			if class != "" {
				v.kind, v.class = "object", class
			}
			return v, nil
		}
	case "binary", "blob":
		if v.kind == "blob" {
			return v, nil
		}
		if v.kind == "string" {
			encoding, err := evalOption(options, "encoding")
			if err != nil {
				return value{}, err
			}
			return evalEncodeBinary(v.text, encoding)
		}
	case "date", "datetime", "localdatetime", "time", "localtime":
		return evalCastTemporal(v, typeName, options)
	case "period", "duration":
		if v.kind == "period" || v.kind == "string" {
			p, err := evalParsePeriod(v.text)
			if err != nil {
				return value{}, err
			}
			return value{kind: "period", text: p.text(v.text)}, nil
		}
	case "function":
		if v.kind == "function" {
			return v, nil
		}
	}
	return value{}, fmt.Errorf("cannot coerce %s to %s", v.kind, typeName)
}

func evalCastNumber(v value, typeName string) (value, error) {
	target := strings.ToLower(typeName)
	if !evalIsNumber(v) && v.kind != "string" {
		return value{}, fmt.Errorf("cannot coerce %s to %s", v.kind, typeName)
	}
	if v.kind == "string" {
		v.text = strings.TrimSpace(v.text)
	}
	if err := evalValidateNumber(v.text); err != nil {
		return value{}, err
	}
	if target == "number" || target == "decimal" {
		return value{kind: "decimal", text: v.text}, nil
	}
	v.kind = "decimal"
	n, err := evalIndex(v)
	if err != nil {
		return value{}, err
	}
	if target == "integer" && (n < -1<<31 || n > 1<<31-1) {
		return value{}, fmt.Errorf("Number is outside the Integer range")
	}
	return value{kind: target, text: strconv.FormatInt(n, 10)}, nil
}

func evalCastString(v value, options value) (value, error) {
	switch {
	case v.kind == "string":
		return v, nil
	case v.kind == "key" || v.kind == "type":
		return evalText(v.text), nil
	case v.kind == "boolean":
		return evalText(strconv.FormatBool(v.flag)), nil
	case evalIsNumber(v) || v.kind == "period":
		return evalText(v.text), nil
	case v.kind == "blob":
		encoding, err := evalOption(options, "encoding")
		if err != nil {
			return value{}, err
		}
		return evalDecodeBinary(v.text, encoding)
	case evalIsTemporal(v):
		pattern, err := evalOption(options, "format")
		if err != nil {
			return value{}, err
		}
		if pattern == "" {
			return evalText(v.text), nil
		}
		layout, err := evalDateLayout(pattern)
		if err != nil {
			return value{}, err
		}
		t, err := evalParseTemporal(v.kind, v.text, "")
		if err != nil {
			return value{}, err
		}
		return evalText(t.Format(layout)), nil
	}
	return value{}, fmt.Errorf("cannot coerce %s to String", v.kind)
}

func evalFormatNumber(v value, options value) (value, error) {
	pattern, err := evalStringOption(options, "format", true)
	if err != nil {
		return value{}, err
	}
	if pattern == "" {
		return evalText(v.text), nil
	}
	if len(pattern) > evalMaxNumberFormatBytes {
		return value{}, gapf("number format exceeds size limit")
	}
	match := evalNumberFormatSyntax.FindStringSubmatch(pattern)
	if match == nil || (match[1] == "" && match[2] == "") {
		return value{}, gapf("unsupported number format %q", pattern)
	}
	integer := strings.ReplaceAll(match[1], ",", "")
	requiredInteger := strings.TrimLeft(integer, "#")
	if strings.TrimRight(requiredInteger, "0") != "" {
		return value{}, gapf("unsupported number format %q", pattern)
	}

	locale, err := evalStringOption(options, "locale", true)
	if err != nil {
		return value{}, err
	}
	if locale != "" {
		return value{}, gapf("unsupported locale %q for number format", locale)
	}
	mode, err := evalStringOption(options, "roundMode", true)
	if err != nil {
		return value{}, err
	}

	number, err := evalNumber(v)
	if err != nil {
		return value{}, err
	}
	scale := len(match[2])
	scaled, err := evalRoundForNumberFormat(number, scale, mode)
	if err != nil {
		return value{}, err
	}
	digits := scaled.String()
	minInteger, minFraction := len(requiredInteger), strings.Count(match[2], "0")
	if integer == "" {
		minFraction = max(minFraction, 1)
	}
	if minInteger == 0 && minFraction == 0 {
		minInteger = 1
	}
	if padding := scale + minInteger - len(digits); padding > 0 {
		digits = strings.Repeat("0", padding) + digits
	}

	whole, fraction := digits[:len(digits)-scale], digits[len(digits)-scale:]
	if minInteger == 0 && whole == "0" {
		whole = ""
	}
	fraction = fraction[:minFraction] + strings.TrimRight(fraction[minFraction:], "0")
	if i := strings.LastIndexByte(match[1], ','); i >= 0 {
		whole = evalGroupNumberDigits(whole, len(match[1])-i-1)
	}
	if fraction != "" || strings.HasSuffix(pattern, ".") {
		whole += "." + fraction
	}
	if number.Sign() < 0 {
		whole = "-" + whole
	}
	return evalText(whole), nil
}

func evalRoundForNumberFormat(number *big.Rat, scale int, mode string) (*big.Int, error) {
	// Keep the quotient and remainder exact so ties are independent of float precision.
	numerator := new(big.Int).Abs(number.Num())
	numerator.Mul(numerator, evalPowerOfTen(scale))
	rounded, remainder := new(big.Int), new(big.Int)
	rounded.QuoRem(numerator, number.Denom(), remainder)
	roundUp := false
	switch mode {
	case "", "HALF_EVEN", "HALF_UP", "HALF_DOWN":
		// Number as String defaults to HALF_EVEN.
		comparison := remainder.Lsh(remainder, 1).Cmp(number.Denom())
		roundUp = comparison > 0 || (comparison == 0 &&
			(mode == "HALF_UP" || (mode != "HALF_DOWN" && rounded.Bit(0) == 1)))
	case "UP":
		roundUp = remainder.Sign() != 0
	case "CEILING":
		roundUp = remainder.Sign() != 0 && number.Sign() > 0
	case "FLOOR":
		roundUp = remainder.Sign() != 0 && number.Sign() < 0
	case "DOWN":
	default:
		return nil, gapf("unsupported roundMode %q for number format", mode)
	}
	if roundUp {
		rounded.Add(rounded, big.NewInt(1))
	}
	return rounded, nil
}

func evalGroupNumberDigits(digits string, size int) string {
	if len(digits) <= size {
		return digits
	}
	separators := (len(digits) - 1) / size
	first := len(digits) - separators*size
	var grouped strings.Builder
	grouped.Grow(len(digits) + separators)
	grouped.WriteString(digits[:first])
	for i := first; i < len(digits); i += size {
		grouped.WriteByte(',')
		grouped.WriteString(digits[i : i+size])
	}
	return grouped.String()
}

func evalEncoding(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "-", ""))
}

func evalEncodeBinary(s, encoding string) (value, error) {
	switch evalEncoding(encoding) {
	case "", "utf8":
		if len(s) > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
		return value{kind: "blob", text: base64.StdEncoding.EncodeToString([]byte(s))}, nil
	case "ascii", "usascii", "latin1", "iso88591":
		count := utf8.RuneCountInString(s)
		if count > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
		maxRune := rune(255)
		if name := evalEncoding(encoding); name == "ascii" || name == "usascii" {
			maxRune = 127
		}
		raw := make([]byte, 0, count)
		for _, r := range s {
			if r > maxRune {
				return value{}, fmt.Errorf("String contains characters outside %s", encoding)
			}
			raw = append(raw, byte(r))
		}
		return value{kind: "blob", text: base64.StdEncoding.EncodeToString(raw)}, nil
	default:
		return value{}, &gapError{err: fmt.Errorf("unsupported encoding %s", encoding), recoverable: true}
	}
}

func evalDecodeBinary(s, encoding string) (value, error) {
	if len(s) > evalMaxBase64Bytes {
		return value{}, evalOutputLimit()
	}
	name := evalEncoding(encoding)
	if name != "" && name != "utf8" && name != "latin1" && name != "iso88591" && name != "ascii" && name != "usascii" {
		return value{}, gapf("unsupported encoding %s", encoding)
	}
	encodedLen := len(s) - strings.Count(s, "\r") - strings.Count(s, "\n")
	if encodedLen == evalMaxBase64Bytes {
		padding := strings.Count(s, "=")
		if base64.StdEncoding.DecodedLen(encodedLen)-padding > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(s)
	if err != nil {
		return value{}, fmt.Errorf("invalid Binary")
	}
	switch name {
	case "", "utf8":
		if !utf8.Valid(raw) {
			return value{}, fmt.Errorf("Binary is not valid UTF-8")
		}
		return evalText(string(raw)), nil
	case "ascii", "usascii":
		for _, b := range raw {
			if b > 127 {
				return value{}, fmt.Errorf("Binary contains non-ASCII bytes")
			}
		}
		return evalText(string(raw)), nil
	default:
		size := len(raw)
		for _, b := range raw {
			if b >= 128 {
				size++
			}
		}
		if size > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
		var builder strings.Builder
		builder.Grow(size)
		for _, b := range raw {
			builder.WriteRune(rune(b))
		}
		return evalText(builder.String()), nil
	}
}

const (
	evalLocalDateTime = "2006-01-02T15:04:05.999999999"
	evalLocalTime     = "15:04:05.999999999"
	evalOffsetTime    = "15:04:05.999999999Z07:00"
)

func evalParseTemporal(kind, text, layout string) (time.Time, error) {
	if layout != "" {
		if t, err := time.ParseInLocation(layout, text, time.UTC); err == nil {
			return t, nil
		}
		return time.Time{}, fmt.Errorf("invalid %s for requested format", kind)
	}
	var layouts []string
	switch kind {
	case "date":
		layouts = []string{time.DateOnly}
	case "datetime":
		layouts = []string{time.RFC3339Nano, evalLocalDateTime}
	case "time":
		layouts = []string{evalOffsetTime, evalLocalTime}
	}
	for _, candidate := range layouts {
		if t, err := time.ParseInLocation(candidate, text, time.UTC); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid %s", kind)
}

func evalHasZone(v value) bool {
	text := v.text
	if v.kind == "datetime" && len(text) > len(time.DateOnly) {
		text = text[len(time.DateOnly):]
	}
	return strings.ContainsAny(text, "Z+-")
}

func evalTemporalValue(kind string, t time.Time, zone bool) (value, error) {
	if t.Year() < 0 || t.Year() > 9999 {
		return value{}, fmt.Errorf("%s is outside the supported year range", kind)
	}
	layout := time.DateOnly
	switch kind {
	case "datetime":
		layout = evalLocalDateTime
		if zone {
			layout = time.RFC3339Nano
		}
	case "time":
		layout = evalLocalTime
		if zone {
			layout = evalOffsetTime
		}
	}
	return value{kind: kind, text: t.Format(layout)}, nil
}

func evalCastTemporal(v value, typeName string, options value) (value, error) {
	target := strings.TrimPrefix(strings.ToLower(typeName), "local")
	local := strings.HasPrefix(strings.ToLower(typeName), "local")
	if v.kind != "string" && !evalIsTemporal(v) {
		return value{}, fmt.Errorf("cannot coerce %s to %s", v.kind, typeName)
	}
	pattern, err := evalOption(options, "format")
	if err != nil {
		return value{}, err
	}
	layout := ""
	if pattern != "" {
		layout, err = evalDateLayout(pattern)
		if err != nil {
			return value{}, err
		}
	}
	kind := target
	if v.kind != "string" {
		kind = v.kind
		layout = ""
	}
	t, err := evalParseTemporal(kind, v.text, layout)
	if err != nil {
		return value{}, err
	}
	if kind == "time" && target != "time" {
		return value{}, fmt.Errorf("cannot coerce Time to %s", typeName)
	}
	zone := false
	if layout != "" {
		zone = strings.Contains(layout, "Z07") || strings.Contains(layout, "-07")
	} else if kind != "date" {
		zone = evalHasZone(value{kind: kind, text: v.text})
	}
	if target == "datetime" && kind == "date" && !local {
		zone = true
	}
	return evalTemporalValue(target, t, zone && !local)
}

func evalDateLayout(pattern string) (string, error) {
	if len(pattern) > 256 {
		return "", gapf("date format exceeds size limit")
	}
	tokens := map[string]string{
		"yyyy": "2006", "uuuu": "2006", "yy": "06", "uu": "06",
		"MMMM": "January", "MMM": "Jan", "MM": "01", "M": "1",
		"dd": "02", "d": "2", "EEEE": "Monday", "EEE": "Mon",
		"HH": "15", "hh": "03", "h": "3", "mm": "04", "m": "4",
		"ss": "05", "s": "5", "a": "PM",
		"XXX": "Z07:00", "XX": "Z0700", "X": "Z07",
		"xxx": "-07:00", "xx": "-0700", "x": "-07",
		"Z": "-0700", "z": "MST",
	}
	var layout strings.Builder
	quoted := false
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if c == '\'' {
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				layout.WriteByte(c)
				i += 2
				continue
			}
			quoted = !quoted
			i++
			continue
		}
		if quoted || !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') {
			layout.WriteByte(c)
			i++
			continue
		}
		end := i + 1
		for end < len(pattern) && pattern[end] == c {
			end++
		}
		token := pattern[i:end]
		part := tokens[token]
		if c == 'S' && end-i <= 9 {
			part = strings.Repeat("0", end-i)
		}
		if part == "" {
			return "", gapf("unsupported date format symbol %s", token)
		}
		layout.WriteString(part)
		i = end
	}
	if quoted {
		return "", fmt.Errorf("unterminated quote in date format")
	}
	return layout.String(), nil
}

type evalPeriod struct {
	years, months, days int
	clock               time.Duration
}

func evalParsePeriod(text string) (evalPeriod, error) {
	if len(text) > 96 {
		return evalPeriod{}, gapf("period exceeds size limit")
	}
	match := evalPeriodSyntax.FindStringSubmatch(text)
	if match == nil || strings.HasSuffix(text, "P") || strings.HasSuffix(text, "T") {
		return evalPeriod{}, fmt.Errorf("invalid Period")
	}
	sign := 1
	if match[1] == "-" {
		sign = -1
	}
	var parts [3]int
	for i := range parts {
		s := match[i+2]
		if s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n > 4000000 || n < -4000000 {
				return evalPeriod{}, gapf("period exceeds size limit")
			}
			parts[i] = n * sign
		}
	}
	// A duration can mix signs, including on a fraction of a second.
	// Accumulate without overflowing before checking the final clock.
	var clock big.Int
	for i, unit := range []string{"h", "m", "s"} {
		if part := match[5+i]; part != "" {
			n, err := time.ParseDuration(part + unit)
			if err != nil {
				return evalPeriod{}, fmt.Errorf("period exceeds clock range")
			}
			clock.Add(&clock, big.NewInt(int64(n)))
		}
	}
	if sign < 0 {
		clock.Neg(&clock)
	}
	if !clock.IsInt64() {
		return evalPeriod{}, fmt.Errorf("period exceeds clock range")
	}
	return evalPeriod{years: parts[0], months: parts[1], days: parts[2], clock: time.Duration(clock.Int64())}, nil
}

func (p evalPeriod) text(source string) string {
	if !strings.Contains(source, "-") {
		return source
	}
	if strings.Contains(source, "T") {
		if p.years != 0 || p.months != 0 || p.days != 0 {
			return source
		}
		return durationText(p.clock)
	}
	var b strings.Builder
	b.WriteByte('P')
	for i, n := range []int{p.years, p.months, p.days} {
		if n != 0 {
			b.WriteString(strconv.Itoa(n))
			b.WriteByte("YMD"[i])
		}
	}
	if b.Len() == 1 {
		return "P0D"
	}
	return b.String()
}

func evalAddPeriod(v, period value, subtract bool) (value, error) {
	t, err := evalParseTemporal(v.kind, v.text, "")
	if err != nil {
		return value{}, err
	}
	p, err := evalParsePeriod(period.text)
	if err != nil {
		return value{}, err
	}
	if subtract {
		p.years, p.months, p.days = -p.years, -p.months, -p.days
	}
	switch v.kind {
	case "time":
		if p.years != 0 || p.months != 0 {
			return value{}, fmt.Errorf("cannot add calendar months to Time")
		}
		t = addClock(t, p.clock, subtract)
	default:
		// Changing month and year clamps the day to the target month.
		if p.years != 0 || p.months != 0 {
			year, month, day := t.Date()
			first := time.Date(year+p.years, month+time.Month(p.months), 1,
				t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
			lastDay := first.AddDate(0, 1, -1).Day()
			t = first.AddDate(0, 0, min(day, lastDay)-1)
		}
		t = t.AddDate(0, 0, p.days)
		if v.kind == "date" && p.clock != 0 {
			return value{}, fmt.Errorf("cannot add clock duration to Date")
		}
		t = addClock(t, p.clock, subtract)
	}
	return evalTemporalValue(v.kind, t, evalHasZone(v))
}

func addClock(t time.Time, clock time.Duration, subtract bool) time.Time {
	if !subtract {
		return t.Add(clock)
	}
	// The most negative duration has no positive time.Duration.
	if clock == -1<<63 {
		return t.Add(1<<63 - 1).Add(time.Nanosecond)
	}
	return t.Add(-clock)
}

func evalShiftZone(v, zone value) (value, error) {
	if (v.kind != "datetime" && v.kind != "time") || zone.kind != "string" {
		return value{}, fmt.Errorf("time zone shift expects a DateTime or Time and a String")
	}
	t, err := evalParseTemporal(v.kind, v.text, "")
	if err != nil {
		return value{}, err
	}
	location := time.UTC
	name := zone.text
	switch name {
	case "Z", "UTC", "GMT":
	default:
		offset := strings.TrimPrefix(strings.TrimPrefix(name, "UTC"), "GMT")
		z, err := time.ParseInLocation("-07:00", offset, time.UTC)
		if err == nil {
			_, seconds := z.Zone()
			location = time.FixedZone(name, seconds)
		} else {
			// "Local" and "" name the host zone or UTC in Go; neither is a
			// zone id, and the host zone must never reach script output.
			if name == "Local" || name == "" {
				return value{}, fmt.Errorf("unsupported time zone %s", name)
			}
			location, err = tzdata.Load(name)
			if err != nil {
				return value{}, fmt.Errorf("unsupported time zone %s", name)
			}
		}
	}
	return evalTemporalValue(v.kind, t.In(location), true)
}

// evalTemporalPart returns a date, time or datetime part selector such as
// .year or .minutes. Parts the value does not carry are not selected.
func evalTemporalPart(v value, name string) (value, bool) {
	t, err := evalParseTemporal(v.kind, v.text, "")
	if err != nil {
		return value{}, false
	}
	hasDate := v.kind != "time"
	hasTime := v.kind != "date"
	switch name {
	case "year", "month", "day", "dayOfWeek", "dayOfYear", "quarter":
		if !hasDate {
			return value{}, false
		}
		switch name {
		case "year":
			return evalInteger(int64(t.Year())), true
		case "month":
			return evalInteger(int64(t.Month())), true
		case "day":
			return evalInteger(int64(t.Day())), true
		case "dayOfYear":
			return evalInteger(int64(t.YearDay())), true
		case "quarter":
			return evalInteger(int64((int(t.Month())-1)/3 + 1)), true
		}
		// ISO weekday: Monday is 1, Sunday is 7.
		weekday := int64(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		return evalInteger(weekday), true
	case "hour", "minutes", "seconds", "milliseconds", "nanoseconds":
		if !hasTime {
			return value{}, false
		}
		switch name {
		case "hour":
			return evalInteger(int64(t.Hour())), true
		case "minutes":
			return evalInteger(int64(t.Minute())), true
		case "seconds":
			return evalInteger(int64(t.Second())), true
		case "milliseconds":
			return evalInteger(int64(t.Nanosecond() / 1_000_000)), true
		}
		return evalInteger(int64(t.Nanosecond())), true
	case "offsetSeconds":
		if !hasTime || !evalHasZone(v) {
			return value{}, false
		}
		_, offset := t.Zone()
		return evalInteger(int64(offset)), true
	}
	return value{}, false
}
