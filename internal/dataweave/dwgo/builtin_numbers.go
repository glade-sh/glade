package dwgo

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	numbersModule   = "dw::core::Numbers"
	mathModule      = "dw::util::Math"
	coercionsModule = "dw::util::Coercions"
	typesModule     = "dw::core::Types"
)

// Numeric parsing failures cross the engine boundary as Apex exceptions.
type apexTypeError string

func (e apexTypeError) Error() string { return string(e) }

func init() {
	numbers := make(map[string]builtinSpec)
	for name, base := range map[string]int{"Binary": 2, "Hex": 16, "RadixNumber": 0} {
		arity := 1
		if base == 0 {
			arity++
		}
		numbers["from"+name] = builtinSpec{arity, arity, func(args []value) (value, error) { return radixNumber(args, base, true) }}
		numbers["to"+name] = builtinSpec{arity, arity, func(args []value) (value, error) { return radixNumber(args, base, false) }}
	}
	projectBuiltinRegistry[numbersModule] = numbers
	mathFns := make(map[string]builtinSpec)
	for name, fn := range map[string]func(float64) float64{"acos": projectAcos, "asin": math.Asin, "atan": math.Atan, "cos": math.Cos, "sin": math.Sin, "tan": projectTan} {
		mathFns[name] = builtinSpec{1, 1, func(args []value) (value, error) { return mathUnary(name, fn, args[0]) }}
	}
	for name, op := range map[string]string{"decimalAdd": "+", "decimalSubtract": "-", "decimalMultiply": "*", "decimalDivide": "/", "decimalPow": "^"} {
		mathFns[name] = builtinSpec{2, 2, func(args []value) (value, error) { return decimalOperation(op, args[0], args[1]) }}
	}
	projectBuiltinRegistry[mathModule] = mathFns
	conversions := make(map[string]builtinSpec)
	for _, target := range []string{"Boolean", "Number", "Date", "String"} {
		maxArgs := 1
		if target == "String" {
			maxArgs = 2
		}
		conversions["to"+target] = builtinSpec{1, maxArgs, func(args []value) (value, error) { return projectCoerce(target, args) }}
	}
	projectBuiltinRegistry[coercionsModule] = conversions
	types := make(map[string]builtinSpec)
	for _, name := range []string{"String", "Number", "Boolean", "Array", "Object", "Null", "Date", "DateTime", "Time"} {
		types["is"+name+"Type"] = builtinSpec{1, 1, func(args []value) (value, error) {
			if args[0].kind != "type" {
				return value{}, gapf("type predicate requires a type")
			}
			return evalBool(args[0].text == name), nil
		}}
	}
	projectBuiltinRegistry[typesModule] = types
}

func radixNumber(args []value, base int, parse bool) (value, error) {
	v := args[0]
	if base == 0 {
		n, err := evalIndex(args[1])
		if err != nil {
			return value{}, gapf("expected integer radix")
		}
		if n < 2 || n > 36 {
			if parse {
				return value{}, apexTypeError("Radix out of range")
			}
			n = 10
		}
		base = int(n)
	}
	if parse {
		if v.kind == "null" {
			return evalNull(), nil
		}
		if v.kind != "string" {
			return value{}, gapf("radix conversion requires a String")
		}
		if len(v.text) > evalMaxNumberDigits {
			return value{}, gapf("numeric precision limit exceeded")
		}
		n, ok := new(big.Int).SetString(v.text, base)
		if !ok {
			return value{}, apexTypeError(fmt.Sprintf("For input string: \"%s\" under radix %d", v.text, base))
		}
		return evalFromNumber(new(big.Rat).SetInt(n))
	}
	if !evalIsNumber(v) {
		return value{}, gapf("radix conversion requires a Number")
	}
	n, err := evalNumber(v)
	if err != nil {
		return value{}, err
	}
	if !n.IsInt() {
		return value{}, gapf("fractional radix conversion depends on the DataWeave runtime version")
	}
	return evalText(n.Num().Text(base)), nil
}

