package vm

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

func parseLiteral(raw string) (Value, error) {
	original := raw
	if strings.HasPrefix(raw, "'") && strings.HasSuffix(raw, "'") {
		text := strings.TrimSuffix(strings.TrimPrefix(raw, "'"), "'")
		return String(unescapeApexStringLiteral(text)), nil
	}
	switch strings.ToLower(raw) {
	case "true":
		return Bool(true), nil
	case "false":
		return Bool(false), nil
	case "null":
		return Null, nil
	}
	suffix := byte(0)
	if len(raw) > 0 {
		last := raw[len(raw)-1]
		if strings.ContainsRune("LlDdFf", rune(last)) {
			suffix = last
			raw = raw[:len(raw)-1]
		}
	}
	isLong := suffix == 'L' || suffix == 'l'
	isDecimal := suffix == 'D' || suffix == 'd' || suffix == 'F' || suffix == 'f' || strings.ContainsAny(raw, ".eE")
	if isDecimal {
		value, err := decimalFromText(raw)
		if err != nil {
			return Null, fmt.Errorf("invalid decimal literal %q", original)
		}
		if suffix == 'D' || suffix == 'd' {
			return decimalAsDouble(value), nil
		}
		return value, nil
	}
	numberRaw := raw
	value, err := strconv.ParseInt(numberRaw, 10, 64)
	if err != nil {
		return Null, fmt.Errorf("invalid literal %q", raw)
	}
	out := Int(value)
	if isLong {
		out.Type = "Long"
	}
	return out, nil
}

func unescapeApexStringLiteral(text string) string {
	if !strings.ContainsAny(text, "'\\") {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if text[i] == '\'' && i+1 < len(text) && text[i+1] == '\'' {
			out.WriteByte('\'')
			i++
			continue
		}
		if text[i] != '\\' || i+1 >= len(text) {
			out.WriteByte(text[i])
			continue
		}
		i++
		switch text[i] {
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case '\\':
			out.WriteByte('\\')
		case '\'':
			out.WriteByte('\'')
		case '"':
			out.WriteByte('"')
		default:
			out.WriteByte('\\')
			out.WriteByte(text[i])
		}
	}
	return out.String()
}

func evalUnary(op string, value Value) (Value, error) {
	if value.Kind == ValueNull && (op == "-" || op == "+" || op == "~" || op == "!") {
		if op == "+" && canonicalApexScalarType(value.Type) == "String" {
			return value, nil
		}
		return Null, newNullDereferenceError("unary operand")
	}
	switch op {
	case "~":
		if value.Kind != ValueInt {
			return Null, fmt.Errorf("operator ~ requires Integer or Long, got %s", value.Kind)
		}
		return integerOperationResult(^value.Int, isLongIntValue(value)), nil
	case "!":
		boolValue, ok := booleanOperand(value)
		if !ok {
			return Null, fmt.Errorf("operator ! requires Boolean, got %s", value.Kind)
		}
		return Bool(!boolValue), nil
	case "-":
		if value.Kind == ValueDecimal {
			if isFloatBackedDecimal(value) {
				return decimalAsDouble(Decimal(-value.Decimal)), nil
			}
			if rat, ok := valueDecimalRat(value); ok {
				return decimalFromRat(new(big.Rat).Neg(rat), int64(decimalScale(value))), nil
			}
			return Decimal(-value.Decimal), nil
		}
		if value.Kind != ValueInt {
			return Null, fmt.Errorf("operator - requires numeric value, got %s", value.Kind)
		}
		return integerOperationResult(-value.Int, isLongIntValue(value)), nil
	case "+":
		return value, nil
	default:
		return Null, fmt.Errorf("unsupported unary operator %q", op)
	}
}

