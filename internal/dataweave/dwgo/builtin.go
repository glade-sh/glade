package dwgo

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

type builtinSpec struct {
	min, max int
	call     func([]value) (value, error)
}

var builtinCore = map[string]builtinSpec{
	"upper":      {1, 1, builtinTransformString("upper", strings.ToUpper)},
	"lower":      {1, 1, builtinTransformString("lower", strings.ToLower)},
	"trim":       {1, 1, builtinTransformString("trim", strings.TrimSpace)},
	"isBlank":    {1, 1, builtinIsBlank},
	"startsWith": {2, 2, builtinStringPredicate("startsWith", strings.HasPrefix)},
	"endsWith":   {2, 2, builtinStringPredicate("endsWith", strings.HasSuffix)},
	"contains":   {2, 2, builtinContains},
	"sizeOf":     {1, 1, builtinSizeOf},
	"isEmpty":    {1, 1, builtinIsEmpty},
	"sum":        {1, 1, builtinAggregate("sum")},
	"avg":        {1, 1, builtinAggregate("avg")},
	"min":        {1, 1, builtinExtreme("min")},
	"max":        {1, 1, builtinExtreme("max")},
	"abs":        {1, 1, builtinRound("abs")},
	"ceil":       {1, 1, builtinRound("ceil")},
	"floor":      {1, 1, builtinRound("floor")},
	"round":      {1, 1, builtinRound("round")},
	"mod":        {2, 2, builtinMod},
	"flatten":    {1, 1, builtinFlatten},
	"matches":    {2, 2, func(args []value) (value, error) { return regexPredicate("matches", args) }},
	"match":      {2, 2, func(args []value) (value, error) { return regexGroups("match", args) }},
	"scan":       {2, 2, func(args []value) (value, error) { return regexGroups("scan", args) }},
	"splitBy":    {2, 2, builtinSplitBy},
	"joinBy":     {2, 2, builtinJoinBy},
	"log":        {1, 2, builtinLog},
	"read":       {1, 3, builtinRead},
	"write":      {1, 3, builtinWrite},

	"now":         {0, 0, builtinNow},
	"typeOf":      {1, 1, builtinTypeOf},
	"keysOf":      {1, 1, builtinObjectParts("keysOf")},
	"valuesOf":    {1, 1, builtinObjectParts("valuesOf")},
	"namesOf":     {1, 1, builtinObjectParts("namesOf")},
	"entriesOf":   {1, 1, builtinObjectParts("entriesOf")},
	"pow":         {2, 2, builtinPow},
	"sqrt":        {1, 1, builtinSqrt},
	"uuid":        {0, 0, builtinUUID},
	"random":      {0, 0, builtinRandom},
	"randomInt":   {1, 1, builtinRandomInt},
	"isInteger":   {1, 1, builtinNumberPredicate("isInteger")},
	"isDecimal":   {1, 1, builtinNumberPredicate("isDecimal")},
	"isEven":      {1, 1, builtinNumberPredicate("isEven")},
	"isOdd":       {1, 1, builtinNumberPredicate("isOdd")},
	"daysBetween": {2, 2, builtinDaysBetween},
	"isLeapYear":  {1, 1, builtinIsLeapYear},
	"zip":         {2, 2, builtinZip},
	"unzip":       {1, 1, builtinUnzip},
}

func builtinValue(name string) (value, bool) {
	if target, ok := strings.CutPrefix(name, "java!"); ok && target != "" {
		return builtinDenied("java!", "Java interop"), true
	}
	switch name {
	case "envVar", "envVars", "dw::System::envVar", "dw::System::envVars":
		return builtinDenied(name, "Environment access"), true
	case "readUrl", "readURL", "dw::Core::readUrl", "dw::Core::readURL":
		return value{kind: "function", call: func([]value) (value, error) {
			return value{}, unsupportedCoreFeature("External resource access is disabled: " + name)
		}}, true
	case "dw::Runtime::prop", "dw::Runtime::props":
		return builtinDenied(name, "Host property access"), true
	}
	switch strings.TrimPrefix(name, "dw::Core::") {
	case "evaluateCompatibilityFlag", "xsiType", "logDebug", "logError", "logInfo", "logWarn", "logWith":
		return coreUnavailable(name), true
	}

	short := strings.TrimPrefix(name, "dw::Core::")
	spec, ok := builtinCore[short]
	if !ok {
		return value{}, false
	}
	// typeOf reports the argument's own type; every other built-in reads a
	// Key as the String it coerces to.
	coerceKeys := short != "typeOf"
	fn := value{kind: "function", call: func(args []value) (value, error) {
		if len(args) < spec.min || len(args) > spec.max {
			if spec.min == spec.max {
				return value{}, fmt.Errorf("%s expects %d arguments, got %d", name, spec.min, len(args))
			}
			return value{}, fmt.Errorf("%s expects %d to %d arguments, got %d", name, spec.min, spec.max, len(args))
		}
		if coerceKeys {
			args = evalKeysAsStrings(args)
		}
		return spec.call(args)
	}}
	if spec.min == spec.max {
		fn.class = strconv.Itoa(spec.min)
	}
	return fn, true
}