func projectCoerce(target string, args []value) (value, error) {
	v := args[0]
	if v.kind == "null" {
		return value{}, fmt.Errorf("cannot coerce Null to %s", target)
	}
	if target != "String" && v.kind != "string" {
		return value{}, gapf("to%s requires a string", target)
	}
	options := evalNull()
	if target == "Number" {
		if strings.TrimSpace(v.text) != v.text {
			return value{}, fmt.Errorf("invalid Number")
		}
		return coercedNumber(v)
	}
	if len(args) == 2 {
		if !evalIsNumber(v) || args[1].kind != "string" {
			return value{}, gapf("toString supports numeric formats")
		}
		options = value{kind: "map", fields: []field{{name: "format", value: args[1]}}}
	}
	return evalCast(v, target, options)
}

// A rational alone cannot distinguish 1000, 1E+3 and 1.0E+3.
// Keep the coefficient's scale until the notation has been chosen.
func coercedNumber(v value) (value, error) {
	n, err := evalNumber(v)
	if err != nil {
		return value{}, err
	}
	plain, err := evalFromNumber(n)
	if err != nil || n.Sign() == 0 {
		return plain, err
	}
	text := strings.TrimLeft(v.text, "+-")
	exp := 0
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		exp, _ = strconv.Atoi(text[i+1:])
		text = text[:i]
	}
	whole, frac, _ := strings.Cut(text, ".")
	digits := strings.TrimLeft(whole+frac, "0")
	scale := len(frac) - exp
	power := len(digits) - scale - 1
	if scale >= 0 {
		if power >= -6 {
			return plain, nil
		}
		digits = strings.TrimRight(digits, "0")
	}
	if len(digits) > 1 {
		digits = digits[:1] + "." + digits[1:]
	}
	if n.Sign() < 0 {
		digits = "-" + digits
	}
	plain.text = digits + fmt.Sprintf("E%+d", power)
	return plain, nil
}

func projectAcos(x float64) float64 {
	// Avoid cancellation at the positive end of the domain.
	if x > 0 {
		return 2 * math.Asin(math.Sqrt((1-x)/2))
	}
	return math.Acos(x)
}

// Evaluate Lambert's continued fraction with guard bits on the principal
// interval. Rounding each intermediate to float64 can lose the last digit.
// Leave large argument reduction to the standard library.
func projectTan(x float64) float64 {
	if math.Abs(x) > math.Pi/2 {
		return math.Tan(x)
	}
	const prec = 160
	arg := new(big.Float).SetPrec(prec).SetFloat64(x)
	square := new(big.Float).Mul(arg, arg)
	denom := new(big.Float).SetPrec(prec).SetInt64(49)
	term := new(big.Float).SetPrec(prec)
	for k := int64(47); k >= 1; k -= 2 {
		term.Quo(square, denom)
		denom.SetInt64(k)
		denom.Sub(denom, term)
	}
	y, _ := arg.Quo(arg, denom).Float64()
	return y
}

func mathUnary(name string, fn func(float64) float64, v value) (value, error) {
	if !evalIsNumber(v) {
		return value{}, gapf("%s requires a Number", name)
	}
	n, err := evalNumber(v)
	if err != nil {
		return value{}, err
	}
	x, _ := n.Float64()
	if math.IsInf(x, 0) {
		return value{}, gapf("%s argument outside floating point range", name)
	}
	y := fn(x)
	if math.IsNaN(y) && (name == "asin" || name == "acos") {
		return evalNull(), nil
	}
	if math.IsNaN(y) || math.IsInf(y, 0) {
		return value{}, gapf("unsettled non-finite result for %s", name)
	}
	return value{kind: "decimal", text: strconv.FormatFloat(y, 'g', -1, 64)}, nil
}

func decimalOperation(op string, left, right value) (value, error) {
	if !evalIsNumber(left) || !evalIsNumber(right) {
		return value{}, gapf("decimal operations require numbers")
	}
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
	case "/":
		if b.Sign() == 0 {
			return value{}, fmt.Errorf("Division by zero")
		}
		a.Quo(a, b)
	case "^":
		if !b.IsInt() || b.Sign() < 0 || !b.Num().IsInt64() || b.Num().Int64() > evalMaxNumberDigits || (int64(a.Num().BitLen()+a.Denom().BitLen())*b.Num().Int64() > 7*evalMaxNumberDigits) {
			return value{}, gapf("decimal power outside supported range")
		}
		a.SetFrac(new(big.Int).Exp(a.Num(), b.Num(), nil), new(big.Int).Exp(a.Denom(), b.Num(), nil))
	}
	if a.Sign() == 0 {
		return evalInteger(0), nil
	}
	return evalRoundDivision(a)
}