func evalBinary(op string, left, right Value) (Value, error) {
	if nullNumericArithmeticOperand(op, left, right) {
		if isNumeric(left) && !isFloatBackedDecimal(left) && right.Kind == ValueNull && strings.EqualFold(canonicalApexScalarType(right.Type), "Decimal") {
			return Null, newExceptionError("NullPointerException", "Argument cannot be null.")
		}
		return Null, newNullDereferenceError("arithmetic operand")
	}
	switch op {
	case "+":
		if value, ok, err := platformDateArithmetic("+", left, right); ok || err != nil {
			return value, err
		}
		if isStringConcatOperand(left) || isStringConcatOperand(right) {
			return concatApexStrings(concatStringText(left, left.String()), concatStringText(right, right.String()))
		}
		if left.Kind == ValueDecimal || right.Kind == ValueDecimal {
			return decimalBinary(op, left, right, func(a, b float64) float64 { return a + b })
		}
		return intBinary(op, left, right, func(a, b int64) int64 { return a + b })
	case "-":
		if value, ok, err := platformDateArithmetic("-", left, right); ok || err != nil {
			return value, err
		}
		if left.Kind == ValueDecimal || right.Kind == ValueDecimal {
			return decimalBinary(op, left, right, func(a, b float64) float64 { return a - b })
		}
		return intBinary(op, left, right, func(a, b int64) int64 { return a - b })
	case "*":
		if left.Kind == ValueDecimal || right.Kind == ValueDecimal {
			return decimalBinary(op, left, right, func(a, b float64) float64 { return a * b })
		}
		return intBinary(op, left, right, func(a, b int64) int64 { return a * b })
	case "/":
		if nullNumericArithmeticOperand(op, left, right) {
			return Null, newNullDereferenceError("division operand")
		}
		if left.Kind == ValueDecimal || right.Kind == ValueDecimal {
			return decimalBinary(op, left, right, func(a, b float64) float64 { return a / b })
		}
		if right.Kind == ValueInt && right.Int == 0 {
			return Null, newExceptionError("MathException", "Divide by 0")
		}
		return intBinary(op, left, right, func(a, b int64) int64 { return a / b })
	case "%":
		if right.Kind == ValueInt && right.Int == 0 {
			return Null, newExceptionError("MathException", "Divide by 0")
		}
		return intBinary(op, left, right, func(a, b int64) int64 { return a % b })
	case "<<", ">>", ">>>":
		if left.Kind == ValueNull || right.Kind == ValueNull {
			return Null, newNullDereferenceError("shift operand")
		}
		if left.Kind != ValueInt || right.Kind != ValueInt {
			return Null, fmt.Errorf("operator %s requires Integer or Long operands", op)
		}
		long := isLongIntValue(left)
		mask := int64(31)
		if long {
			mask = 63
		}
		shift := uint(right.Int & mask)
		var result int64
		switch op {
		case "<<":
			result = left.Int << shift
		case ">>":
			result = left.Int >> shift
		case ">>>":
			if long {
				result = int64(uint64(left.Int) >> shift)
			} else {
				result = int64(uint32(left.Int) >> shift)
			}
		}
		return integerOperationResult(result, long), nil
	case "==":
		return Bool(left.Equal(right)), nil
	case "!=":
		return Bool(!left.Equal(right)), nil
	case "<", "<=", ">", ">=":
		if left.Kind == ValueNull || right.Kind == ValueNull {
			// String and Id values sort after null; numeric null comparisons are false.
			if left.Kind != right.Kind && (relationalTextValue(left) || relationalTextValue(right)) {
				if op == ">" || op == ">=" {
					return Bool(left.Kind != ValueNull), nil
				}
				return Bool(right.Kind != ValueNull), nil
			}
			return Bool(false), nil
		}
		if left.Kind == ValueString && right.Kind == ValueString {
			comparison := compareApexStrings(left.Text, right.Text)
			if !strings.EqualFold(left.Type, "Id") && !strings.EqualFold(right.Type, "Id") {
				comparison = compareApexStrings(strings.ToLower(left.Text), strings.ToLower(right.Text))
			}
			switch op {
			case "<":
				return Bool(comparison < 0), nil
			case "<=":
				return Bool(comparison <= 0), nil
			case ">":
				return Bool(comparison > 0), nil
			default:
				return Bool(comparison >= 0), nil
			}
		}
		if comparable, ok := comparablePlatformTemporal(left, right); ok {
			a, b := comparable[0], comparable[1]
			switch op {
			case "<":
				return Bool(a.Before(b)), nil
			case "<=":
				return Bool(!a.After(b)), nil
			case ">":
				return Bool(a.After(b)), nil
			default:
				return Bool(!a.Before(b)), nil
			}
		}
		if comparable, ok := comparablePlatformScalarText(left, right); ok {
			a, b := comparable[0], comparable[1]
			switch op {
			case "<":
				return Bool(a < b), nil
			case "<=":
				return Bool(a <= b), nil
			case ">":
				return Bool(a > b), nil
			default:
				return Bool(a >= b), nil
			}
		}
		if !isNumeric(left) || !isNumeric(right) {
			return Null, fmt.Errorf("operator %s requires numeric operands", op)
		}
		if left.Kind == ValueDecimal || right.Kind == ValueDecimal {
			aRat, aOK := valueDecimalRat(left)
			bRat, bOK := valueDecimalRat(right)
			if aOK && bOK {
				comparison := aRat.Cmp(bRat)
				switch op {
				case "<":
					return Bool(comparison < 0), nil
				case "<=":
					return Bool(comparison <= 0), nil
				case ">":
					return Bool(comparison > 0), nil
				default:
					return Bool(comparison >= 0), nil
				}
			}
			a, b := decimalOf(left), decimalOf(right)
			switch op {
			case "<":
				return Bool(a < b), nil
			case "<=":
				return Bool(a <= b), nil
			case ">":
				return Bool(a > b), nil
			default:
				return Bool(a >= b), nil
			}
		}
		switch op {
		case "<":
			return Bool(left.Int < right.Int), nil
		case "<=":
			return Bool(left.Int <= right.Int), nil
		case ">":
			return Bool(left.Int > right.Int), nil
		default:
			return Bool(left.Int >= right.Int), nil
		}
	case "&&", "||":
		if left.Kind == ValueNull || right.Kind == ValueNull {
			return Null, newNullDereferenceError("Boolean operand")
		}
		leftBool, leftOK := booleanOperand(left)
		rightBool, rightOK := booleanOperand(right)
		if !leftOK || !rightOK {
			return Null, fmt.Errorf("operator %s requires Boolean operands", op)
		}
		if op == "&&" {
			return Bool(leftBool && rightBool), nil
		}
		return Bool(leftBool || rightBool), nil
	case "&", "|", "^":
		if nullTypedNumericArithmeticOperand(left) || nullTypedNumericArithmeticOperand(right) || left.Kind == ValueNull || right.Kind == ValueNull {
			return Null, newNullDereferenceError("bitwise operand")
		}
		if left.Kind == ValueInt && right.Kind == ValueInt {
			return intBinary(op, left, right, func(a, b int64) int64 {
				switch op {
				case "&":
					return a & b
				case "|":
					return a | b
				default:
					return a ^ b
				}
			})
		}
		leftBool, leftOK := booleanOperand(left)
		rightBool, rightOK := booleanOperand(right)
		if !leftOK || !rightOK {
			return Null, fmt.Errorf("operator %s requires Boolean operands", op)
		}
		switch op {
		case "&":
			return Bool(leftBool && rightBool), nil
		case "|":
			return Bool(leftBool || rightBool), nil
		default:
			return Bool(leftBool != rightBool), nil
		}
	default:
		return Null, fmt.Errorf("unsupported binary operator %q", op)
	}
}