// Denials are callable values so aliases and unused branches can resolve them.
func builtinDenied(name, access string) value {
	return value{kind: "function", call: func([]value) (value, error) {
		return value{}, fmt.Errorf("%s is disabled: %s", access, name)
	}}
}

func builtinTransformString(name string, transform func(string) string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		switch args[0].kind {
		case "null":
			return args[0], nil
		case "string":
			return evalText(transform(args[0].text)), nil
		default:
			return value{}, fmt.Errorf("%s expects a String", name)
		}
	}
}

func builtinStringPredicate(name string, match func(string, string) bool) func([]value) (value, error) {
	return func(args []value) (value, error) {
		if args[0].kind == "null" {
			return value{kind: "boolean"}, nil
		}
		if args[0].kind != "string" || args[1].kind != "string" {
			return value{}, fmt.Errorf("%s expects two Strings", name)
		}
		return value{kind: "boolean", flag: match(args[0].text, args[1].text)}, nil
	}
}

func builtinIsBlank(args []value) (value, error) {
	switch arg := args[0]; arg.kind {
	case "null":
		return value{kind: "boolean", flag: true}, nil
	case "string":
		return value{kind: "boolean", flag: strings.TrimSpace(arg.text) == ""}, nil
	default:
		return value{}, fmt.Errorf("isBlank expects a String or Null")
	}
}

func builtinSizeOf(args []value) (value, error) {
	arg := args[0]
	var size int
	switch arg.kind {
	case "null":
		return arg, nil
	case "list", "query-list":
		size = len(arg.items)
	case "map", "object":
		size = len(arg.fields)
	case "string":
		size = utf8.RuneCountInString(arg.text)
	case "integer", "long", "decimal":
		size = len(arg.text)
	case "blob":
		data, err := base64.StdEncoding.Strict().DecodeString(arg.text)
		if err != nil {
			return value{}, fmt.Errorf("sizeOf expects a valid Binary value")
		}
		size = len(data)
	default:
		return value{}, fmt.Errorf("sizeOf does not accept %s", arg.kind)
	}
	return value{kind: "decimal", text: strconv.Itoa(size)}, nil
}

func builtinIsEmpty(args []value) (value, error) {
	arg := args[0]
	switch arg.kind {
	case "null":
		return value{kind: "boolean", flag: true}, nil
	case "string":
		return value{kind: "boolean", flag: arg.text == ""}, nil
	case "list", "query-list":
		return value{kind: "boolean", flag: len(arg.items) == 0}, nil
	case "map", "object":
		return value{kind: "boolean", flag: len(arg.fields) == 0}, nil
	default:
		return value{}, fmt.Errorf("isEmpty does not accept %s", arg.kind)
	}
}

func builtinContains(args []value) (value, error) {
	if args[0].kind == "null" {
		return value{kind: "boolean"}, nil
	}
	e := evaluator{ctx: context.Background()}
	return e.contains(args[0], args[1])
}

func builtinAggregate(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		arg := args[0]
		if !evalIsList(arg) {
			return value{}, fmt.Errorf("%s expects an Array of Numbers", name)
		}
		total := new(big.Rat)
		for _, item := range arg.items {
			if !evalIsNumber(item) {
				return value{}, fmt.Errorf("%s expects an Array of Numbers", name)
			}
			n, err := evalNumber(item)
			if err != nil {
				return value{}, err
			}
			total.Add(total, n)
		}
		if name == "avg" {
			if len(arg.items) == 0 {
				return value{}, fmt.Errorf("avg expects at least one Number")
			}
			total.Quo(total, big.NewRat(int64(len(arg.items)), 1))
		}
		return evalFromNumber(total)
	}
}

func builtinExtreme(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		if !evalIsList(args[0]) {
			return value{}, fmt.Errorf("%s expects an Array", name)
		}
		items := args[0].items
		if len(items) == 0 {
			return value{kind: "null"}, nil
		}
		best := items[0]
		for _, item := range items {
			if best.kind != item.kind && !(evalIsNumber(best) && evalIsNumber(item)) {
				return value{}, fmt.Errorf("%s expects values of the same type", name)
			}
			cmp, err := evalCompare(item, best)
			if err != nil {
				return value{}, err
			}
			if name == "min" && cmp < 0 || name == "max" && cmp > 0 {
				best = item
			}
		}
		return best, nil
	}
}