func platformDateArithmetic(op string, left, right Value) (Value, bool, error) {
	if (op != "+" && op != "-") || left.Kind != ValueObject {
		return Null, false, nil
	}
	days, ok := numericDaysOperand(right)
	if !ok {
		return Null, false, nil
	}
	if op == "-" {
		days = -days
	}
	switch left.Type {
	case "Date":
		date, err := parsePlatformDate(left)
		if err != nil {
			return Null, true, err
		}
		return platformScalar("Date", date.Add(platformDayDuration(days)).Format("2006-01-02")), true, nil
	case "Datetime":
		datetime, err := parsePlatformDatetime(left)
		if err != nil {
			return Null, true, err
		}
		return platformScalar("Datetime", formatPlatformDatetime(datetime.Add(platformDayDuration(days)))), true, nil
	default:
		return Null, false, nil
	}
}

func numericDaysOperand(value Value) (float64, bool) {
	switch value.Kind {
	case ValueInt:
		return float64(value.Int), true
	case ValueDecimal:
		return value.Decimal, true
	default:
		return 0, false
	}
}

func platformDayDuration(days float64) time.Duration {
	milliseconds := math.Round(days * 24 * 60 * 60 * 1000)
	return time.Duration(milliseconds) * time.Millisecond
}

func booleanOperand(value Value) (bool, bool) {
	if value.Kind == ValueBool {
		return value.Bool, true
	}
	return false, false
}

func isStringConcatOperand(value Value) bool {
	if value.Kind == ValueString || (value.Kind == ValueNull && strings.EqualFold(canonicalApexScalarType(value.Type), "String")) {
		return true
	}
	return value.Kind == ValueObject && strings.EqualFold(value.Type, "Schema.SObjectField")
}

func concatStringText(value Value, fallback string) string {
	if text, ok := originalIDDisplayText(value); ok {
		return text
	}
	if value.Kind == ValueDecimal {
		return numericDisplayText(value)
	}
	return fallback
}

func comparablePlatformScalarText(left, right Value) ([2]string, bool) {
	if leftText, leftOK := comparableIDText(left); leftOK {
		if rightText, rightOK := comparableIDText(right); rightOK {
			return [2]string{leftText, rightText}, true
		}
	}
	if left.Kind != ValueObject || right.Kind != ValueObject || !strings.EqualFold(left.Type, right.Type) {
		return [2]string{}, false
	}
	switch strings.ToLower(left.Type) {
	case "date", "datetime", "time", "id":
	default:
		return [2]string{}, false
	}
	leftText, err := platformScalarText(left, left.Type)
	if err != nil || leftText == "" {
		return [2]string{}, false
	}
	rightText, err := platformScalarText(right, right.Type)
	if err != nil || rightText == "" {
		return [2]string{}, false
	}
	return [2]string{leftText, rightText}, true
}

func comparablePlatformTemporal(left, right Value) ([2]time.Time, bool) {
	leftTime, leftOK := comparablePlatformTemporalValue(left)
	rightTime, rightOK := comparablePlatformTemporalValue(right)
	if !leftOK || !rightOK {
		return [2]time.Time{}, false
	}
	return [2]time.Time{leftTime, rightTime}, true
}

func comparablePlatformTemporalValue(value Value) (time.Time, bool) {
	if value.Kind == ValueString {
		parsed, err := parseDatetimeTextAllowDateOnly(value.Text)
		return parsed.UTC(), err == nil
	}
	if value.Kind != ValueObject {
		return time.Time{}, false
	}
	switch strings.ToLower(value.Type) {
	case "date":
		parsed, err := platformDateInstant(value)
		return parsed.UTC(), err == nil
	case "datetime", "dateTime":
		parsed, err := parsePlatformDatetime(value)
		return parsed.UTC(), err == nil
	default:
		return time.Time{}, false
	}
}

func comparableIDText(value Value) (string, bool) {
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		text, err := platformScalarText(value, value.Type)
		return text, err == nil && text != ""
	}
	if value.Kind != ValueString {
		return "", false
	}
	if strings.EqualFold(value.Type, "Id") {
		return value.Text, value.Text != ""
	}
	if err := validateApexIDShape(value.Text); err == nil {
		return value.Text, true
	}
	return "", false
}

func nullNumericArithmeticOperand(op string, left, right Value) bool {
	switch op {
	case "+", "-", "*", "/":
		return nullTypedNumericArithmeticOperand(left) || nullTypedNumericArithmeticOperand(right)
	default:
		return false
	}
}

func nullTypedNumericArithmeticOperand(value Value) bool {
	if value.Kind != ValueNull {
		return false
	}
	switch canonicalApexScalarType(value.Type) {
	case "Decimal", "Double", "Integer", "Long":
		return true
	default:
		return false
	}
}

func intBinary(op string, left, right Value, fn func(int64, int64) int64) (Value, error) {
	if nullNumericArithmeticOperand(op, left, right) {
		return Null, newNullDereferenceError("arithmetic operand")
	}
	if left.Kind == ValueNull && right.Kind == ValueInt {
		left = Int(0)
	}
	if right.Kind == ValueNull && left.Kind == ValueInt {
		right = Int(0)
	}
	if left.Kind != ValueInt || right.Kind != ValueInt {
		return Null, fmt.Errorf("operator %s requires Integer operands", op)
	}
	return integerOperationResult(fn(left.Int, right.Int), isLongIntValue(left) || isLongIntValue(right)), nil
}

func decimalBinary(op string, left, right Value, fn func(float64, float64) float64) (Value, error) {
	if nullNumericArithmeticOperand(op, left, right) {
		return Null, newNullDereferenceError("arithmetic operand")
	}
	if left.Kind == ValueNull && isNumeric(right) {
		left = Decimal(0)
	}
	if right.Kind == ValueNull && isNumeric(left) {
		right = Decimal(0)
	}
	if !isNumeric(left) || !isNumeric(right) {
		return Null, fmt.Errorf("operator %s requires numeric operands", op)
	}
	if op == "/" {
		if rightRat, ok := valueDecimalRat(right); ok {
			if rightRat.Sign() == 0 {
				return Null, newExceptionError("MathException", "Divide by 0")
			}
		} else if decimalOf(right) == 0 {
			return Null, newExceptionError("MathException", "Divide by 0")
		}
	}
	result, ok := preciseDecimalBinary(op, left, right)
	if !ok {
		floatResult := fn(decimalOf(left), decimalOf(right))
		floatOperands := (isFloatBackedDecimal(left) || isFloatBackedDecimal(right)) &&
			(left.Kind != ValueDecimal || isFloatBackedDecimal(left)) && (right.Kind != ValueDecimal || isFloatBackedDecimal(right))
		if (math.IsInf(floatResult, 0) || math.IsNaN(floatResult)) && !floatOperands {
			return Null, fmt.Errorf("operator %s result must be finite", op)
		}
		result := Decimal(floatResult)
		if isFloatBackedDecimal(left) || isFloatBackedDecimal(right) {
			result = decimalAsDouble(result)
		}
		return result, nil
	}
	return result, nil
}