func builtinRound(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		if !evalIsNumber(args[0]) {
			return value{}, fmt.Errorf("%s expects a Number", name)
		}
		n, err := evalNumber(args[0])
		if err != nil {
			return value{}, err
		}
		switch name {
		case "abs":
			return evalFromNumber(n.Abs(n))
		case "round":
			whole, _ := new(big.Int).SetString(n.FloatString(0), 10)
			return evalFromNumber(n.SetInt(whole))
		}
		whole, remainder := new(big.Int), new(big.Int)
		whole.QuoRem(n.Num(), n.Denom(), remainder)
		if name == "ceil" && remainder.Sign() > 0 {
			whole.Add(whole, big.NewInt(1))
		}
		if name == "floor" && remainder.Sign() < 0 {
			whole.Sub(whole, big.NewInt(1))
		}
		return evalFromNumber(n.SetInt(whole))
	}
}

func builtinMod(args []value) (value, error) {
	if !evalIsNumber(args[0]) || !evalIsNumber(args[1]) {
		return value{}, fmt.Errorf("mod expects two Numbers")
	}
	return evalArithmetic("mod", args[0], args[1])
}

func builtinFlatten(args []value) (value, error) {
	arg := args[0]
	if arg.kind == "null" {
		return arg, nil
	}
	if !evalIsList(arg) {
		return value{}, fmt.Errorf("flatten expects an Array")
	}
	result := value{kind: "list"}
	for _, item := range arg.items {
		items := []value{item}
		if evalIsList(item) {
			items = item.items
		}
		if len(items) > evalMaxItems-len(result.items) {
			return value{}, evalCollectionLimit()
		}
		result.items = append(result.items, items...)
	}
	return result, nil
}

func builtinSplitBy(args []value) (value, error) {
	if args[0].kind == "null" {
		return args[0], nil
	}
	if args[0].kind != "string" {
		return value{}, fmt.Errorf("splitBy expects a String and a String or Regex separator")
	}
	var parts []string
	switch args[1].kind {
	case "regex":
		pattern, err := compileRegex(args[1], false)
		if err != nil {
			return value{}, err
		}
		parts = pattern.Split(args[0].text, evalMaxItems+1)
	case "string":
		parts = strings.SplitN(args[0].text, args[1].text, evalMaxItems+1)
	default:
		return value{}, fmt.Errorf("splitBy expects a String or Regex separator")
	}
	if len(parts) > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	items := make([]value, len(parts))
	for i, part := range parts {
		items[i] = value{kind: "string", text: part}
	}
	return value{kind: "list", items: items}, nil
}

func builtinJoinBy(args []value) (value, error) {
	if args[0].kind == "null" {
		return args[0], nil
	}
	if !evalIsList(args[0]) || args[1].kind != "string" {
		return value{}, fmt.Errorf("joinBy expects an Array and a String separator")
	}
	var out strings.Builder
	separator := args[1].text
	for i, item := range args[0].items {
		if item.kind == "null" {
			return value{}, fmt.Errorf("joinBy cannot join a Null item")
		}
		part, err := evalCast(item, "String", evalNull())
		if err != nil {
			return value{}, err
		}
		size := len(part.text)
		if i != 0 {
			size += len(separator)
		}
		if size > evalMaxBytes-out.Len() {
			return value{}, evalOutputLimit()
		}
		if i != 0 {
			out.WriteString(separator)
		}
		out.WriteString(part.text)
	}
	return value{kind: "string", text: out.String()}, nil
}

func builtinLog(args []value) (value, error) {
	if len(args) == 2 && args[0].kind != "string" {
		return value{}, fmt.Errorf("log expects a String prefix")
	}
	return args[len(args)-1], nil
}

func builtinFormat(name string, args []value) (format, error) {
	f := format{mime: "application/dw"}
	if len(args) >= 2 {
		if args[1].kind != "string" {
			return format{}, fmt.Errorf("%s expects a String media type", name)
		}
		f.mime = args[1].text
	}
	if len(args) == 3 {
		if !evalIsObject(args[2]) {
			return format{}, fmt.Errorf("%s expects an Object of format properties", name)
		}
		f.options = make(map[string]value, len(args[2].fields))
		for _, property := range args[2].fields {
			f.options[property.name] = property.value
		}
	}
	return f, nil
}

func builtinRead(args []value) (value, error) {
	f, err := builtinFormat("read", args)
	if err != nil {
		return value{}, err
	}
	switch args[0].kind {
	case "string":
		return readFormat([]byte(args[0].text), f)
	case "blob":
		data, err := base64.StdEncoding.Strict().DecodeString(args[0].text)
		if err != nil {
			return value{}, fmt.Errorf("read expects a valid Binary value")
		}
		return readFormat(data, f)
	default:
		return value{}, fmt.Errorf("read expects String or Binary input")
	}
}

func builtinWrite(args []value) (value, error) {
	f, err := builtinFormat("write", args)
	if err != nil {
		return value{}, err
	}
	data, err := writeFormat(args[0], f)
	if err != nil {
		return value{}, err
	}
	mediaType, _ := formatMediaType(f)
	if mediaType == "application/octet-stream" {
		return value{kind: "blob", text: base64.StdEncoding.EncodeToString(data)}, nil
	}
	return value{kind: "string", text: string(data)}, nil
}