func preciseDecimalBinary(op string, left, right Value) (Value, bool) {
	// Decimal wins mixed arithmetic; a Double operand is converted using its
	// public decimal representation, including the integral .0 scale.
	if (left.Kind == ValueDecimal && !isFloatBackedDecimal(left)) ||
		(right.Kind == ValueDecimal && !isFloatBackedDecimal(right)) {
		if isFloatBackedDecimal(left) {
			var err error
			left, err = decimalFromText(doubleDisplayText(left.Decimal))
			if err != nil {
				return Null, false
			}
		}
		if isFloatBackedDecimal(right) {
			var err error
			right, err = decimalFromText(doubleDisplayText(right.Decimal))
			if err != nil {
				return Null, false
			}
		}
	}
	leftRat, ok := valueDecimalRat(left)
	if !ok {
		return Null, false
	}
	rightRat, ok := valueDecimalRat(right)
	if !ok {
		return Null, false
	}
	result := new(big.Rat)
	scale := 0
	switch op {
	case "+":
		result.Add(leftRat, rightRat)
		scale = max(decimalScale(left), decimalScale(right))
	case "-":
		result.Sub(leftRat, rightRat)
		scale = max(decimalScale(left), decimalScale(right))
	case "*":
		result.Mul(leftRat, rightRat)
		scale = decimalScale(left) + decimalScale(right)
	case "/":
		if rightRat.Sign() == 0 {
			return Null, false
		}
		return decimalDivideBigDecimal(left, right, leftRat, rightRat)
	default:
		return Null, false
	}
	out := decimalFromRat(result, int64(scale))
	if math.IsInf(out.Decimal, 0) || math.IsNaN(out.Decimal) {
		return Null, false
	}
	return out, true
}

// decimalDivideBigDecimal follows the numfmt capture: a quotient that
// terminates within 33 digits is the scaled-integer quotient (scale is the
// dividend scale minus the divisor scale plus the digits added); any other
// quotient is rounded to 33 significant digits (ties to even, per the native gap rows) and keeps every digit.
func decimalDivideBigDecimal(left, right Value, leftRat, rightRat *big.Rat) (Value, bool) {
	s1, s2 := decimalScale(left), decimalScale(right)
	unscaled := func(rat *big.Rat, scale int) (*big.Int, bool) {
		scaled := new(big.Rat).Set(rat)
		factor := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(absInt(scale))), nil))
		if scale >= 0 {
			scaled.Mul(scaled, factor)
		} else {
			scaled.Quo(scaled, factor)
		}
		return scaled.Num(), scaled.IsInt()
	}
	a, okA := unscaled(leftRat, s1)
	b, okB := unscaled(rightRat, s2)
	if okA && okB && b.Sign() != 0 {
		ten := big.NewInt(10)
		// The smallest k with a*10^k divisible by b, found from the divisor's
		// prime factors instead of trying each k; no k when it is over 33 or
		// the quotient does not terminate.
		if k, ok := decimalTerminatingShift(a, b); ok && k <= 33 {
			num := new(big.Int).Mul(a, new(big.Int).Exp(ten, big.NewInt(int64(k)), nil))
			quotient := new(big.Int).Quo(num, b)
			if len(new(big.Int).Abs(quotient).String()) > 33 {
				return decimalRound33(new(big.Rat).Quo(leftRat, rightRat))
			}
			exponent := s2 - s1 - k
			value := new(big.Rat).SetInt(quotient)
			factor := new(big.Rat).SetInt(new(big.Int).Exp(ten, big.NewInt(int64(absInt(exponent))), nil))
			if exponent >= 0 {
				value.Mul(value, factor)
			} else {
				value.Quo(value, factor)
			}
			out := decimalFromRat(value, int64(s1-s2+k))
			if math.IsInf(out.Decimal, 0) || math.IsNaN(out.Decimal) {
				return Null, false
			}
			return out, true
		}
	}
	return decimalRound33(new(big.Rat).Quo(leftRat, rightRat))
}

// decimalTerminatingShift returns the smallest k >= 0 for which a*10^k is a
// multiple of b (b != 0), and false when there is none. With g = gcd(a, b),
// a*10^k is a multiple of b exactly when b/g divides 10^k, which needs b/g to
// be 2^p * 5^q; the smallest such k is max(p, q).
func decimalTerminatingShift(a, b *big.Int) (int, bool) {
	if new(big.Int).Rem(a, b).Sign() == 0 {
		return 0, true
	}
	divisor := new(big.Int).Abs(b)
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(a), divisor)
	divisor.Quo(divisor, g)
	twos := int(divisor.TrailingZeroBits())
	divisor.Rsh(divisor, uint(twos))
	fives := 0
	five := big.NewInt(5)
	quotient, remainder := new(big.Int), new(big.Int)
	for divisor.BitLen() > 1 {
		quotient.QuoRem(divisor, five, remainder)
		if remainder.Sign() != 0 {
			return 0, false
		}
		divisor, quotient = quotient, divisor
		fives++
	}
	return max(twos, fives), true
}

// decimalRound33 rounds rat to 33 significant digits and keeps all of
// them. A carry into a 34th digit drops the last (zero) digit and one scale.
func decimalRound33(rat *big.Rat) (Value, bool) {
	return decimalRound33Wide(rat, false)
}

// decimalRound33Wide is decimalRound33 with an option to keep results beyond
// the Double range: the exact text carries the value and Decimal may be Inf,
// for the caller to clamp.
func decimalRound33Wide(rat *big.Rat, allowInf bool) (Value, bool) {
	if rat.Sign() == 0 {
		return decimalFromRat(rat, 0), true
	}
	scale := 33 - 1 - decimalRatExponent(new(big.Rat).Abs(rat))
	rounded, err := roundRatToScaleUnchecked("Decimal", rat, scale, "HALF_EVEN")
	if err != nil {
		return Null, false
	}
	units := new(big.Rat).Set(rounded)
	factor := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(absInt(int(scale)))), nil))
	if scale >= 0 {
		units.Mul(units, factor)
	} else {
		units.Quo(units, factor)
	}
	if len(new(big.Int).Abs(units.Num()).String()) > 33 {
		scale--
	}
	out := decimalFromRat(rounded, scale)
	if math.IsNaN(out.Decimal) || (!allowInf && math.IsInf(out.Decimal, 0)) {
		return Null, false
	}
	return out, true
}

func decimalRatToPrecision(value *big.Rat, precision int64) (Value, bool) {
	if value.Sign() == 0 {
		return decimalFromRat(value, 0), true
	}
	exponent := decimalRatExponent(value)
	scale := precision - 1 - exponent
	rounded, err := roundRatToScaleUnchecked("Decimal division", value, scale, "HALF_EVEN")
	if err != nil {
		return Null, false
	}
	out := decimalFromRat(rounded, scale)
	if math.IsInf(out.Decimal, 0) || math.IsNaN(out.Decimal) {
		return Null, false
	}
	out.Text = normalizeComputedDecimalText(out.Text)
	return out, true
}

func decimalRatExponent(value *big.Rat) int64 {
	numerator := new(big.Int).Abs(value.Num())
	denominator := value.Denom()
	exponent := int64(len(numerator.String()) - len(denominator.String()))
	absExponent := exponent
	if absExponent < 0 {
		absExponent = -absExponent
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(absExponent), nil)
	if exponent >= 0 {
		if numerator.Cmp(new(big.Int).Mul(denominator, factor)) < 0 {
			exponent--
		}
	} else if new(big.Int).Mul(numerator, factor).Cmp(denominator) < 0 {
		exponent--
	}
	return exponent
}

func normalizeComputedDecimalText(text string) string {
	text = strings.TrimSpace(text)
	if strings.ContainsAny(text, "eE") {
		// An exponent form carries its own scale and precision; trimming would eat the exponent digits.
		return text
	}
	if strings.Contains(text, ".") {
		text = strings.TrimRight(text, "0")
		text = strings.TrimRight(text, ".")
	}
	if text == "" || text == "-0" {
		return "0"
	}
	return text
}

// Apex evaluates Integer operations at 32 bits and Long operations at 64 bits.
// Overflow wraps before an enclosing assignment can widen the result.
func integerOperationResult(value int64, long bool) Value {
	if long {
		return longIntValue(value)
	}
	return Int(int64(int32(value)))
}

func isNumeric(value Value) bool {
	return value.Kind == ValueInt || value.Kind == ValueDecimal
}

func decimalOf(value Value) float64 {
	if value.Kind == ValueDecimal {
		return value.Decimal
	}
	return float64(value.Int)
}

func coerceAssignable(typeName string, value Value) (Value, error) {
	typeName = canonicalRuntimePlatformType(typeName)
	value.Type = canonicalRuntimePlatformType(value.Type)
	if value.Kind == ValueNull {
		value.Type = typeName
		return value, nil
	}
	canonicalType := canonicalApexScalarType(typeName)
	switch canonicalType {
	case "Integer", "Long":
		if value.Kind == ValueInt {
			return integerValueForType(value, canonicalType), nil
		}
	case "Decimal", "Double":
		if value.Kind == ValueInt {
			decimal, err := decimalFromText(strconv.FormatInt(value.Int, 10))
			if err != nil {
				return Null, err
			}
			if strings.EqualFold(canonicalType, "Double") {
				return decimalAsDouble(decimal), nil
			}
			return decimal, nil
		}
		if value.Kind == ValueDecimal {
			if strings.EqualFold(canonicalType, "Double") {
				return decimalAsDouble(value), nil
			}
			if isFloatBackedDecimal(value) {
				return decimalFromDouble(value.Decimal)
			}
			return value, nil
		}
	case "Boolean":
		if value.Kind == ValueBool {
			return value, nil
		}
	case "String":
		if value.Kind == ValueString {
			return value, nil
		}
		if idText, ok := typedIDValueText(value); ok {
			return String(displayIDText(idText)), nil
		}
		if text, ok := platformScalarObjectText(value); ok {
			return String(text), nil
		}
	case "Id":
		if value.Kind == ValueString {
			return value, nil
		}
	case "Object":
		return value, nil
	}
	if value.Kind == ValueObject {
		if strings.EqualFold(typeName, value.Type) || platformTokenTypeAlias(value.Type, typeName) {
			return value, nil
		}
		return Null, fmt.Errorf("cannot assign %s to %s", value.Type, typeName)
	}
	if collectionBase(typeName) == "List" && value.Kind == ValueList {
		return coerceCollectionValue(typeName, value)
	}
	if collectionBase(typeName) == "List" && value.Kind == ValueMap {
		if records, ok := queryResultRecordsList(value); ok {
			return coerceCollectionValue(typeName, records)
		}
	}
	if collectionBase(typeName) == "Set" && value.Kind == ValueSet {
		return coerceCollectionValue(typeName, value)
	}
	if isMapType(typeName) && value.Kind == ValueMap {
		return coerceCollectionValue(typeName, value)
	}
	return Null, fmt.Errorf("cannot assign %s to %s", value.Kind, typeName)
}

func canonicalApexScalarType(typeName string) string {
	typeName = canonicalRuntimePlatformType(typeName)
	switch {
	case strings.EqualFold(typeName, "Integer"):
		return "Integer"
	case strings.EqualFold(typeName, "Long"):
		return "Long"
	case strings.EqualFold(typeName, "Decimal"):
		return "Decimal"
	case strings.EqualFold(typeName, "Double"):
		return "Double"
	case strings.EqualFold(typeName, "Boolean"):
		return "Boolean"
	case strings.EqualFold(typeName, "String"):
		return "String"
	case strings.EqualFold(typeName, "Id"):
		return "Id"
	case strings.EqualFold(typeName, "Object"):
		return "Object"
	default:
		return typeName
	}
}

func canonicalRuntimePlatformType(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return typeName
	}
	if keyType, valueType, ok := mapTypeArgs(typeName); ok {
		return joined(typeName, "Map<", canonicalRuntimePlatformType(keyType), ",", canonicalRuntimePlatformType(valueType), ">")
	}
	if base := collectionBase(typeName); base != "" {
		if elementType, ok := collectionElementType(typeName); ok {
			return joined(typeName, base, "<", canonicalRuntimePlatformType(elementType), ">")
		}
		return base
	}
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		var buf asciiLowerBuffer
		switch string(buf.lower(rest)) {
		case "type", "object", "list", "set", "map", "iterable", "iterator", "stubprovider", "callable", "httpcalloutmock", "statuscode":
			return rest
		}
	}
	return typeName
}

func ensureAssignable(typeName string, value Value) error {
	_, err := coerceAssignable(typeName, value)
	return err
}

func coerceCollectionValue(typeName string, value Value) (Value, error) {
	if value.Type != "" && !strings.EqualFold(value.Type, typeName) && value.Runtime == "" {
		value.Runtime = value.Type
	}
	value.Type = typeName
	switch value.Kind {
	case ValueList:
		elementType, ok := collectionElementType(typeName)
		if !ok {
			return value, nil
		}
		if strings.EqualFold(elementType, "SObject") && len(value.Coll.GetList()) == 0 {
			if runtimeElementType, ok := collectionElementType(value.Runtime); ok && !collectionElementCarriesSObjectType(runtimeElementType) {
				value.Runtime = ""
			}
			value.Static = typeName
			return value, nil
		}
		for i, item := range value.Coll.GetList() {
			coerced, err := coerceAssignable(elementType, item)
			if err != nil {
				return Null, err
			}
			value.Coll.GetList()[i] = coerced
		}
	case ValueSet:
		elementType, ok := collectionElementType(typeName)
		if !ok {
			return value, nil
		}
		return coerceSetEntries(value, elementType, coerceAssignable)
	}
	return value, nil
}

func collectionElementCarriesSObjectType(typeName string) bool {
	typeName = canonicalRuntimePlatformType(typeName)
	if prefix, rest, ok := strings.Cut(strings.TrimSpace(typeName), "."); ok && strings.EqualFold(prefix, "Schema") {
		typeName = rest
	}
	if strings.Contains(typeName, ".") {
		typeName = shortTypeName(typeName)
	}
	if strings.EqualFold(typeName, "SObject") {
		return true
	}
	if strings.EqualFold(typeName, "AggregateResult") {
		return false
	}
	return isCommonSObjectTypeName(typeName) || isCustomObjectLikeName(typeName)
}

func constructValue(typeName string, args []Value) (Value, error) {
	switch {
	case collectionBase(typeName) == "List":
		value := List(args...)
		return coerceCollectionValue(typeName, value)
	case collectionBase(typeName) == "Set":
		value := Set(args...)
		return coerceCollectionValue(typeName, value)
	case isMapType(typeName):
		if len(args) != 0 {
			return Null, fmt.Errorf("Map constructor does not accept positional values")
		}
		value := Map()
		value.Type = typeName
		return value, nil
	default:
		if len(args) != 0 {
			return Null, fmt.Errorf("%s constructor does not accept arguments", typeName)
		}
		return Object(typeName), nil
	}
}

func collectionElementType(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if strings.HasSuffix(typeName, "[]") {
		element := strings.TrimSpace(strings.TrimSuffix(typeName, "[]"))
		return element, element != ""
	}
	inner, ok := genericArgList(typeName)
	if !ok {
		return "", false
	}
	element, _, more := cutTypeArg(inner)
	if more || element == "" {
		return "", false
	}
	return element, true
}

func mapTypeArgs(typeName string) (string, string, bool) {
	inner, ok := genericArgList(typeName)
	if !ok {
		return "", "", false
	}
	key, rest, more := cutTypeArg(inner)
	if !more || key == "" {
		return "", "", false
	}
	value, _, more := cutTypeArg(rest)
	if more || value == "" {
		return "", "", false
	}
	return key, value, true
}

func genericTypeArgs(typeName string) ([]string, bool) {
	rest, ok := genericArgList(typeName)
	if !ok {
		return nil, false
	}
	var args []string
	for more := true; more; {
		var arg string
		if arg, rest, more = cutTypeArg(rest); arg == "" {
			return nil, false
		}
		args = append(args, arg)
	}
	return args, true
}

// genericArgList returns what stands between the outer angle brackets.
func genericArgList(typeName string) (string, bool) {
	open := strings.IndexByte(typeName, '<')
	if open < 0 || !strings.HasSuffix(typeName, ">") {
		return "", false
	}
	return typeName[open+1 : len(typeName)-1], true
}

// cutTypeArg takes the first argument off a list of type arguments. more says
// that a comma followed it, and rest is what stands behind that comma.
func cutTypeArg(list string) (arg, rest string, more bool) {
	depth := 0
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				return strings.TrimSpace(list[:i]), list[i+1:], true
			}
		}
	}
	return strings.TrimSpace(list), "", false
}

// joined concatenates parts, and returns whole itself when it reads the same.
func joined(whole string, parts ...string) string {
	rest := whole
	for _, part := range parts {
		var ok bool
		if rest, ok = strings.CutPrefix(rest, part); !ok {
			return strings.Join(parts, "")
		}
	}
	if rest != "" {
		return strings.Join(parts, "")
	}
	return whole
}
