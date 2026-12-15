package vm

import (
	"errors"
	"fmt"
	"html"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/dlclark/regexp2/syntax"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) callStdlibMember(receiver Value, method string, args []Value, capturedAPI bool) (Value, Value, bool, bool, error) {
	switch receiver.Kind {
	case ValueInt:
		method = canonicalStdlibMemberName(method, "format", "intValue", "longValue", "decimalValue")
		return callIntegerMember(receiver, method, args)
	case ValueString:
		method = canonicalStdlibMemberName(method, stringStdlibMethodNames...)
		value, handled, err := callStringMemberWithPolicy(receiver, method, args, false, capturedAPI)
		if err == nil && method == "repeat" && len(args) == 1 && len(value.Text) != 0 &&
			vm.limitMode == LimitModeStrict && vm.limitCaps.nativeDefaults && vm.inUnsampledSavedHeapHelper() {
			// The receiver and count are still live while the new string
			// is being allocated. The cold Math library was loaded by the
			// time the saved helper allocates the repeated tail.
			size := len(value.Text) + len(receiver.Text) + heapIntegerSize
			if vm.limits.heapIntegerMathLoaded {
				size += heapIntegerMathBytes
			}
			err = vm.checkHeapStringAllocation(size)
		}
		return value, receiver, false, handled, err
	case ValueDecimal:
		method = canonicalStdlibMemberName(method, "abs", "setScale", "round", "intValue", "longValue", "doubleValue", "format", "toPlainString", "divide", "pow", "scale", "precision", "stripTrailingZeros")
		return callDecimalMember(receiver, method, args)
	case ValueList:
		method = canonicalStdlibMemberName(method, "add", "addAll", "clear", "clone", "contains", "deepClone", "get", "getSObjectType", "isEmpty", "iterator", "remove", "set", "size", "sort")
		return callListStdlibMember(receiver, method, args)
	case ValueSet:
		method = canonicalStdlibMemberName(method, "add", "addAll", "clear", "clone", "contains", "containsAll", "deepClone", "isEmpty", "iterator", "remove", "removeAll", "retainAll", "size")
		return callSetStdlibMember(receiver, method, args)
	case ValueMap:
		method = canonicalStdlibMemberName(method, "clear", "clone", "containsKey", "containsValue", "deepClone", "get", "getSObjectType", "isEmpty", "keySet", "put", "putAll", "remove", "size", "values")
		return vm.callMapStdlibMember(receiver, method, args)
	case ValueObject:
		if isIteratorValue(receiver) {
			method = canonicalStdlibMemberName(method, "hasNext", "next")
			return callIteratorMember(receiver, method, args)
		}
		// The Long members reject an object held by a Long-typed local
		// (final_collection_increment result form).
		// NATIVE format on the receiver throws a catchable Illegal arguments
		// g2p_final_collection_increment/org.tsv:162 anonymous 50.0
		if objectHeldAsLong(receiver) {
			switch canonicalStdlibMemberName(method, "format", "intValue", "longValue", "decimalValue") {
			case "format", "intValue", "longValue", "decimalValue":
				exception := Object("System.UnexpectedException")
				exception.Fields["message"] = String("Illegal arguments")
				exception.exceptionFlags |= exceptionCatchableUnexpected
				return Null, receiver, false, true, &apexThrowError{value: exception}
			}
		}
		return Null, receiver, false, false, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func canonicalStdlibMemberName(method string, known ...string) string {
	for _, candidate := range known {
		if strings.EqualFold(method, candidate) {
			return candidate
		}
	}
	return method
}

var stringStdlibMethodNames = []string{
	"abbreviate", "capitalize", "center", "charAt", "codePointAt", "codePointBefore", "codePointCount",
	"compareTo", "contains", "containsAny", "containsIgnoreCase", "containsNone",
	"containsOnly", "containsWhitespace", "countMatches", "deleteWhitespace", "difference", "endsWith",
	"endsWithIgnoreCase", "equals", "equalsIgnoreCase", "escapeCsv", "escapeEcmaScript", "escapeHtml3",
	"escapeHtml4", "escapeJava", "escapeUnicode", "escapeXml", "format",
	"getChars", "getLevenshteinDistance", "hashCode", "indexOf", "indexOfAny", "indexOfAnyBut",
	"indexOfChar", "indexOfDifference", "indexOfIgnoreCase",
	"isAllLowerCase", "isAllUpperCase", "isAlpha", "isAlphaSpace", "isAlphanumeric", "isAlphanumericSpace",
	"isAsciiPrintable", "isBlank", "isEmpty", "isNotBlank", "isNotEmpty", "isNumeric", "isNumericSpace",
	"isWhitespace", "lastIndexOf", "lastIndexOfChar", "lastIndexOfIgnoreCase",
	"left", "leftPad", "length", "mid", "normalizeSpace", "offsetByCodePoints",
	"overlay", "remove", "removeEnd", "removeEndIgnoreCase",
	"removeStart", "removeStartIgnoreCase", "repeat", "replace", "replaceAll",
	"replaceFirst", "reverse", "right", "rightPad", "split",
	"splitByCharacterType", "splitByCharacterTypeCamelCase", "startsWith", "startsWithIgnoreCase",
	"stripHtmlTags", "substring", "substringAfter",
	"substringAfterLast", "substringBefore", "substringBeforeLast", "substringBetween", "swapCase",
	"toCharArray", "toLowerCase", "toString", "toUpperCase", "trim", "uncapitalize", "unescapeCsv",
	"unescapeEcmaScript", "unescapeHtml3", "unescapeHtml4", "unescapeJava", "unescapeUnicode",
	"unescapeXml", "valueOf",
}

func decimalRoundingMode(value Value) (string, error) {
	if value.Kind != ValueObject || (value.Type != "RoundingMode" && value.Type != "System.RoundingMode") {
		return "", fmt.Errorf("Decimal rounding expects RoundingMode")
	}
	switch value.Text {
	case "UP", "DOWN", "CEILING", "FLOOR", "HALF_UP", "HALF_DOWN", "HALF_EVEN", "UNNECESSARY":
		return value.Text, nil
	default:
		return "", fmt.Errorf("unsupported Decimal rounding mode %q", value.Text)
	}
}

func decimalPlainText(value Value) string {
	text := strings.TrimSpace(value.Text)
	if text != "" {
		return text
	}
	return strconv.FormatFloat(value.Decimal, 'f', -1, 64)
}

func decimalScale(value Value) int {
	text := decimalPlainText(value)
	expVal := 0
	if expIdx := strings.IndexAny(text, "eE"); expIdx >= 0 {
		expStr := text[expIdx+1:]
		if expStr != "" {
			expParsed, err := strconv.Atoi(expStr)
			if err == nil {
				expVal = expParsed
			}
		}
		text = text[:expIdx]
	}
	dot := strings.IndexByte(text, '.')
	if dot < 0 {
		return -expVal
	}
	return (len(text) - dot - 1) - expVal
}

func decimalPrecision(value Value) int {
	text := decimalPlainText(value)
	if exponent := strings.IndexAny(text, "eE"); exponent >= 0 {
		text = text[:exponent]
	}
	digits := 0
	seenNonZero := false
	for _, ch := range text {
		if ch < '0' || ch > '9' {
			continue
		}
		if ch != '0' {
			seenNonZero = true
		}
		if seenNonZero {
			digits++
		}
	}
	if digits == 0 {
		return 1
	}
	return digits
}

func formatIntegerWithGrouping(value int64) string {
	sign := ""
	text := strconv.FormatInt(value, 10)
	if strings.HasPrefix(text, "-") {
		sign = "-"
		text = text[1:]
	}
	return sign + addThousandsSeparators(text)
}

func addThousandsSeparators(text string) string {
	if len(text) <= 3 {
		return text
	}
	first := len(text) % 3
	if first == 0 {
		first = 3
	}
	var out strings.Builder
	out.WriteString(text[:first])
	for i := first; i < len(text); i += 3 {
		out.WriteByte(',')
		out.WriteString(text[i : i+3])
	}
	return out.String()
}

func roundDecimalValueToScale(callee string, value Value, scaleValue int64, mode string) (Value, error) {
	if err := ensureFiniteDecimal(callee, value.Decimal); err != nil {
		return Null, err
	}
	rat := new(big.Rat)
	if _, ok := rat.SetString(decimalPlainText(value)); !ok {
		return Null, fmt.Errorf("%s value cannot be represented by local decimal model", callee)
	}
	rounded, err := roundRatToScale(callee, rat, scaleValue, mode)
	if err != nil {
		return Null, err
	}
	text := ratFixedText(rounded, scaleValue)
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return Null, fmt.Errorf("%s rounded value cannot be represented by local decimal model", callee)
	}
	out := Decimal(parsed)
	out.Text = text
	return out, nil
}

func ensureFiniteDecimal(callee string, value float64) error {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return fmt.Errorf("%s value must be finite", callee)
	}
	return nil
}

func roundRatToScale(callee string, rat *big.Rat, scaleValue int64, mode string) (*big.Rat, error) {
	const maxSalesforceDecimalScale int64 = 33
	if scaleValue > maxSalesforceDecimalScale || scaleValue < -maxSalesforceDecimalScale {
		return nil, newExceptionError("MathException", fmt.Sprintf("Invalid scale: %d", scaleValue))
	}
	return roundRatToScaleUnchecked(callee, rat, scaleValue, mode)
}

func roundRatToScaleUnchecked(callee string, rat *big.Rat, scaleValue int64, mode string) (*big.Rat, error) {
	absScale := scaleValue
	if absScale < 0 {
		absScale = -absScale
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(absScale), nil)
	factorRat := new(big.Rat).SetInt(factor)
	scaled := new(big.Rat)
	if scaleValue >= 0 {
		scaled.Mul(rat, factorRat)
	} else {
		scaled.Quo(rat, factorRat)
	}
	rounded, err := roundScaledRat(callee, scaled, mode)
	if err != nil {
		return nil, err
	}
	resultRat := new(big.Rat)
	if scaleValue >= 0 {
		resultRat.SetFrac(rounded, factor)
	} else {
		resultRat.Mul(new(big.Rat).SetInt(rounded), factorRat)
	}
	return resultRat, nil
}

func ratFixedText(rat *big.Rat, scaleValue int64) string {
	if scaleValue >= 0 {
		return rat.FloatString(int(scaleValue))
	}
	numStr := rat.Num().String()
	sign := ""
	if len(numStr) > 0 && numStr[0] == '-' {
		sign = "-"
		numStr = numStr[1:]
	}
	stripped := strings.TrimRight(numStr, "0")
	if stripped == "" {
		stripped = "0"
	}
	exponent := len(numStr) - 1
	if stripped == "0" {
		exponent = int(-scaleValue)
	}
	mantissa := stripped
	if len(mantissa) > 1 {
		mantissa = mantissa[:1] + "." + mantissa[1:]
	}
	fractionDigits := 0
	if dot := strings.IndexByte(mantissa, '.'); dot >= 0 {
		fractionDigits = len(mantissa) - dot - 1
	}
	desiredFractionDigits := exponent + int(scaleValue)
	if desiredFractionDigits > fractionDigits {
		if fractionDigits == 0 {
			mantissa += "."
		}
		mantissa += strings.Repeat("0", desiredFractionDigits-fractionDigits)
	}
	return sign + mantissa + "E+" + strconv.Itoa(exponent)
}

func roundScaledRat(callee string, value *big.Rat, mode string) (*big.Int, error) {
	num := value.Num()
	den := value.Denom()
	q := new(big.Int).Quo(num, den)
	remainder := new(big.Int).Sub(num, new(big.Int).Mul(new(big.Int).Set(q), den))
	if remainder.Sign() == 0 {
		return q, nil
	}
	sign := num.Sign()
	absRem := new(big.Int).Abs(remainder)
	twiceRem := new(big.Int).Lsh(new(big.Int).Set(absRem), 1)
	cmpHalf := twiceRem.Cmp(den)
	step := big.NewInt(int64(sign))
	switch mode {
	case "UP":
		return q.Add(q, step), nil
	case "DOWN":
		return q, nil
	case "CEILING":
		if sign > 0 {
			return q.Add(q, big.NewInt(1)), nil
		}
		return q, nil
	case "FLOOR":
		if sign < 0 {
			return q.Sub(q, big.NewInt(1)), nil
		}
		return q, nil
	case "HALF_UP":
		if cmpHalf >= 0 {
			return q.Add(q, step), nil
		}
		return q, nil
	case "HALF_DOWN":
		if cmpHalf > 0 {
			return q.Add(q, step), nil
		}
		return q, nil
	case "HALF_EVEN":
		if cmpHalf > 0 || (cmpHalf == 0 && q.Bit(0) == 1) {
			return q.Add(q, step), nil
		}
		return q, nil
	case "UNNECESSARY":
		return nil, newExceptionError("MathException", "Scale insufficient")
	default:
		return nil, fmt.Errorf("unsupported Decimal rounding mode %q", mode)
	}
}

func roundingModeStatic(args []Value) (Value, error) {
	if len(args) != 1 || args[0].Kind != ValueString {
		return Null, fmt.Errorf("RoundingMode.valueOf expects String")
	}
	input := args[0].Text
	mode, ok := canonicalDecimalRoundingModeName(input)
	if !ok {
		return Null, fmt.Errorf("unsupported Decimal rounding mode %q", input)
	}
	value, _ := namedEnumStaticValue("RoundingMode", roundingModeNames, "RoundingMode."+mode)
	return value, nil
}

var stringMemberMethodNames = []string{
	"length",
	"contains",
	"containsIgnoreCase",
	"containsAny",
	"containsOnly",
	"containsNone",
	"indexOfAny",
	"indexOfAnyBut",
	"containsWhitespace",
	"countMatches",
	"escapeCsv",
	"unescapeCsv",
	"escapeHtml3",
	"escapeHtml4",
	"unescapeHtml3",
	"unescapeHtml4",
	"escapeXml",
	"unescapeXml",
	"escapeJava",
	"unescapeJava",
	"escapeEcmaScript",
	"unescapeEcmaScript",
	"escapeUnicode",
	"unescapeUnicode",
	"startsWith",
	"startsWithIgnoreCase",
	"endsWith",
	"endsWithIgnoreCase",
	"toLowerCase",
	"toUpperCase",
	"trim",
	"capitalize",
	"uncapitalize",
	"indexOf",
	"lastIndexOf",
	"replace",
	"replaceAll",
	"replaceFirst",
	"template",
	"remove",
	"removeStart",
	"removeStartIgnoreCase",
	"removeEnd",
	"removeEndIgnoreCase",
	"split",
	"equalsIgnoreCase",
	"equals",
	"hashCode",
	"compareTo",
	"substring",
	"indexOfChar",
	"lastIndexOfChar",
	"indexOfIgnoreCase",
	"lastIndexOfIgnoreCase",
	"indexOfDifference",
	"offsetByCodePoints",
	"charAt",
	"codePointAt",
	"codePointBefore",
	"codePointCount",
	"getChars",
	"toCharArray",
	"left",
	"right",
	"leftPad",
	"rightPad",
	"center",
	"mid",
	"reverse",
	"overlay",
	"swapCase",
	"abbreviate",
	"difference",
	"getLevenshteinDistance",
	"splitByCharacterType",
	"splitByCharacterTypeCamelCase",
	"substringAfter",
	"substringAfterLast",
	"substringBefore",
	"substringBeforeLast",
	"substringBetween",
	"deleteWhitespace",
	"stripHtmlTags",
	"normalizeSpace",
	"isWhitespace",
	"isAlpha",
	"isAlphaSpace",
	"isAlphanumeric",
	"isAlphanumericSpace",
	"isNumeric",
	"isNumericSpace",
	"isAllLowerCase",
	"isAllUpperCase",
	"isAsciiPrintable",
	"repeat",
}

func canonicalStringMemberMethod(method string) string {
	for _, name := range stringMemberMethodNames {
		if strings.EqualFold(method, name) {
			return name
		}
	}
	return method
}

func stringStatic(callee string, args []Value) (Value, error) {
	switch callee {
	case "String.isBlank", "String.isNotBlank":
		if len(args) != 1 {
			return Null, fmt.Errorf("%s expects 1 argument", callee)
		}
		blank := args[0].Kind == ValueNull || (args[0].Kind == ValueString && stringIsBlankText(args[0].Text))
		if callee == "String.isNotBlank" {
			return Bool(!blank), nil
		}
		return Bool(blank), nil
	case "String.isEmpty", "String.isNotEmpty":
		if len(args) != 1 {
			return Null, fmt.Errorf("%s expects 1 argument", callee)
		}
		empty := args[0].Kind == ValueNull || (args[0].Kind == ValueString && args[0].Text == "")
		if callee == "String.isNotEmpty" {
			return Bool(!empty), nil
		}
		return Bool(empty), nil
	case "String.valueOf":
		if len(args) != 1 {
			return Null, fmt.Errorf("String.valueOf expects 1 argument")
		}
		if args[0].Kind == ValueNull {
			return Value{Kind: ValueNull, Type: "String"}, nil
		}
		if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Date") {
			text, err := stringValueOfDate(args[0])
			if err != nil {
				return Null, err
			}
			return String(text), nil
		}
		if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Datetime") {
			instant, err := parsePlatformDatetime(args[0])
			if err != nil {
				return Null, err
			}
			return String(apexDatetimeDisplayText(instant)), nil
		}
		if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Blob") {
			raw := ""
			if value, ok := args[0].Fields["value"]; ok && value.Kind == ValueString {
				raw = value.Text
			}
			return String(fmt.Sprintf("Blob[%d]", len(raw))), nil
		}
		if text, ok := originalIDDisplayText(args[0]); ok {
			return String(text), nil
		}
		if idText, ok := typedIDValueText(args[0]); ok {
			return String(displayIDText(idText)), nil
		}
		return String(args[0].String()), nil
	case "String.format":
		// Not reached from dispatched String.format (dispatch.go handles it
		// with the caller's API version for the 51.0 quote boundary); the
		// 51.0-and-later quoting is the safe default for this static route.
		if len(args) != 2 {
			return Null, fmt.Errorf("String.format expects format String and List arguments")
		}
		if value, handled, err := stringFormatNullList(args[0], args[1], false); handled {
			return value, err
		}
		if args[0].Kind == ValueNull || args[1].Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
		if args[0].Kind != ValueString || args[1].Kind != ValueList {
			return Null, fmt.Errorf("String.format expects format String and List arguments")
		}
		formatted, err := formatString(args[0].Text, args[1].List, func(value Value) (string, error) {
			return value.String(), nil
		})
		if err != nil {
			return Null, err
		}
		return String(formatted), nil
	case "String.getCommonPrefix":
		if len(args) != 1 || args[0].Kind != ValueList {
			return Null, fmt.Errorf("String.getCommonPrefix expects List argument")
		}
		texts := make([]string, 0, len(args[0].List))
		for _, item := range args[0].List {
			if item.Kind == ValueNull {
				return String(""), nil
			}
			if item.Kind != ValueString {
				return Null, fmt.Errorf("String.getCommonPrefix expects List<String>")
			}
			texts = append(texts, item.Text)
		}
		return String(commonPrefix(texts)), nil
	case "String.getLevenshteinDistance":
		if len(args) != 2 && len(args) != 3 {
			return Null, fmt.Errorf("String.getLevenshteinDistance expects two Strings and optional threshold")
		}
		if args[0].Kind != ValueString {
			return Null, fmt.Errorf("String.getLevenshteinDistance expects left String")
		}
		distance, err := stringLevenshteinDistance("String.getLevenshteinDistance", args[0].Text, args[1:])
		if err != nil {
			return Null, err
		}
		return Int(int64(distance)), nil
	case "String.fromCharArray":
		if len(args) != 1 || args[0].Kind != ValueList {
			return Null, fmt.Errorf("String.fromCharArray expects List<Integer>")
		}
		text, err := apexStringFromCharArray(args[0].List)
		if err != nil {
			return Null, err
		}
		return String(text), nil
	case "String.escapeSingleQuotes":
		if len(args) != 1 {
			return Null, fmt.Errorf("String.escapeSingleQuotes expects String argument")
		}
		if args[0].Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
		return String(strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(args[0].String())), nil
	case "String.toLowerCase", "String.toUpperCase":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, fmt.Errorf("%s expects String argument", callee)
		}
		if callee == "String.toLowerCase" {
			return String(strings.ToLower(args[0].Text)), nil
		}
		return String(strings.ToUpper(args[0].Text)), nil
	default:
		return Null, unsupportedCallError(callee)
	}
}

func (vm *VM) stringJoin(args []Value, result *Result) (Value, error) {
	if len(args) == 2 && args[1].Kind == ValueNull && args[0].Kind != ValueNull {
		// Native cs07 (surf_collections_strings): a null separator.
		return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if len(args) != 2 || args[1].Kind != ValueString {
		return Null, fmt.Errorf("String.join expects List, Set, or Iterable and separator String")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
	}
	values, err := vm.iterableCollectionMembers(args[0], result, "String.join")
	if err != nil {
		return Null, err
	}
	elementType, _ := collectionElementType(args[0].Type)
	parts := make([]string, 0, len(values))
	for _, item := range values {
		if item.Kind == ValueNull {
			parts = append(parts, "")
			continue
		}
		if strings.EqualFold(elementType, "Id") && item.Kind == ValueString {
			parts = append(parts, displayIDText(item.Text))
			continue
		}
		parts = append(parts, item.String())
	}
	return String(strings.Join(parts, args[1].Text)), nil
}

func stringIsBlankText(text string) bool {
	return stringAllRunes(text, apexStringWhitespace, true)
}

func numericStatic(callee string, args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("%s expects 1 argument", callee)
	}
	switch callee {
	case "Integer.valueOf":
		switch args[0].Kind {
		case ValueNull:
			if integerValueOfNullReturnsNull(args[0]) {
				return typedNull("Integer"), nil
			}
			return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		case ValueInt:
			return Int(int64(int32(args[0].Int))), nil
		case ValueDecimal:
			converted, err := int32FromDecimalValue(callee, args[0])
			if err != nil {
				return Null, err
			}
			return Int(int64(converted)), nil
		case ValueString:
			parsed, err := parseApexIntegralText(args[0].Text, 32)
			if err != nil {
				return Null, newExceptionError("System.TypeException", "Invalid integer: "+args[0].Text)
			}
			return Int(parsed), nil
		default:
			return Null, newExceptionError("TypeException", "Invalid integer: "+args[0].String())
		}
	case "Long.valueOf":
		switch args[0].Kind {
		case ValueNull:
			return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		case ValueInt:
			return longIntValue(args[0].Int), nil
		case ValueDecimal:
			converted, err := int64FromDecimalValue(callee, args[0])
			if err != nil {
				return Null, err
			}
			return longIntValue(converted), nil
		case ValueString:
			parsed, err := parseApexIntegralText(args[0].Text, 64)
			if err != nil {
				return Null, newExceptionError("System.TypeException", "Invalid long: "+args[0].Text)
			}
			return longIntValue(parsed), nil
		default:
			return Null, newExceptionError("TypeException", "Invalid long: "+args[0].String())
		}
	case "Decimal.valueOf", "Double.valueOf":
		if args[0].Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
		tagDouble := func(value Value) Value {
			if callee == "Double.valueOf" {
				return decimalAsDouble(value)
			}
			return value
		}
		switch args[0].Kind {
		case ValueDecimal:
			if callee == "Decimal.valueOf" && isFloatBackedDecimal(args[0]) {
				return decimalFromDouble(args[0].Decimal)
			}
			return tagDouble(args[0]), nil
		case ValueInt:
			value, err := decimalFromText(strconv.FormatInt(args[0].Int, 10))
			if err != nil {
				return Null, newExceptionError("System.TypeException", fmt.Sprintf("%s invalid numeric argument", callee))
			}
			return tagDouble(value), nil
		case ValueString:
			text := strings.TrimSpace(args[0].Text)
			if callee == "Decimal.valueOf" {
				value, err := decimalValueOfText(text)
				if err != nil || text != args[0].Text {
					return Null, newExceptionError("System.TypeException", "Invalid decimal: "+args[0].Text)
				}
				return value, nil
			}
			parsed, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return Null, newExceptionError("System.TypeException", "Invalid double: "+args[0].Text)
			}
			value := Decimal(parsed)
			value.Text = text
			return tagDouble(value), nil
		default:
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("%s expects String or numeric argument", callee))
		}
	default:
		return Null, unsupportedCallError(callee)
	}
}

func integerValueOfNullReturnsNull(value Value) bool {
	typeName := strings.TrimSpace(value.Type)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	switch typeName {
	case "Integer", "Decimal", "Object":
		return true
	default:
		return false
	}
}

func int64FromFloat(name string, value float64) (int64, error) {
	const int64MinFloat = -9223372036854775808.0
	const int64MaxExclusiveFloat = 9223372036854775808.0
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, fmt.Errorf("%s value must be finite", name)
	}
	if value < int64MinFloat || value >= int64MaxExclusiveFloat {
		// Apex follows the platform's floating-point to Long conversion at the
		// positive boundary: a Double value rounded to 2^63 converts to
		// Long.MAX_VALUE. Keep exact Decimal overflow strict; this path is only
		// used for float-backed values such as Math.pow(2, 63).
		if value == int64MaxExclusiveFloat {
			return math.MaxInt64, nil
		}
		return 0, fmt.Errorf("%s value out of 64-bit integer range", name)
	}
	return int64(value), nil
}

func roundHalfEven(n float64) float64 {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return n
	}
	t := math.Trunc(n)
	frac := math.Abs(n - t)
	if frac < 0.5 {
		return t
	}
	if frac > 0.5 {
		if n >= 0 {
			return t + 1
		}
		return t - 1
	}
	// Exactly 0.5 — round to even
	if math.Mod(math.Abs(t), 2) == 0 {
		return t
	}
	if n >= 0 {
		return t + 1
	}
	return t - 1
}

func int32FromFloat(name string, value float64) (int32, error) {
	const int32MinFloat = -2147483648.0
	const int32MaxExclusiveFloat = 2147483648.0
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, fmt.Errorf("%s value must be finite", name)
	}
	if value < int32MinFloat || value >= int32MaxExclusiveFloat {
		return 0, fmt.Errorf("%s value out of Integer range", name)
	}
	return int32(value), nil
}

func patternCompile(args []Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Null regex")
	}
	if len(args) != 1 || args[0].Kind != ValueString {
		return Null, fmt.Errorf("Pattern.compile expects regex String")
	}
	regexp2Source, _, err := compileRegexp2PatternWithException("Pattern.compile", args[0].Text, "StringException")
	if err != nil {
		return Null, err
	}
	pattern := Object("Pattern")
	pattern.Fields["source"] = args[0]
	pattern.Fields["regexp2Source"] = String(regexp2Source)
	if regexpSource, lookaheadSource, backreferencePairs, err := compilePatternSourceWithMetadata("Pattern.compile", args[0].Text); err == nil {
		if _, err := regexp.Compile(regexpSource); err == nil {
			pattern.Fields["regexpSource"] = String(regexpSource)
			if lookaheadSource != "" {
				if _, err := regexp.Compile("^(?:" + lookaheadSource + ")"); err == nil {
					pattern.Fields["lookaheadSource"] = String(lookaheadSource)
				}
			}
			if backreferencePairs != "" {
				pattern.Fields["backreferencePairs"] = String(backreferencePairs)
			}
		}
	}
	return pattern, nil
}

func patternMatches(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("Pattern.matches expects regex and input Strings")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Null regex")
	}
	pattern, err := stringArg("Pattern.matches", args[:1])
	if err != nil {
		return Null, err
	}
	if args[1].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Script-thrown exception")
	}
	input, err := stringArg("Pattern.matches", args[1:])
	if err != nil {
		return Null, err
	}
	plan, err := compileRegexp2PlanForInput("Pattern.matches", pattern, input)
	if err != nil {
		return Null, err
	}
	if matched, ok, err := plan.matchesLoneSurrogateInput(input); ok {
		if _, thrown := err.(*apexThrowError); thrown {
			return Null, err
		}
		if err != nil {
			return Null, newRegexSyntaxError("StringException", pattern, err)
		}
		return Bool(matched), nil
	}
	subject := regexp2SearchInput{text: input}
	if plan.grapheme != nil && hasLoneSurrogate(input) {
		subject.decoded = prepareLoneSurrogateMatcherInput(input)
	}
	inputRunes := subject.runeAtByte(len(input))
	match, err := plan.matchStartingAt(subject, 0, 0, true)
	if err != nil {
		return Null, newRegexSyntaxError("StringException", pattern, err)
	}
	matched := match != nil && match.Index == 0 && match.Length == inputRunes
	return Bool(matched), nil
}

func newPatternSyntaxExceptionError(pattern string, err error) error {
	return newRegexSyntaxError("PatternSyntaxException", pattern, err)
}

func newRegexSyntaxError(exceptionType, pattern string, err error) error {
	description := err.Error()
	if formatted, ok := danglingRegexQuantifierDescription(pattern, err); ok {
		description = formatted
	}
	var parseErr *syntax.Error
	if errors.As(err, &parseErr) && parseErr.Code == syntax.ErrMissingParen {
		description = javaRegexSyntaxMessage(pattern, "Unclosed group", apexStringLength(pattern))
	}
	if errors.As(err, &parseErr) && parseErr.Code == syntax.ErrUnterminatedBracket {
		// The unclosed-class diagnostic identifies the last original code point,
		// including supplementary Unicode as one position (unlike Apex String.length).
		index := utf8.RuneCountInString(pattern) - 1
		if index >= 0 {
			description = javaRegexSyntaxMessage(pattern, "Unclosed character class", index)
		}
	}
	if exceptionType != "PatternSyntaxException" {
		if exceptionType == "StringException" {
			description = javaRegexSyntaxDescription(pattern, err, description)
		}
		return newExceptionError("System."+exceptionType, description)
	}
	value := Object("PatternSyntaxException")
	value.Fields["message"] = String(description)
	value.Fields["description"] = String(description)
	value.Fields["pattern"] = String(pattern)
	value.Fields["index"] = Int(-1)
	return &apexThrowError{value: value}
}

func patternQuote(args []Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueNull {
		// R224, API 62/67: the native failure bypasses catch(Exception).
		return Null, &systemMethodFault{cause: unexpectedSystemError, line: 25}
	}
	if len(args) != 1 || args[0].Kind != ValueString {
		return Null, fmt.Errorf("Pattern.quote expects String")
	}
	return String(javaPatternQuote(args[0].Text)), nil
}

func javaPatternQuote(text string) string {
	return `\Q` + strings.ReplaceAll(text, `\E`, `\E\\E\Q`) + `\E`
}

func matcherQuoteReplacement(args []Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if len(args) != 1 || args[0].Kind != ValueString {
		return Null, fmt.Errorf("Matcher.quoteReplacement expects String")
	}
	quoted := strings.NewReplacer(`\`, `\\`, `$`, `\$`).Replace(args[0].Text)
	return String(quoted), nil
}

type regexNegativeLookaheadAssertion struct {
	Prefix    string
	Lookahead string
}

func compilePatternMatchesSource(source string) (string, []string, []regexNegativeLookaheadAssertion, error) {
	regexpSource, err := javaRegexQuoteEscapesToGo(source)
	if err != nil {
		return "", nil, nil, unsupportedCallError("Pattern.matches " + err.Error())
	}
	var positiveLookaheads []string
	regexpSource, positiveLookaheads = stripLeadingPositiveLookaheadAssertions(regexpSource)
	var negativeLookaheads []regexNegativeLookaheadAssertion
	regexpSource, negativeLookaheads = stripNegativeLookaheadAssertions(regexpSource)
	if stripped, _, ok := stripTerminalPositiveLookahead(regexpSource); ok {
		regexpSource = stripped
	}
	regexpSource = stripFixedCountPossessiveQuantifiers(regexpSource)
	if feature := unsupportedJavaRegexFeature(regexpSource); feature != "" {
		return "", nil, nil, unsupportedCallError("Pattern.matches " + feature)
	}
	for _, lookahead := range positiveLookaheads {
		lookahead = stripFixedCountPossessiveQuantifiers(lookahead)
		if feature := unsupportedJavaRegexFeature(lookahead); feature != "" {
			return "", nil, nil, unsupportedCallError("Pattern.matches " + feature)
		}
		if _, err := regexp.Compile("^(?:" + lookahead + ")"); err != nil {
			return "", nil, nil, newPatternSyntaxExceptionError(source, err)
		}
	}
	for _, lookahead := range negativeLookaheads {
		lookahead.Lookahead = stripFixedCountPossessiveQuantifiers(lookahead.Lookahead)
		lookahead.Prefix = stripFixedCountPossessiveQuantifiers(lookahead.Prefix)
		if feature := unsupportedJavaRegexFeature(lookahead.Lookahead); feature != "" {
			return "", nil, nil, unsupportedCallError("Pattern.matches " + feature)
		}
		if _, err := regexp.Compile("^(?:" + lookahead.Prefix + ")"); err != nil {
			return "", nil, nil, newPatternSyntaxExceptionError(source, err)
		}
		if _, err := regexp.Compile("^(?:" + lookahead.Lookahead + ")"); err != nil {
			return "", nil, nil, newPatternSyntaxExceptionError(source, err)
		}
	}
	return regexpSource, positiveLookaheads, negativeLookaheads, nil
}

func compilePatternSourceWithMetadata(callee, source string) (string, string, string, error) {
	regexpSource := source
	lookaheadSource := ""
	backreferencePairs := ""
	converted, err := javaRegexQuoteEscapesToGo(source)
	if err != nil {
		return "", "", "", unsupportedCallError(callee + " " + err.Error())
	}
	regexpSource = converted
	regexpSource, backreferencePairs = rewriteJavaNumericBackreferences(regexpSource)
	regexpSource = stripFixedCountPossessiveQuantifiers(regexpSource)
	if stripped, lookahead, ok := stripTerminalPositiveLookahead(regexpSource); ok {
		regexpSource = stripped
		lookaheadSource = stripFixedCountPossessiveQuantifiers(lookahead)
	}
	if feature := unsupportedJavaRegexFeature(regexpSource); feature != "" {
		return "", "", "", unsupportedCallError(callee + " " + feature)
	}
	if lookaheadSource != "" {
		if feature := unsupportedJavaRegexFeature(lookaheadSource); feature != "" {
			return "", "", "", unsupportedCallError(callee + " " + feature)
		}
	}
	return regexpSource, lookaheadSource, backreferencePairs, nil
}

type regexBackreferencePair struct {
	group      int
	matchGroup int
}

func rewriteJavaNumericBackreferences(source string) (string, string) {
	var out strings.Builder
	inClass := false
	groupCount := 0
	var pairs []regexBackreferencePair
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			if i+1 < len(source) {
				next := source[i+1]
				if !inClass && next >= '1' && next <= '9' {
					groupCount++
					pairs = append(pairs, regexBackreferencePair{group: int(next - '0'), matchGroup: groupCount})
					out.WriteString("(.+?)")
					i++
					continue
				}
				out.WriteByte(ch)
				out.WriteByte(next)
				i++
				continue
			}
			out.WriteByte(ch)
			continue
		}
		switch ch {
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '(':
			if !inClass && regexGroupIsCapturing(source, i) {
				groupCount++
			}
		}
		out.WriteByte(ch)
	}
	return out.String(), encodeRegexBackreferencePairs(pairs)
}

func regexGroupIsCapturing(source string, index int) bool {
	if index+1 >= len(source) || source[index+1] != '?' {
		return true
	}
	if index+2 >= len(source) {
		return false
	}
	switch source[index+2] {
	case ':', '=', '!', '>', '<', 'P':
		return false
	default:
		return false
	}
}

func encodeRegexBackreferencePairs(pairs []regexBackreferencePair) string {
	if len(pairs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		parts = append(parts, strconv.Itoa(pair.group)+":"+strconv.Itoa(pair.matchGroup))
	}
	return strings.Join(parts, ",")
}

func decodeRegexBackreferencePairs(encoded string) []regexBackreferencePair {
	if strings.TrimSpace(encoded) == "" {
		return nil
	}
	rawPairs := strings.Split(encoded, ",")
	pairs := make([]regexBackreferencePair, 0, len(rawPairs))
	for _, rawPair := range rawPairs {
		left, right, ok := strings.Cut(rawPair, ":")
		if !ok {
			continue
		}
		group, groupErr := strconv.Atoi(left)
		matchGroup, matchErr := strconv.Atoi(right)
		if groupErr != nil || matchErr != nil || group < 0 || matchGroup < 0 {
			continue
		}
		pairs = append(pairs, regexBackreferencePair{group: group, matchGroup: matchGroup})
	}
	return pairs
}

func patternRegexpSource(pattern Value) (string, error) {
	if regexpSource, ok := pattern.Fields["regexpSource"]; ok {
		if regexpSource.Kind != ValueString {
			return "", fmt.Errorf("Pattern stored invalid regex source")
		}
		return regexpSource.Text, nil
	}
	source, ok := pattern.Fields["source"]
	if !ok || source.Kind != ValueString {
		return "", fmt.Errorf("Pattern missing source")
	}
	return source.Text, nil
}

func patternLookaheadSource(pattern Value) string {
	lookaheadSource, ok := pattern.Fields["lookaheadSource"]
	if !ok || lookaheadSource.Kind != ValueString {
		return ""
	}
	return lookaheadSource.Text
}

func matcherSourceInput(receiver Value) (string, string, error) {
	source, ok := receiver.Fields["source"]
	if !ok || source.Kind != ValueString {
		return "", "", fmt.Errorf("Matcher missing Pattern source")
	}
	input, ok := receiver.Fields["input"]
	if !ok || input.Kind != ValueString {
		return "", "", fmt.Errorf("Matcher missing input")
	}
	return source.Text, input.Text, nil
}

func matcherClearMatch(matcher Value) {
	matcher.Fields["groups"] = Null
}

func matcherSaveMatch(matcher Value, indices []int) {
	groups := make([]Value, 0, len(indices))
	for _, index := range indices {
		groups = append(groups, Int(int64(index)))
	}
	matcher.Fields["groups"] = List(groups...)
}

func matcherBoolField(matcher Value, name string, defaultValue bool) bool {
	value, ok := matcher.Fields[name]
	if !ok || value.Kind != ValueBool {
		return defaultValue
	}
	return value.Bool
}

type matcherRegionBounds struct {
	startIndex int
	endIndex   int
	startRune  int
	endRune    int
	startByte  int
	endByte    int
}

type matcherOp int

const (
	matcherOpMatches matcherOp = iota
	matcherOpLookingAt
)

func matcherRegion(matcher Value, input string) (matcherRegionBounds, error) {
	start := 0
	end := apexStringLength(input)
	if value, ok := matcher.Fields["regionStart"]; ok {
		if value.Kind != ValueInt {
			return matcherRegionBounds{}, fmt.Errorf("Matcher stored invalid region start")
		}
		start = int(value.Int)
	}
	if value, ok := matcher.Fields["regionEnd"]; ok {
		if value.Kind != ValueInt {
			return matcherRegionBounds{}, fmt.Errorf("Matcher stored invalid region end")
		}
		end = int(value.Int)
	}
	if err := validateMatcherRegion(input, start, end); err != nil {
		return matcherRegionBounds{}, err
	}
	startByte, err := byteIndexForApexStringIndex(input, start)
	if err != nil {
		return matcherRegionBounds{}, err
	}
	endByte, err := byteIndexForApexStringIndex(input, end)
	if err != nil {
		return matcherRegionBounds{}, err
	}
	// The regexp2 string fallback indexes raw UTF-8 runes. Prepared
	// searches have their own decoded-rune offsets.
	startRune := utf8.RuneCountInString(input[:startByte])
	endRune := utf8.RuneCountInString(input[:endByte])
	return matcherRegionBounds{startIndex: start, endIndex: end, startRune: startRune, endRune: endRune, startByte: startByte, endByte: endByte}, nil
}

func matcherUsesFullInputBounds(matcher Value) bool {
	return !matcherBoolField(matcher, "anchoringBounds", true) || matcherBoolField(matcher, "transparentBounds", false)
}

func matcherMatchIndices(matcher Value, source, input string, region matcherRegionBounds, op matcherOp) ([]int, error) {
	lookaheadSource := matcherLookaheadSource(matcher)
	backreferences := matcherBackreferencePairs(matcher)
	if !matcherUsesFullInputBounds(matcher) {
		prefix := "^(?:"
		suffix := ")"
		name := "Matcher.lookingAt"
		if op == matcherOpMatches {
			suffix = ")$"
			name = "Matcher.matches"
		}
		anchored, err := regexp.Compile(prefix + source + suffix)
		if err != nil {
			return nil, fmt.Errorf("%s invalid regex: %w", name, err)
		}
		indices := anchored.FindStringSubmatchIndex(input[region.startByte:region.endByte])
		if indices != nil {
			offsetRegexIndices(indices, region.startByte)
			if !matcherLookaheadMatches(lookaheadSource, input, indices[1]) {
				return nil, nil
			}
			if !regexBackreferencesMatch(input, indices, backreferences) {
				return nil, nil
			}
		}
		return indices, nil
	}
	re, err := regexp.Compile(source)
	if err != nil {
		return nil, fmt.Errorf("Matcher invalid regex: %w", err)
	}
	for _, indices := range re.FindAllStringSubmatchIndex(input, -1) {
		if len(indices) < 2 || indices[0] < region.startByte {
			continue
		}
		if indices[0] > region.startByte {
			return nil, nil
		}
		if indices[1] > region.endByte {
			return nil, nil
		}
		if op == matcherOpMatches && indices[1] != region.endByte {
			return nil, nil
		}
		if !matcherLookaheadMatches(lookaheadSource, input, indices[1]) {
			return nil, nil
		}
		if !regexBackreferencesMatch(input, indices, backreferences) {
			continue
		}
		return indices, nil
	}
	return nil, nil
}

func matcherFindIndices(matcher Value, re *regexp.Regexp, input string, region matcherRegionBounds, startByte int) ([]int, error) {
	lookaheadSource := matcherLookaheadSource(matcher)
	backreferences := matcherBackreferencePairs(matcher)
	if lookaheadSource != "" {
		return matcherFindIndicesWithTerminalLookahead(matcher, input, region, startByte)
	}
	if !matcherUsesFullInputBounds(matcher) {
		if len(backreferences) > 0 {
			searchStart := startByte
			if searchStart < region.startByte {
				searchStart = region.startByte
			}
			for _, indices := range re.FindAllStringSubmatchIndex(input[searchStart:region.endByte], -1) {
				if indices == nil {
					continue
				}
				offsetRegexIndices(indices, searchStart)
				if regexBackreferencesMatch(input, indices, backreferences) {
					return indices, nil
				}
			}
			return nil, nil
		}
		indices := re.FindStringSubmatchIndex(input[startByte:region.endByte])
		if indices != nil {
			offsetRegexIndices(indices, startByte)
			if !regexBackreferencesMatch(input, indices, backreferences) {
				return nil, nil
			}
		}
		return indices, nil
	}
	if matcherFindCanUseRegionSlice(re.String()) {
		searchStart := startByte
		if searchStart < region.startByte {
			searchStart = region.startByte
		}
		indices := re.FindStringSubmatchIndex(input[searchStart:region.endByte])
		if indices != nil {
			offsetRegexIndices(indices, searchStart)
		}
		return indices, nil
	}
	for _, indices := range re.FindAllStringSubmatchIndex(input, -1) {
		if len(indices) < 2 || indices[0] < startByte || indices[0] < region.startByte {
			continue
		}
		if indices[0] > region.endByte {
			return nil, nil
		}
		if indices[1] <= region.endByte {
			if !regexBackreferencesMatch(input, indices, backreferences) {
				continue
			}
			return indices, nil
		}
	}
	return nil, nil
}

func matcherFindCanUseRegionSlice(source string) bool {
	return !strings.ContainsAny(source, "^$") &&
		!strings.Contains(source, `\A`) &&
		!strings.Contains(source, `\z`) &&
		!strings.Contains(source, `\b`) &&
		!strings.Contains(source, `\B`)
}

func matcherFindIndicesWithTerminalLookahead(matcher Value, input string, region matcherRegionBounds, startByte int) ([]int, error) {
	source, inputValue, err := matcherSourceInput(matcher)
	if err != nil {
		return nil, err
	}
	if inputValue != input {
		return nil, fmt.Errorf("Matcher stored inconsistent input")
	}
	lookaheadSource := matcherLookaheadSource(matcher)
	combined, err := regexp.Compile(source + "(?:" + lookaheadSource + ")")
	if err != nil {
		return nil, fmt.Errorf("Matcher invalid regex: %w", err)
	}
	anchored, err := regexp.Compile("^(?:" + source + ")$")
	if err != nil {
		return nil, fmt.Errorf("Matcher invalid regex: %w", err)
	}
	for _, full := range combined.FindAllStringIndex(input, -1) {
		if len(full) < 2 || full[0] < startByte || full[0] < region.startByte {
			continue
		}
		if full[0] > region.endByte {
			return nil, nil
		}
		for end := full[0]; end <= full[1] && end <= region.endByte; end = nextRegexSearchIndex(input, end) {
			if !matcherLookaheadMatches(lookaheadSource, input, end) {
				if end == full[1] {
					break
				}
				continue
			}
			indices := anchored.FindStringSubmatchIndex(input[full[0]:end])
			if indices == nil {
				if end == full[1] {
					break
				}
				continue
			}
			offsetRegexIndices(indices, full[0])
			return indices, nil
		}
	}
	return nil, nil
}

func matcherLookaheadSource(matcher Value) string {
	lookahead, ok := matcher.Fields["lookaheadSource"]
	if !ok || lookahead.Kind != ValueString {
		return ""
	}
	return lookahead.Text
}

func matcherLookaheadMatches(lookaheadSource, input string, endByte int) bool {
	if lookaheadSource == "" {
		return true
	}
	return regexLookaheadMatches(lookaheadSource, input, endByte)
}

func regexLookaheadMatches(lookaheadSource, input string, endByte int) bool {
	if endByte < 0 || endByte > len(input) {
		return false
	}
	re, err := regexp.Compile("^(?:" + lookaheadSource + ")")
	if err != nil {
		return false
	}
	return re.MatchString(input[endByte:])
}

func negativeRegexLookaheadMatches(assertion regexNegativeLookaheadAssertion, input string) bool {
	prefix, err := regexp.Compile("^(?:" + assertion.Prefix + ")")
	if err != nil {
		return false
	}
	prefixMatch := prefix.FindStringIndex(input)
	if prefixMatch == nil {
		return false
	}
	return regexLookaheadMatches(assertion.Lookahead, input, prefixMatch[1])
}

func validateMatcherRegion(input string, start, end int) error {
	inputLength := apexStringLength(input)
	if start < 0 || start > inputLength {
		return newExceptionError("System.StringException", "Start/end index out of bounds: start")
	}
	if end < 0 || end > inputLength {
		return newExceptionError("System.StringException", "Start/end index out of bounds: end")
	}
	if start > end {
		return newExceptionError("System.StringException", "Start/end index out of bounds: start > end")
	}
	if _, err := byteIndexForApexStringIndex(input, start); err != nil {
		return err
	}
	if _, err := byteIndexForApexStringIndex(input, end); err != nil {
		return err
	}
	return nil
}

func byteIndexForRuneIndex(input string, runeIndex int) (int, error) {
	if runeIndex < 0 {
		return 0, fmt.Errorf("rune index must be non-negative")
	}
	if runeIndex == 0 {
		return 0, nil
	}
	if hasLoneSurrogate(input) {
		at, i := 0, 0
		for i < runeIndex && at < len(input) {
			_, size := decodeApexRune(input[at:])
			at += size
			i++
		}
		if i == runeIndex {
			return at, nil
		}
		return 0, fmt.Errorf("rune index out of range")
	}
	return byteIndexForUTF8RuneIndex(input, runeIndex)
}

func byteIndexForUTF8RuneIndex(input string, runeIndex int) (int, error) {
	count := 0
	for byteIndex := range input {
		if count == runeIndex {
			return byteIndex, nil
		}
		count++
	}
	if count == runeIndex {
		return len(input), nil
	}
	return 0, fmt.Errorf("rune index out of range")
}

func offsetRegexIndices(indices []int, offset int) {
	for i := range indices {
		if indices[i] >= 0 {
			indices[i] += offset
		}
	}
}

func matcherOptionalGroupIndex(name string, args []Value) (int, error) {
	if len(args) == 0 {
		return 0, nil
	}
	if len(args) != 1 || args[0].Kind != ValueInt {
		return 0, fmt.Errorf("%s expects optional Integer groupIndex", name)
	}
	return int(args[0].Int), nil
}

func matcherGroupValue(matcher Value, input string, groupIndex int, cache *preparedMatcherCache) (Value, error) {
	start, end, err := matcherGroupByteBounds(matcher, groupIndex)
	if err != nil {
		return Null, err
	}
	if start <= -2 || end <= -2 {
		first, last, err := matcherGroupBounds(matcher, input, groupIndex, cache)
		if err != nil {
			return Null, err
		}
		return String(apexSubstringUnits(input, first, last)), nil
	}
	if start < 0 || end < 0 {
		return typedNull("String"), nil
	}
	return String(input[start:end]), nil
}

func matcherGroupBounds(matcher Value, input string, groupIndex int, cache *preparedMatcherCache) (int, int, error) {
	start, end, err := matcherGroupByteBounds(matcher, groupIndex)
	if err != nil {
		return 0, 0, err
	}
	if start <= -2 || end <= -2 {
		positions := matcherPositionsFor(cache, matcher.Ref, input)
		convert := func(index int) (int, bool) {
			inside := index <= -2
			if inside {
				index = -index - 2
			}
			unit, ok := positions.unitAtByte(index)
			if inside {
				unit++
			}
			return unit, ok
		}
		first, okFirst := convert(start)
		last, okLast := convert(end)
		if !okFirst || !okLast {
			return 0, 0, fmt.Errorf("Matcher stored invalid group position")
		}
		return first, last, nil
	}
	if start < 0 || end < 0 {
		return -1, -1, nil
	}
	startIndex, err := apexStringIndexForByteIndex(input, start)
	if err != nil {
		return 0, 0, err
	}
	endIndex, err := apexStringIndexForByteIndex(input, end)
	if err != nil {
		return 0, 0, err
	}
	return startIndex, endIndex, nil
}

func matcherGroupByteBounds(matcher Value, groupIndex int) (int, int, error) {
	groups, ok := matcher.Fields["groups"]
	if !ok || groups.Kind != ValueList {
		return 0, 0, newExceptionError("System.StringException", "No match found")
	}
	offset := groupIndex * 2
	if groupIndex < 0 || groupIndex >= len(groups.List)/2 {
		return 0, 0, newExceptionError("System.StringException", fmt.Sprintf("Group index out of bounds (parameter 1): No group %d", groupIndex))
	}
	startValue := groups.List[offset]
	endValue := groups.List[offset+1]
	if startValue.Kind != ValueInt || endValue.Kind != ValueInt {
		return 0, 0, fmt.Errorf("Matcher stored invalid group state")
	}
	return int(startValue.Int), int(endValue.Int), nil
}

func matcherReplace(name string, re *regexp.Regexp, input string, region matcherRegionBounds, args []Value, all bool) (string, error) {
	if len(args) != 1 || args[0].Kind != ValueString {
		return "", fmt.Errorf("%s expects replacement String", name)
	}
	replacement, err := javaReplacementToGoTemplate(name, args[0].Text, re.NumSubexp())
	if err != nil {
		return "", fmt.Errorf("%s %w", name, err)
	}
	regionText := input[region.startByte:region.endByte]
	if all {
		return input[:region.startByte] + re.ReplaceAllString(regionText, replacement) + input[region.endByte:], nil
	}
	indices := re.FindStringSubmatchIndex(regionText)
	if indices == nil {
		return input, nil
	}
	var expanded []byte
	expanded = re.ExpandString(expanded, replacement, regionText, indices)
	return input[:region.startByte+indices[0]] + string(expanded) + input[region.startByte+indices[1]:], nil
}

func matcherReplaceWithMetadata(matcher Value, name string, re *regexp.Regexp, input string, region matcherRegionBounds, args []Value, all bool) (string, error) {
	backreferences := matcherBackreferencePairs(matcher)
	if len(backreferences) == 0 {
		return matcherReplace(name, re, input, region, args, all)
	}
	if len(args) != 1 || args[0].Kind != ValueString {
		return "", fmt.Errorf("%s expects replacement String", name)
	}
	replacement, err := javaReplacementToGoTemplate(name, args[0].Text, re.NumSubexp())
	if err != nil {
		return "", fmt.Errorf("%s %w", name, err)
	}
	regionText := input[region.startByte:region.endByte]
	var out strings.Builder
	last := 0
	replaced := false
	for _, indices := range re.FindAllStringSubmatchIndex(regionText, -1) {
		if len(indices) < 2 || indices[0] < last {
			continue
		}
		if !regexBackreferencesMatch(regionText, indices, backreferences) {
			continue
		}
		out.WriteString(regionText[last:indices[0]])
		var expanded []byte
		expanded = re.ExpandString(expanded, replacement, regionText, indices)
		out.Write(expanded)
		last = indices[1]
		replaced = true
		if !all {
			break
		}
	}
	if !replaced {
		return input, nil
	}
	out.WriteString(regionText[last:])
	return input[:region.startByte] + out.String() + input[region.endByte:], nil
}

func matcherBackreferencePairs(matcher Value) []regexBackreferencePair {
	value, ok := matcher.Fields["backreferencePairs"]
	if !ok || value.Kind != ValueString {
		return nil
	}
	return decodeRegexBackreferencePairs(value.Text)
}

func regexBackreferencesMatch(input string, indices []int, pairs []regexBackreferencePair) bool {
	for _, pair := range pairs {
		groupStart := pair.group * 2
		matchStart := pair.matchGroup * 2
		if groupStart+1 >= len(indices) || matchStart+1 >= len(indices) {
			return false
		}
		leftStart, leftEnd := indices[groupStart], indices[groupStart+1]
		rightStart, rightEnd := indices[matchStart], indices[matchStart+1]
		if leftStart < 0 || leftEnd < 0 || rightStart < 0 || rightEnd < 0 {
			return false
		}
		if input[leftStart:leftEnd] != input[rightStart:rightEnd] {
			return false
		}
	}
	return true
}

type javaReplacementSegment struct {
	literal string
	group   int
}

func parseJavaReplacement(callee, replacement string, groupCount int) ([]javaReplacementSegment, error) {
	return parseJavaReplacementWithNames(callee, replacement, groupCount, nil)
}

// javaReplacementSyntaxError carries the description java.util.regex.Matcher
// reports for a malformed replacement string.
type javaReplacementSyntaxError struct{ description string }

func (e *javaReplacementSyntaxError) Error() string { return e.description }

// parseJavaReplacementWithNames follows Matcher.appendExpandedReplacement.
func parseJavaReplacementWithNames(callee, replacement string, groupCount int, namedGroups map[string]int) ([]javaReplacementSegment, error) {
	var segments []javaReplacementSegment
	var literal strings.Builder
	flushLiteral := func() {
		if literal.Len() == 0 {
			return
		}
		segments = append(segments, javaReplacementSegment{literal: literal.String(), group: -1})
		literal.Reset()
	}
	isNameChar := func(c byte) bool {
		return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
	}
	for i := 0; i < len(replacement); i++ {
		ch := replacement[i]
		if ch == '\\' {
			i++
			if i >= len(replacement) {
				return nil, &javaReplacementSyntaxError{"character to be escaped is missing"}
			}
			_, size := utf8.DecodeRuneInString(replacement[i:])
			literal.WriteString(replacement[i : i+size])
			i += size - 1
			continue
		}
		if ch != '$' {
			literal.WriteByte(ch)
			continue
		}
		i++
		if i >= len(replacement) {
			return nil, &javaReplacementSyntaxError{"Illegal group reference: group index is missing"}
		}
		next := replacement[i]
		group := -1
		if next == '{' {
			if namedGroups == nil {
				return nil, unsupportedCallError(callee + " replacement named group references")
			}
			i++
			start := i
			for i < len(replacement) && isNameChar(replacement[i]) {
				i++
			}
			name := replacement[start:i]
			if name == "" {
				return nil, &javaReplacementSyntaxError{"named capturing group has 0 length name"}
			}
			if i >= len(replacement) || replacement[i] != '}' {
				return nil, &javaReplacementSyntaxError{"named capturing group is missing trailing '}'"}
			}
			if name[0] >= '0' && name[0] <= '9' {
				return nil, &javaReplacementSyntaxError{"capturing group name {" + name + "} starts with digit character"}
			}
			number, ok := namedGroups[name]
			if !ok {
				return nil, &javaReplacementSyntaxError{"No group with name {" + name + "}"}
			}
			group = number
		} else {
			if next < '0' || next > '9' {
				return nil, &javaReplacementSyntaxError{"Illegal group reference"}
			}
			group = int(next - '0')
			for i+1 < len(replacement) {
				digit := replacement[i+1]
				if digit < '0' || digit > '9' {
					break
				}
				candidate := group*10 + int(digit-'0')
				if groupCount < candidate {
					break
				}
				group = candidate
				i++
			}
			if group > groupCount {
				return nil, &stringReplacementGroupError{group: group}
			}
		}
		flushLiteral()
		segments = append(segments, javaReplacementSegment{group: group})
	}
	flushLiteral()
	return segments, nil
}

func javaReplacementToGoTemplate(callee, replacement string, groupCount int) (string, error) {
	segments, err := parseJavaReplacement(callee, replacement, groupCount)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for _, segment := range segments {
		if segment.group >= 0 {
			out.WriteString("${")
			out.WriteString(strconv.Itoa(segment.group))
			out.WriteByte('}')
			continue
		}
		out.WriteString(strings.ReplaceAll(segment.literal, "$", "$$"))
	}
	return out.String(), nil
}

func nextRegexSearchIndex(input string, index int) int {
	if index >= len(input) {
		return len(input) + 1
	}
	_, size := decodeApexRune(input[index:])
	if size <= 0 {
		return index + 1
	}
	return index + size
}

func listSObjectTypeName(receiver Value) string {
	for _, typeName := range []string{receiver.Static, receiver.Runtime, receiver.Type} {
		if elementType, ok := collectionElementType(typeName); ok {
			if objectName := listSObjectElementTypeName(elementType); objectName != "" {
				return objectName
			}
		}
	}
	for _, item := range receiver.List {
		if item.Kind != ValueObject {
			continue
		}
		for _, typeName := range []string{item.Type, item.Runtime, item.Static} {
			if typeName == "" || strings.EqualFold(typeName, "SObject") || strings.EqualFold(typeName, "Object") {
				continue
			}
			if objectName := listSObjectElementTypeName(typeName); objectName != "" {
				return objectName
			}
		}
		if objectName, ok := item.Fields["object"]; ok && objectName.Kind == ValueString && objectName.Text != "" {
			return objectName.Text
		}
	}
	return ""
}

func listSObjectElementTypeName(typeName string) string {
	// Reflection keeps Schema qualification in collection element identities;
	// SObject tokens use the record's API name instead.
	if hasPrefixFold(typeName, "Schema.") {
		typeName = typeName[len("Schema."):]
	}
	if isCommonSObjectTypeName(typeName) || isCustomObjectLikeName(typeName) || strings.EqualFold(typeName, "AggregateResult") {
		return typeName
	}
	return ""
}

func allocatedGenericSObjectList(receiver Value) bool {
	if !receiver.genericSObjectList {
		return false
	}
	typeName := receiver.Runtime
	if typeName == "" {
		typeName = receiver.Type
	}
	element, ok := collectionElementType(typeName)
	if !ok || !strings.EqualFold(element, "SObject") {
		return false
	}
	// A concrete declared view does not change generic SObject backing,
	// including empty lists and views returned by a typed helper.
	typedView := false
	for _, view := range []string{receiver.Type, receiver.Static} {
		if element, ok := collectionElementType(view); ok && !strings.EqualFold(element, "SObject") && listSObjectElementTypeName(element) != "" {
			typedView = true
		}
	}
	// Named schema_classification_boundaries rows extend the existing Id-only
	// singleton case to collections built with newSObject(Id). Ordinary
	// constructor twins retain their prior behavior pending exact observations.
	// Populated lists, AggregateResult and events keep their own paths.
	schemaIDs := len(receiver.List) > 0
	for _, item := range receiver.List {
		if !item.schemaIDConstructor || sObjectIDFromFields(item.Fields) == "" {
			schemaIDs = false
		}
		if item.Kind != ValueNull && item.Kind != ValueObject {
			return false
		}
		if item.Kind == ValueObject {
			if item.classInstance || item.projectClass {
				return false
			}
			typeName := runtimeObjectType(item)
			if hasSuffixFold(typeName, "__e") || strings.EqualFold(typeName, "BatchApexErrorEvent") || strings.EqualFold(typeName, "AggregateResult") {
				return false
			}
			if typedView {
				continue
			}
			for field, value := range item.Fields {
				if isInternalSObjectField(field) || strings.EqualFold(field, "Id") ||
					(isDefaultedSObjectField(item, field) && !isExplicitSObjectField(item, field)) {
					continue
				}
				if value.Kind != ValueNull || isExplicitSObjectField(item, field) {
					return false
				}
			}
		}
	}
	if typedView {
		return true
	}
	if len(receiver.List) >= 1 && len(receiver.List) <= 2 && receiver.List[0].Kind == ValueNull {
		return true
	}
	return schemaIDs || len(receiver.List) == 1 && receiver.List[0].Kind == ValueObject && sObjectIDFromFields(receiver.List[0].Fields) != ""
}

func isListSObjectElementType(typeName string) bool {
	return isCommonSObjectTypeName(typeName) || isCustomObjectLikeName(typeName) || strings.EqualFold(typeName, "AggregateResult")
}

func mapSObjectTypeName(receiver Value) string {
	if valueType := mapConcreteSObjectValueType(receiver.Type); valueType != "" {
		return valueType
	}
	return ""
}

func mapConcreteSObjectValueType(typeName string) string {
	_, valueType, ok := mapTypeArgs(typeName)
	if !ok || strings.EqualFold(valueType, "sObject") {
		return ""
	}
	if isCommonSObjectTypeName(valueType) || isCustomObjectLikeName(valueType) {
		return valueType
	}
	return ""
}

func stringArg(name string, args []Value) (string, error) {
	if len(args) != 1 {
		return "", newExceptionError("System.NullPointerException", fmt.Sprintf("%s expects 1 argument", name))
	}
	if args[0].Kind == ValueNull {
		return "", newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if strings.EqualFold(args[0].Type, "Id") {
		if idText, ok := idValueText(args[0]); ok {
			return idText, nil
		}
	}
	if args[0].Kind != ValueString {
		return "", newExceptionError("System.TypeException", fmt.Sprintf("%s expects String argument", name))
	}
	return args[0].Text, nil
}

func stringReplacementArgs(args []Value) (string, string, bool) {
	if len(args) != 2 {
		return "", "", false
	}
	target, ok := stringReplacementText(args[0])
	if !ok {
		return "", "", false
	}
	replacement, ok := stringReplacementText(args[1])
	if !ok {
		return "", "", false
	}
	return target, replacement, true
}

func stringReplacementText(value Value) (string, bool) {
	if idText, ok := typedIDValueText(value); ok {
		return displayIDText(idText), true
	}
	if value.Kind != ValueString {
		return "", false
	}
	return value.Text, true
}

func stringIntArg(name string, args []Value) (int, error) {
	if len(args) != 1 || args[0].Kind != ValueInt {
		return 0, fmt.Errorf("%s expects Integer argument", name)
	}
	return int(args[0].Int), nil
}

func stringTwoIntArgs(name string, args []Value) (int, int, error) {
	if len(args) != 2 || args[0].Kind != ValueInt || args[1].Kind != ValueInt {
		return 0, 0, fmt.Errorf("%s expects Integer arguments", name)
	}
	return int(args[0].Int), int(args[1].Int), nil
}

func stringStringIntArgs(name string, args []Value) (string, int, error) {
	if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueInt {
		return "", 0, fmt.Errorf("%s expects String and Integer arguments", name)
	}
	return args[0].Text, int(args[1].Int), nil
}

func stringStringTwoIntArgs(name string, args []Value) (string, int, int, error) {
	if len(args) != 3 || args[0].Kind != ValueString || args[1].Kind != ValueInt || args[2].Kind != ValueInt {
		return "", 0, 0, fmt.Errorf("%s expects String and two Integer arguments", name)
	}
	return args[0].Text, int(args[1].Int), int(args[2].Int), nil
}

func stringSearchArgs(name string, args []Value, defaultStart int) (string, int, error) {
	if len(args) != 1 && len(args) != 2 {
		return "", 0, fmt.Errorf("%s expects String and optional Integer arguments", name)
	}
	if args[0].Kind != ValueString || (len(args) == 2 && args[1].Kind != ValueInt) {
		return "", 0, fmt.Errorf("%s expects String and optional Integer arguments", name)
	}
	start := defaultStart
	if len(args) == 2 {
		start = int(args[1].Int)
	}
	return args[0].Text, start, nil
}

func stringCharSearchArgs(name string, args []Value, defaultStart int) (int, int, error) {
	if len(args) != 1 && len(args) != 2 {
		return 0, 0, fmt.Errorf("%s expects Integer and optional Integer arguments", name)
	}
	if args[0].Kind != ValueInt || (len(args) == 2 && args[1].Kind != ValueInt) {
		return 0, 0, fmt.Errorf("%s expects Integer and optional Integer arguments", name)
	}
	start := defaultStart
	if len(args) == 2 {
		start = int(args[1].Int)
	}
	return int(args[0].Int), start, nil
}

// hasPrefixFoldRunes and hasSuffixFoldRunes compare whole code points in place:
// a folded rune can have a different UTF-8 width (KELVIN SIGN folds to k).
func hasPrefixFoldRunes(value, prefix string) bool {
	for len(prefix) > 0 {
		if len(value) == 0 {
			return false
		}
		pr, ps := rune(prefix[0]), 1
		vr, vs := rune(value[0]), 1
		if pr >= utf8.RuneSelf {
			pr, ps = utf8.DecodeRuneInString(prefix)
		}
		if vr >= utf8.RuneSelf {
			vr, vs = utf8.DecodeRuneInString(value)
		}
		if !foldRuneEqual(vr, pr) {
			return false
		}
		prefix, value = prefix[ps:], value[vs:]
	}
	return true
}

func hasSuffixFoldRunes(value, suffix string) bool {
	for len(suffix) > 0 {
		if len(value) == 0 {
			return false
		}
		sr, ss := rune(suffix[len(suffix)-1]), 1
		vr, vs := rune(value[len(value)-1]), 1
		if sr >= utf8.RuneSelf {
			sr, ss = utf8.DecodeLastRuneInString(suffix)
		}
		if vr >= utf8.RuneSelf {
			vr, vs = utf8.DecodeLastRuneInString(value)
		}
		if !foldRuneEqual(vr, sr) {
			return false
		}
		suffix, value = suffix[:len(suffix)-ss], value[:len(value)-vs]
	}
	return true
}

// foldRuneEqual is the per-rune test strings.EqualFold applies.
func foldRuneEqual(a, b rune) bool {
	if a == b {
		return true
	}
	if a < utf8.RuneSelf && b < utf8.RuneSelf {
		if 'A' <= a && a <= 'Z' {
			a += 'a' - 'A'
		}
		if 'A' <= b && b <= 'Z' {
			b += 'a' - 'A'
		}
		return a == b
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}

func lowerASCIIByte(b byte) byte {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isASCIIString(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func dropFirstRunes(text string, count int) string {
	if count <= 0 {
		return text
	}
	runes := []rune(text)
	if count >= len(runes) {
		return ""
	}
	return string(runes[count:])
}

func dropLastRunes(text string, count int) string {
	if count <= 0 {
		return text
	}
	runes := []rune(text)
	if count >= len(runes) {
		return ""
	}
	return string(runes[:len(runes)-count])
}

func stringContainsAny(text, chars string) bool {
	for _, r := range text {
		if strings.ContainsRune(chars, r) {
			return true
		}
	}
	return false
}

func stringContainsOnly(text, chars string) bool {
	for _, r := range text {
		if !strings.ContainsRune(chars, r) {
			return false
		}
	}
	return true
}

func stringIndexOf(text, needle string, start int) int {
	if start < 0 {
		start = 0
	}
	if asciiPrefixLen(text, len(text)) == len(text) && asciiPrefixLen(needle, len(needle)) == len(needle) {
		return stringIndexOfASCII(text, needle, start)
	}
	textRunes := []rune(text)
	needleRunes := []rune(needle)
	if start > len(textRunes) {
		if len(needleRunes) == 0 {
			return len(textRunes)
		}
		return -1
	}
	if len(needleRunes) == 0 {
		return start
	}
	if len(needleRunes) > len(textRunes)-start {
		return -1
	}
	for i := start; i <= len(textRunes)-len(needleRunes); i++ {
		if runesEqual(textRunes[i:i+len(needleRunes)], needleRunes) {
			return i
		}
	}
	return -1
}

func stringLastIndexOf(text, needle string, start int) int {
	textRunes := []rune(text)
	needleRunes := []rune(needle)
	if len(needleRunes) == 0 {
		if start < 0 {
			return -1
		}
		if start > len(textRunes) {
			return len(textRunes)
		}
		return start
	}
	if len(needleRunes) > len(textRunes) {
		return -1
	}
	if start > len(textRunes)-len(needleRunes) {
		start = len(textRunes) - len(needleRunes)
	}
	if start < 0 {
		return -1
	}
	for i := start; i >= 0; i-- {
		if runesEqual(textRunes[i:i+len(needleRunes)], needleRunes) {
			return i
		}
	}
	return -1
}

func stringIndexOfFold(text, needle string, start int) int {
	if start < 0 {
		start = 0
	}
	if isASCIIString(text) && isASCIIString(needle) {
		// Rune and byte positions coincide, and ASCII folds byte for byte.
		if start > len(text) {
			if len(needle) == 0 {
				return len(text)
			}
			return -1
		}
		if len(needle) == 0 {
			return start
		}
		first := lowerASCIIByte(needle[0])
		for i := start; i+len(needle) <= len(text); i++ {
			if lowerASCIIByte(text[i]) != first {
				continue
			}
			j := 1
			for j < len(needle) && lowerASCIIByte(text[i+j]) == lowerASCIIByte(needle[j]) {
				j++
			}
			if j == len(needle) {
				return i
			}
		}
		return -1
	}
	textRunes := []rune(text)
	needleRunes := []rune(needle)
	if start > len(textRunes) {
		if len(needleRunes) == 0 {
			return len(textRunes)
		}
		return -1
	}
	if len(needleRunes) == 0 {
		return start
	}
	if len(needleRunes) > len(textRunes)-start {
		return -1
	}
	for i := start; i <= len(textRunes)-len(needleRunes); i++ {
		match := true
		for j, r := range needleRunes {
			if !foldRuneEqual(textRunes[i+j], r) {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func stringLastIndexOfFold(text, needle string, start int) int {
	textRunes := []rune(text)
	needleRunes := []rune(needle)
	if len(needleRunes) == 0 {
		if start < 0 {
			return -1
		}
		if start > len(textRunes) {
			return len(textRunes)
		}
		return start
	}
	if len(needleRunes) > len(textRunes) {
		return -1
	}
	if start > len(textRunes)-len(needleRunes) {
		start = len(textRunes) - len(needleRunes)
	}
	if start < 0 {
		return -1
	}
	for i := start; i >= 0; i-- {
		if strings.EqualFold(string(textRunes[i:i+len(needleRunes)]), needle) {
			return i
		}
	}
	return -1
}

func stringIndexOfDifference(left, right string) int {
	leftUnits := apexStringUTF16Units(left)
	rightUnits := apexStringUTF16Units(right)
	limit := len(leftUnits)
	if len(rightUnits) < limit {
		limit = len(rightUnits)
	}
	for i := 0; i < limit; i++ {
		if leftUnits[i] != rightUnits[i] {
			return i
		}
	}
	if len(leftUnits) != len(rightUnits) {
		return limit
	}
	return -1
}

func stringIndexOfAny(text, chars string) int {
	if text == "" || chars == "" {
		return -1
	}
	for i, r := range []rune(text) {
		if strings.ContainsRune(chars, r) {
			return i
		}
	}
	return -1
}

func stringIndexOfAnyBut(text, chars string) int {
	if text == "" {
		return -1
	}
	if chars == "" {
		return 0
	}
	for i, r := range []rune(text) {
		if !strings.ContainsRune(chars, r) {
			return i
		}
	}
	return -1
}

func stringLastIndexOfAny(text, chars string) int {
	if text == "" || chars == "" {
		return -1
	}
	runes := []rune(text)
	for i := len(runes) - 1; i >= 0; i-- {
		if strings.ContainsRune(chars, runes[i]) {
			return i
		}
	}
	return -1
}

func countStringMatches(text, needle string) int {
	if needle == "" {
		return 0
	}
	count := 0
	for start := 0; ; {
		i := strings.Index(text[start:], needle)
		if i < 0 {
			return count
		}
		count++
		start += i + len(needle)
	}
}

func stringAllRunes(text string, pred func(rune) bool, emptyValue bool) bool {
	if text == "" {
		return emptyValue
	}
	for _, r := range text {
		if !pred(r) {
			return false
		}
	}
	return true
}

func stringOrdinalIndexOf(text, needle string, ordinal int, last bool) int {
	if ordinal <= 0 || needle == "" {
		return -1
	}
	textRunes := []rune(text)
	needleRunes := []rune(needle)
	if len(needleRunes) > len(textRunes) {
		return -1
	}
	seen := 0
	if last {
		for i := len(textRunes) - len(needleRunes); i >= 0; i-- {
			if runesEqual(textRunes[i:i+len(needleRunes)], needleRunes) {
				seen++
				if seen == ordinal {
					return i
				}
			}
		}
		return -1
	}
	for i := 0; i <= len(textRunes)-len(needleRunes); i++ {
		if runesEqual(textRunes[i:i+len(needleRunes)], needleRunes) {
			seen++
			if seen == ordinal {
				return i
			}
		}
	}
	return -1
}

func runesEqual(left, right []rune) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func stringReplaceLiteral(text, target, replacement string, ignoreCase, once bool) string {
	if target == "" {
		return text
	}
	textRunes := []rune(text)
	targetRunes := []rune(target)
	if len(targetRunes) > len(textRunes) {
		return text
	}
	var b strings.Builder
	matched := false
	for i := 0; i < len(textRunes); {
		if (!once || !matched) && i <= len(textRunes)-len(targetRunes) && runeWindowMatches(textRunes[i:i+len(targetRunes)], targetRunes, ignoreCase) {
			b.WriteString(replacement)
			i += len(targetRunes)
			matched = true
			continue
		}
		b.WriteRune(textRunes[i])
		i++
	}
	return b.String()
}

func stringSubstringBetween(text string, args []Value) (Value, bool, error) {
	var open, close string
	switch {
	case len(args) == 1 && args[0].Kind == ValueString:
		open = args[0].Text
		close = args[0].Text
	case len(args) == 2 && args[0].Kind == ValueString && args[1].Kind == ValueString:
		open = args[0].Text
		close = args[1].Text
	default:
		return Null, true, fmt.Errorf("String.substringBetween expects tag String or open and close Strings")
	}
	start := strings.Index(text, open)
	if start < 0 {
		return Null, true, nil
	}
	contentStart := start + len(open)
	end := strings.Index(text[contentStart:], close)
	if end < 0 {
		return Null, true, nil
	}
	return String(text[contentStart : contentStart+end]), true, nil
}

func runeWindowMatches(window, target []rune, ignoreCase bool) bool {
	if len(window) != len(target) {
		return false
	}
	for i := range window {
		if ignoreCase {
			if !strings.EqualFold(string(window[i]), string(target[i])) {
				return false
			}
			continue
		}
		if window[i] != target[i] {
			return false
		}
	}
	return true
}

func stringOverlay(text, overlay string, start, end int) string {
	runes := []rune(text)
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > len(runes) {
		start = len(runes)
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start, end = end, start
	}
	return string(runes[:start]) + overlay + string(runes[end:])
}

func stringRotate(text string, shift int) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}
	offset := shift % len(runes)
	if offset < 0 {
		offset += len(runes)
	}
	if offset == 0 {
		return text
	}
	split := len(runes) - offset
	return string(runes[split:]) + string(runes[:split])
}

func stringSwapCase(text string) string {
	return mapApexStringSegments(text, stringSwapCaseSegment)
}

func stringSwapCaseSegment(text string) string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case unicode.IsUpper(r), unicode.IsTitle(r):
			b.WriteString(strings.ToLower(string(r)))
		case unicode.IsLower(r):
			b.WriteString(strings.ToUpper(string(r)))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

type stringStripMode int

const (
	stripBoth stringStripMode = iota
	stripStart
	stripEnd
)

func stringStrip(text string, args []Value, mode stringStripMode) (string, error) {
	if len(args) > 1 || (len(args) == 1 && args[0].Kind != ValueString) {
		return "", fmt.Errorf("String strip expects optional stripChars String")
	}
	if len(args) == 0 {
		return stripByPredicate(text, mode, unicode.IsSpace), nil
	}
	chars := args[0].Text
	if chars == "" {
		return text, nil
	}
	return stripByPredicate(text, mode, func(r rune) bool { return strings.ContainsRune(chars, r) }), nil
}

func stripByPredicate(text string, mode stringStripMode, pred func(rune) bool) string {
	runes := []rune(text)
	start := 0
	end := len(runes)
	if mode == stripBoth || mode == stripStart {
		for start < end && pred(runes[start]) {
			start++
		}
	}
	if mode == stripBoth || mode == stripEnd {
		for end > start && pred(runes[end-1]) {
			end--
		}
	}
	return string(runes[start:end])
}

var htmlTagPattern = regexp.MustCompile(`(?s)<[^>]*>`)
var htmlScriptStylePattern = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)\s*>`)

func stripHTMLTags(text string) string {
	text = htmlScriptStylePattern.ReplaceAllString(text, "")
	return html.UnescapeString(htmlTagPattern.ReplaceAllString(text, ""))
}

func stringStaticStripAll(args []Value) (Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, fmt.Errorf("String.stripAll expects List<String> and optional stripChars String")
	}
	if args[0].Kind != ValueList || (len(args) == 2 && args[1].Kind != ValueString) {
		return Null, fmt.Errorf("String.stripAll expects List<String> and optional stripChars String")
	}
	stripArgs := []Value{}
	if len(args) == 2 {
		stripArgs = []Value{args[1]}
	}
	out := make([]Value, 0, len(args[0].List))
	for _, item := range args[0].List {
		if item.Kind == ValueNull {
			out = append(out, Null)
			continue
		}
		if item.Kind != ValueString {
			return Null, fmt.Errorf("String.stripAll expects List<String>")
		}
		stripped, err := stringStrip(item.Text, stripArgs, stripBoth)
		if err != nil {
			return Null, err
		}
		out = append(out, String(stripped))
	}
	return List(out...), nil
}

func stringRegexReplace(name, text string, args []Value, all bool) (string, error) {
	return stringRegexReplaceWithPolicy(name, text, args, all, true)
}

func stringRegexReplaceWithPolicy(name, text string, args []Value, all, directAssertionAPI bool) (string, error) {
	for _, arg := range args {
		if arg.Kind == ValueNull {
			return "", newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
	}
	if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueString {
		return "", fmt.Errorf("%s expects regex and replacement Strings", name)
	}
	matcher := Object("Matcher")
	matcher.Fields["patternSource"] = args[0]
	restart := replacementRestartPolicy{midpoint: true}
	if directAssertionAPI {
		restart.assertion = directReplacementAssertionRestart
	}
	replaced, err := matcherReplaceRegexp2(name, matcher, text, matcherRegionBounds{endByte: len(text)}, args[1:], all, restart, nil)
	var groupErr *stringReplacementGroupError
	if errors.As(err, &groupErr) {
		return "", newExceptionError("StringException", fmt.Sprintf("Index out of Bounds: No group %d", groupErr.group))
	}
	// The shared matcher compiler reports PatternSyntaxException. String's
	// replacement APIs expose the same syntax message as StringException.
	var syntaxErr *apexThrowError
	if errors.As(err, &syntaxErr) && syntaxErr.value.Type == "PatternSyntaxException" {
		return "", newExceptionError("System.StringException", syntaxErr.value.Fields["message"].Text)
	}
	return replaced, err
}

func stringRegexReplaceQuotedPositiveLookaround(callee, text, pattern, replacement string, all bool) (string, bool, error) {
	if !strings.HasPrefix(pattern, `(?<=")`) || !strings.HasSuffix(pattern, `(?=")`) {
		return "", false, nil
	}
	core := pattern[len(`(?<=")`) : len(pattern)-len(`(?=")`)]
	if feature := unsupportedJavaRegexFeature(core); feature != "" {
		return "", true, unsupportedCallError(callee + " " + feature)
	}
	re, err := regexp.Compile(`"` + core + `"`)
	if err != nil {
		return "", true, fmt.Errorf("%s invalid regex: %w", callee, err)
	}
	repl, err := javaReplacementToGoTemplate(callee, `"`+replacement+`"`, re.NumSubexp())
	if err != nil {
		return "", true, fmt.Errorf("%s %w", callee, err)
	}
	if all {
		return re.ReplaceAllString(text, repl), true, nil
	}
	indices := re.FindStringSubmatchIndex(text)
	if indices == nil {
		return text, true, nil
	}
	var expanded []byte
	expanded = re.ExpandString(expanded, repl, text, indices)
	return text[:indices[0]] + string(expanded) + text[indices[1]:], true, nil
}

func stringRegexReplaceTerminalPositiveLookahead(callee, text, pattern, lookahead, replacement string, all bool) (string, error) {
	if feature := unsupportedJavaRegexFeature(pattern); feature != "" {
		return "", unsupportedCallError(callee + " " + feature)
	}
	if feature := unsupportedJavaRegexFeature(lookahead); feature != "" {
		return "", unsupportedCallError(callee + " " + feature)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("%s invalid regex: %w", callee, err)
	}
	repl, err := javaReplacementToGoTemplate(callee, replacement, re.NumSubexp())
	if err != nil {
		return "", fmt.Errorf("%s %w", callee, err)
	}
	matches := re.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text, nil
	}
	var out strings.Builder
	last := 0
	replaced := false
	for _, indices := range matches {
		if indices[0] < last || !regexLookaheadMatches(lookahead, text, indices[1]) {
			continue
		}
		out.WriteString(text[last:indices[0]])
		var expanded []byte
		expanded = re.ExpandString(expanded, repl, text, indices)
		out.Write(expanded)
		last = indices[1]
		replaced = true
		if !all {
			break
		}
	}
	if !replaced {
		return text, nil
	}
	out.WriteString(text[last:])
	return out.String(), nil
}

func stringRegexReplaceNegativeLookbehindLiteral(callee, text, pattern, replacement string, all bool) (string, bool, error) {
	if !strings.HasPrefix(pattern, "(?<!") {
		return "", false, nil
	}
	close := strings.IndexByte(pattern, ')')
	if close != len(pattern)-2 || close < len("(?<!)") {
		return "", false, nil
	}
	behind := pattern[len("(?<!"):close]
	if behind != `\\` {
		return "", false, nil
	}
	target := pattern[len(pattern)-1]
	repl, err := javaReplacementToGoTemplate(callee, replacement, 0)
	if err != nil {
		return "", true, fmt.Errorf("%s %w", callee, err)
	}
	var out strings.Builder
	replaced := false
	for i := 0; i < len(text); i++ {
		if text[i] == target && (i == 0 || text[i-1] != '\\') && (all || !replaced) {
			out.WriteString(repl)
			replaced = true
			continue
		}
		out.WriteByte(text[i])
	}
	if !replaced {
		return text, true, nil
	}
	return out.String(), true, nil
}

func stringRegexSplit(text string, args []Value) ([]string, error) {
	return stringRegexSplitWithPolicy(text, args, true)
}

func stringRegexSplitWithPolicy(text string, args []Value, capturedAPI bool) ([]string, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("String.split expects regex String and optional Integer limit")
	}
	if len(args) >= 1 && args[0].Kind == ValueNull {
		// Native String.split and Pattern.split reject a null argument with
		// NullPointerException (regex_java_divergence d3_n_split, d3_n_psplit).
		return nil, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if args[0].Kind != ValueString || (len(args) == 2 && args[1].Kind != ValueInt) {
		return nil, fmt.Errorf("String.split expects regex String and optional Integer limit")
	}
	limit := int64(0)
	if len(args) == 2 {
		limit = args[1].Int
	}
	return splitRegexWithPolicy("String.split", args[0].Text, text, limit, capturedAPI && len(args) == 1)
}

func splitRegex(name, pattern, text string, limit int64) ([]string, error) {
	return splitRegexWithPolicy(name, pattern, text, limit, true)
}

func splitRegexWithPolicy(name, pattern, text string, limit int64, capturedAPI bool) ([]string, error) {
	if pattern == "" {
		return splitStringCharactersWithPolicy(text, limit, capturedAPI), nil
	}
	return splitRegexRegexp2(name, pattern, text, limit)
}

func splitStringCharacters(text string, limit int64) []string {
	return splitStringCharactersWithPolicy(text, limit, true)
}

func splitStringCharactersWithPolicy(text string, limit int64, capturedAPI bool) []string {
	// Native empty-pattern splitting with the default limit visits each UTF-16
	// boundary, including the boundary between the halves of a pair.
	if capturedAPI && limit == 0 && matcherCapturedPositionSubject(text) {
		for _, r := range text {
			if r > 0xffff {
				units := apexStringUTF16Units(text)
				parts := make([]string, len(units))
				for i := range parts {
					parts[i] = apexStringFromUTF16Units(units[i : i+1])
				}
				return parts
			}
		}
	}
	// The only empty match in "" is at index 0 and never splits, so no trailing empty part exists.
	if limit == 1 || text == "" {
		return []string{text}
	}
	var parts []string
	start := 0
	splits := int64(0)
	for i := range text {
		if i == 0 {
			continue
		}
		if limit > 0 && splits >= limit-1 {
			break
		}
		parts = append(parts, text[start:i])
		start = i
		splits++
	}
	parts = append(parts, text[start:])
	if limit != 0 && (limit < 0 || splits < limit-1) {
		parts = append(parts, "")
	}
	return parts
}

func wholePositiveLookahead(pattern string) (string, bool) {
	if !strings.HasPrefix(pattern, "(?=") || !strings.HasSuffix(pattern, ")") {
		return "", false
	}
	end := regexGroupEnd(pattern, 0)
	if end != len(pattern)-1 {
		return "", false
	}
	return pattern[3:end], true
}

func splitRegexPositiveLookahead(name, lookahead, text string, limit int64) ([]string, error) {
	if feature := unsupportedJavaRegexFeature(lookahead); feature != "" {
		return nil, unsupportedCallError(name + " " + feature)
	}
	re, err := regexp.Compile("^(?:" + lookahead + ")")
	if err != nil {
		return nil, fmt.Errorf("%s invalid regex: %w", name, err)
	}
	if limit == 1 {
		return []string{text}, nil
	}
	var parts []string
	start := 0
	splits := int64(0)
	for i := nextRegexSearchIndex(text, 0); i <= len(text); i = nextRegexSearchIndex(text, i) {
		if limit > 0 && splits >= limit-1 {
			break
		}
		if !re.MatchString(text[i:]) {
			if i == len(text) {
				break
			}
			continue
		}
		parts = append(parts, text[start:i])
		start = i
		splits++
		if i == len(text) {
			break
		}
	}
	parts = append(parts, text[start:])
	if limit == 0 {
		for len(parts) > 0 && parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
	}
	return parts, nil
}

func splitRegexCanMatchEmpty(pattern string, re *regexp.Regexp) bool {
	if re.MatchString("") {
		return true
	}
	return pattern == "^" || pattern == "$" || strings.Contains(pattern, `\b`)
}

func patternSplit(source string, args []Value) ([]string, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("Pattern.split expects input String and optional Integer limit")
	}
	if len(args) >= 1 && args[0].Kind == ValueNull {
		// Native String.split and Pattern.split reject a null argument with
		// NullPointerException (regex_java_divergence d3_n_split, d3_n_psplit).
		return nil, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if args[0].Kind != ValueString || (len(args) == 2 && args[1].Kind != ValueInt) {
		return nil, fmt.Errorf("Pattern.split expects input String and optional Integer limit")
	}
	limit := int64(0)
	if len(args) == 2 {
		limit = args[1].Int
	}
	return splitRegex("Pattern.split", source, args[0].Text, limit)
}

func patternSplitValue(pattern Value, args []Value) ([]string, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("Pattern.split expects input String and optional Integer limit")
	}
	if len(args) >= 1 && args[0].Kind == ValueNull {
		// Native String.split and Pattern.split reject a null argument with
		// NullPointerException (regex_java_divergence d3_n_split, d3_n_psplit).
		return nil, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if args[0].Kind != ValueString || (len(args) == 2 && args[1].Kind != ValueInt) {
		return nil, fmt.Errorf("Pattern.split expects input String and optional Integer limit")
	}
	limit := int64(0)
	if len(args) == 2 {
		limit = args[1].Int
	}
	source, err := patternSourceOnly(pattern)
	if err != nil {
		return nil, err
	}
	return splitRegexWithPolicy("Pattern.split", source, args[0].Text, limit, false)
}

func unsupportedJavaRegexFeature(source string) string {
	inClass := false
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\\':
			if i+1 < len(source) {
				next := source[i+1]
				if next >= '1' && next <= '9' {
					return "Java regex backreferences"
				}
				if next == 'k' {
					return "Java regex named backreferences"
				}
				if next == 'Q' || next == 'E' {
					return "Java regex quote escapes"
				}
				if next == 'G' {
					return "Java regex previous-match boundary"
				}
				if next == 'R' {
					return "Java regex linebreak matcher"
				}
				if next == 'X' {
					return "Java regex grapheme matcher"
				}
				if next == 'h' || next == 'H' || next == 'v' || next == 'V' {
					return "Java regex horizontal/vertical whitespace classes"
				}
				if (next == 'p' || next == 'P') && i+2 < len(source) && source[i+2] == '{' {
					end := strings.IndexByte(source[i+3:], '}')
					if end >= 0 {
						className := source[i+3 : i+3+end]
						if javaOnlyUnicodeClass(className) {
							return "Java regex Unicode character classes"
						}
					}
				}
				i++
			}
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '&':
			if inClass && i+1 < len(source) && source[i+1] == '&' {
				return "Java regex character-class intersections"
			}
		case '(':
			if inClass {
				continue
			}
			if i+2 >= len(source) || source[i+1] != '?' {
				continue
			}
			switch source[i+2] {
			case '<':
				if i+3 < len(source) && (source[i+3] == '=' || source[i+3] == '!') {
					return "Java regex lookbehind"
				}
				return "Java regex named groups"
			case 'P':
				if i+3 < len(source) && source[i+3] == '<' {
					return "Java regex named groups"
				}
			case '=', '!':
				return "Java regex lookahead"
			case '>':
				return "Java regex atomic groups"
			default:
				if unsupportedInlineJavaRegexFlags(source[i+2:]) {
					return "Java regex inline flags"
				}
			}
		case '*', '+', '?', '}':
			if !inClass && i+1 < len(source) && source[i+1] == '+' {
				return "Java regex possessive quantifiers"
			}
		}
	}
	return ""
}

func stripFixedCountPossessiveQuantifiers(source string) string {
	var out strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		ch := source[i]
		switch ch {
		case '\\':
			out.WriteByte(ch)
			if i+1 < len(source) {
				i++
				out.WriteByte(source[i])
			}
		case '[':
			inClass = true
			out.WriteByte(ch)
		case ']':
			inClass = false
			out.WriteByte(ch)
		case '}':
			out.WriteByte(ch)
			if !inClass && i+1 < len(source) && source[i+1] == '+' && fixedCountQuantifierEndsAt(source, i) {
				i++
			}
		default:
			out.WriteByte(ch)
		}
	}
	return out.String()
}

func fixedCountQuantifierEndsAt(source string, end int) bool {
	start := strings.LastIndexByte(source[:end], '{')
	if start < 0 || start == end-1 {
		return false
	}
	for i := start + 1; i < end; i++ {
		if source[i] < '0' || source[i] > '9' {
			return false
		}
	}
	return true
}

func stripTerminalPositiveLookahead(source string) (string, string, bool) {
	if !strings.HasSuffix(source, ")") {
		return source, "", false
	}
	inClass := false
	depth := 0
	for i := len(source) - 1; i >= 0; i-- {
		if isEscapedRegexByte(source, i) {
			continue
		}
		switch source[i] {
		case ']':
			if depth == 0 {
				inClass = true
			}
		case '[':
			if depth == 0 {
				inClass = false
			}
		case ')':
			if !inClass {
				depth++
			}
		case '(':
			if inClass {
				continue
			}
			depth--
			if depth != 0 {
				continue
			}
			if strings.HasPrefix(source[i:], "(?=") {
				return source[:i], source[i+3 : len(source)-1], true
			}
			return source, "", false
		}
	}
	return source, "", false
}

func stripNegativeLookaheadAssertions(source string) (string, []regexNegativeLookaheadAssertion) {
	var out strings.Builder
	var lookaheads []regexNegativeLookaheadAssertion
	inClass := false
	for i := 0; i < len(source); {
		if isEscapedRegexByte(source, i) {
			out.WriteByte(source[i])
			i++
			continue
		}
		switch source[i] {
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '(':
			if !inClass && strings.HasPrefix(source[i:], "(?!") {
				end := regexGroupEnd(source, i)
				if end < 0 {
					out.WriteByte(source[i])
					i++
					continue
				}
				lookaheads = append(lookaheads, regexNegativeLookaheadAssertion{
					Prefix:    out.String(),
					Lookahead: source[i+3 : end],
				})
				i = end + 1
				continue
			}
		}
		out.WriteByte(source[i])
		i++
	}
	return out.String(), lookaheads
}

func stripLeadingPositiveLookaheadAssertions(source string) (string, []string) {
	var lookaheads []string
	for strings.HasPrefix(source, "(?=") {
		end := regexGroupEnd(source, 0)
		if end < 0 {
			break
		}
		lookaheads = append(lookaheads, source[3:end])
		source = source[end+1:]
	}
	return source, lookaheads
}

func regexGroupEnd(source string, start int) int {
	if start < 0 || start >= len(source) || source[start] != '(' {
		return -1
	}
	inClass := false
	depth := 0
	for i := start; i < len(source); i++ {
		if isEscapedRegexByte(source, i) {
			continue
		}
		switch source[i] {
		case '[':
			if !inClass {
				inClass = true
			}
		case ']':
			if inClass {
				inClass = false
			}
		case '(':
			if !inClass {
				depth++
			}
		case ')':
			if !inClass {
				depth--
				if depth == 0 {
					return i
				}
			}
		}
	}
	return -1
}

func isEscapedRegexByte(source string, index int) bool {
	slashes := 0
	for i := index - 1; i >= 0 && source[i] == '\\'; i-- {
		slashes++
	}
	return slashes%2 == 1
}

func javaRegexQuoteEscapesToGo(source string) (string, error) {
	return normalizeJavaRegexEscapesForGo(javaRegexRemoveQuoting(source)), nil
}

// javaRegexRemoveQuoting rewrites \Q...\E into escaped literals before the
// pattern is parsed, as Pattern does, so every later index and the x flag see
// the quoted text as ordinary characters.
func javaRegexRemoveQuoting(source string) string {
	if !strings.Contains(source, `\Q`) {
		return source
	}
	if !hasLoneSurrogate(source) {
		return string(javaRemoveQEQuoting([]rune(source)))
	}
	var out strings.Builder
	writeApexRunes(&out, javaRemoveQEQuoting(apexCodeUnitRunes(source)), true)
	return out.String()
}

// Salesforce's Java regex accepts an escaped underscore as a literal
// underscore. Go's regexp engines reject \_ as an unknown escape, so remove
// only an unescaped slash before underscore while preserving escaped slashes.
func normalizeJavaRegexEscapesForGo(source string) string {
	var out strings.Builder
	for i := 0; i < len(source); i++ {
		if source[i] == '\\' && i+1 < len(source) && source[i+1] == '_' && !isEscapedRegexByte(source, i) {
			out.WriteByte('_')
			i++
			continue
		}
		out.WriteByte(source[i])
	}
	return out.String()
}

func javaOnlyUnicodeClass(className string) bool {
	lower := strings.ToLower(className)
	return strings.HasPrefix(lower, "java") || strings.HasPrefix(className, "Is") || strings.HasPrefix(className, "In")
}

func unsupportedInlineJavaRegexFlags(suffix string) bool {
	sawFlag := false
	for i := 0; i < len(suffix); i++ {
		switch suffix[i] {
		case 'i', 'm', 's', '-':
			sawFlag = true
			continue
		case 'd', 'u', 'U':
			return true
		case 'x':
			sawFlag = true
			continue
		case ':', ')':
			return false
		default:
			return false
		}
	}
	return sawFlag
}

func stringList(parts []string) Value {
	values := make([]Value, 0, len(parts))
	for _, part := range parts {
		values = append(values, String(part))
	}
	return List(values...)
}

func escapeCSV(text string) string {
	if !strings.ContainsAny(text, ",\r\n\"") {
		return text
	}
	return `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
}

func unescapeCSV(text string) string {
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		content := text[1 : len(text)-1]
		if !strings.ContainsAny(content, ",\r\n\"") {
			return text
		}
		return strings.ReplaceAll(content, `""`, `"`)
	}
	return text
}

func escapeHTMLCore(text string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return replacer.Replace(text)
}

func escapeXML(text string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(text)
}

func escapeXML10(text string) string {
	var b strings.Builder
	for _, r := range text {
		if !validXML10Rune(r) {
			continue
		}
		if (r >= 0x7f && r <= 0x84) || (r >= 0x86 && r <= 0x9f) {
			writeNumericEntity(&b, r)
			continue
		}
		writeEscapedXMLRune(&b, r)
	}
	return b.String()
}

func escapeXML11(text string) string {
	var b strings.Builder
	for _, r := range text {
		if !validXML11Rune(r) {
			continue
		}
		if (r >= 0x1 && r <= 0x8) || (r >= 0xb && r <= 0xc) || (r >= 0xe && r <= 0x1f) || (r >= 0x7f && r <= 0x84) || (r >= 0x86 && r <= 0x9f) {
			writeNumericEntity(&b, r)
			continue
		}
		writeEscapedXMLRune(&b, r)
	}
	return b.String()
}

func validXML10Rune(r rune) bool {
	return r == 0x9 || r == 0xa || r == 0xd ||
		(r >= 0x20 && r <= 0xd7ff) ||
		(r >= 0xe000 && r <= 0xfffd) ||
		(r >= 0x10000 && r <= 0x10ffff)
}

func validXML11Rune(r rune) bool {
	return (r >= 0x1 && r <= 0xd7ff) ||
		(r >= 0xe000 && r <= 0xfffd) ||
		(r >= 0x10000 && r <= 0x10ffff)
}

func writeEscapedXMLRune(b *strings.Builder, r rune) {
	switch r {
	case '&':
		b.WriteString("&amp;")
	case '<':
		b.WriteString("&lt;")
	case '>':
		b.WriteString("&gt;")
	case '"':
		b.WriteString("&quot;")
	case '\'':
		b.WriteString("&apos;")
	default:
		b.WriteRune(r)
	}
}

func writeNumericEntity(b *strings.Builder, r rune) {
	b.WriteString("&#")
	b.WriteString(strconv.FormatInt(int64(r), 10))
	b.WriteByte(';')
}

func unescapeHTMLEntities(text string) string {
	return unescapeCoreEntities(text, false, xmlEntityAny, html3NamedEntityReplacements)
}

func unescapeHTML4Entities(text string) string {
	return unescapeCoreEntities(text, false, xmlEntityAny, html4NamedEntityReplacements)
}

type xmlEntityMode int

const (
	xmlEntityAny xmlEntityMode = iota
	xmlEntity10
	xmlEntity11
)

func unescapeXMLEntities(text string, mode xmlEntityMode) string {
	return unescapeCoreEntities(text, true, mode, nil)
}

func unescapeCoreEntities(text string, xml bool, mode xmlEntityMode, additional map[string]string) string {
	if !strings.Contains(text, "&") {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '&' {
			r, size := utf8.DecodeRuneInString(text[i:])
			b.WriteRune(r)
			i += size
			continue
		}
		semi := strings.IndexByte(text[i:], ';')
		if semi < 0 {
			b.WriteByte(text[i])
			i++
			continue
		}
		semi += i
		entity := text[i+1 : semi]
		if replacement, ok := coreEntityReplacement(entity, xml, mode, additional); ok {
			b.WriteString(replacement)
			i = semi + 1
			continue
		}
		b.WriteString(text[i : semi+1])
		i = semi + 1
	}
	return b.String()
}

func coreEntityReplacement(entity string, xml bool, mode xmlEntityMode, additional map[string]string) (string, bool) {
	switch entity {
	case "lt":
		return "<", true
	case "gt":
		return ">", true
	case "amp":
		return "&", true
	case "quot":
		return `"`, true
	case "apos":
		if xml {
			return "'", true
		}
		return "", false
	case "#39":
		return "'", true
	}
	if !xml {
		if replacement, ok := additional[entity]; ok {
			return replacement, true
		}
	}
	if strings.HasPrefix(entity, "#") {
		if r, ok := parseNumericEntity(entity[1:], mode); ok {
			return string(r), true
		}
	}
	return "", false
}

func parseNumericEntity(entity string, mode xmlEntityMode) (rune, bool) {
	if entity == "" {
		return 0, false
	}
	base := 10
	digits := entity
	if strings.HasPrefix(entity, "x") || strings.HasPrefix(entity, "X") {
		base = 16
		digits = entity[1:]
	}
	if digits == "" {
		return 0, false
	}
	if !validNumericEntityDigits(digits, base) {
		return 0, false
	}
	value, err := strconv.ParseInt(digits, base, 32)
	if err != nil || value <= 0 || value > utf8.MaxRune || isUTF16Surrogate(rune(value)) {
		return 0, false
	}
	r := rune(value)
	switch mode {
	case xmlEntity10:
		if !validXML10Rune(r) {
			return 0, false
		}
	case xmlEntity11:
		if !validXML11Rune(r) {
			return 0, false
		}
	}
	return r, true
}

func validNumericEntityDigits(digits string, base int) bool {
	for _, r := range digits {
		if base == 10 {
			if r < '0' || r > '9' {
				return false
			}
			continue
		}
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			continue
		}
		return false
	}
	return true
}

func isUTF16Surrogate(r rune) bool {
	return r >= 0xd800 && r <= 0xdfff
}

func escapeJavaLike(text string, escapeSingleQuote, escapeSlash bool) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		r, size := decodeApexRune(text[i:])
		i += size
		switch r {
		case '\b':
			b.WriteString(`\b`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		case '"':
			b.WriteString(`\"`)
		case '\'':
			if escapeSingleQuote {
				b.WriteString(`\'`)
			} else {
				b.WriteRune(r)
			}
		case '\\':
			b.WriteString(`\\`)
		case '/':
			if escapeSlash {
				b.WriteString(`\/`)
			} else {
				b.WriteRune(r)
			}
		default:
			if r < 32 || r > 0x7e {
				writeUnicodeEscapes(&b, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func escapeUnicode(text string) string {
	return escapeJavaLike(text, false, false)
}

func writeUnicodeEscapes(b *strings.Builder, r rune) {
	if r >= 0xD800 && r <= 0xDFFF {
		// A lone surrogate is its own code unit; utf16.Encode would replace it.
		b.WriteString(fmt.Sprintf(`\u%04X`, r))
		return
	}
	for _, unit := range utf16.Encode([]rune{r}) {
		b.WriteString(`\u`)
		b.WriteString(fmt.Sprintf("%04X", unit))
	}
}

func unescapeJavaLike(name, text string) (string, error) {
	return decodeJavaEscapes(name, text, false)
}

func decodeJavaEscapes(name, text string, getChars bool) (string, error) {
	// Lone surrogates, raw or from a \u escape, keep their code unit; a []rune
	// round trip would turn them into U+FFFD.
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			_, size := decodeApexRune(text[i:])
			out = append(out, text[i:i+size]...)
			i += size - 1
			continue
		}
		i++
		if i >= len(text) {
			if getChars {
				break
			}
			return "", fmt.Errorf("%s trailing escape", name)
		}
		switch text[i] {
		case 'b':
			out = append(out, '\b')
		case 'n':
			out = append(out, '\n')
		case 't':
			out = append(out, '\t')
		case 'f':
			out = append(out, '\f')
		case 'r':
			out = append(out, '\r')
		case '"', '\'', '\\', '/':
			out = append(out, text[i])
		case '0', '1', '2', '3', '4', '5', '6', '7':
			value := int(text[i] - '0')
			maxDigits := 2
			if text[i] > '3' {
				maxDigits = 1
			}
			for digits := 0; digits < maxDigits && i+1 < len(text); digits++ {
				next := text[i+1]
				if next < '0' || next > '7' {
					break
				}
				value = value*8 + int(next-'0')
				i++
			}
			out = utf8.AppendRune(out, rune(value))
		case 'u':
			units := []uint16{}
			for {
				if getChars {
					// GetChars permits repeated u markers and an optional plus
					// before the four hex digits.
					for i+1 < len(text) && text[i+1] == 'u' {
						i++
					}
					if i+1 < len(text) && text[i+1] == '+' {
						i++
					}
				}
				if getChars {
					unit, size, ok := getCharsHexUnit(text[i+1:])
					if !ok {
						return "", fmt.Errorf("%s invalid unicode escape", name)
					}
					units = append(units, unit)
					i += size
				} else {
					if i+4 >= len(text) {
						return "", fmt.Errorf("%s invalid unicode escape", name)
					}
					value, err := strconv.ParseUint(text[i+1:i+5], 16, 16)
					if err != nil {
						return "", fmt.Errorf("%s invalid unicode escape", name)
					}
					units = append(units, uint16(value))
					i += 4
				}
				if i+2 >= len(text) || text[i+1] != '\\' || text[i+2] != 'u' {
					break
				}
				i += 2
			}
			out = append(out, apexStringFromUTF16Units(units)...)
		default:
			out = append(out, text[i])
		}
	}
	return string(out), nil
}

// getCharsHexUnit reads the four characters after a String.getChars unicode
// marker as one signed base-16 integer and returns the bytes consumed. A sign
// takes one of the four places, a negative value wraps to its code unit, and
// full-width decimal digits count as digits.
func getCharsHexUnit(text string) (uint16, int, bool) {
	value, size, negative := 0, 0, false
	for place := 0; place < 4; place++ {
		if size >= len(text) {
			return 0, 0, false
		}
		r, width := decodeApexRune(text[size:])
		size += width
		switch {
		case place == 0 && (r == '-' || r == '+'):
			negative = r == '-'
		case r >= '0' && r <= '9':
			value = value*16 + int(r-'0')
		case r >= 'a' && r <= 'f':
			value = value*16 + int(r-'a') + 10
		case r >= 'A' && r <= 'F':
			value = value*16 + int(r-'A') + 10
		case r >= '０' && r <= '９':
			value = value*16 + int(r-'０')
		default:
			return 0, 0, false
		}
	}
	if negative {
		value = -value
	}
	return uint16(value), size, true
}

func formatString(pattern string, args []Value, display func(Value) (string, error)) (string, error) {
	return formatStringWithQuoteMode(pattern, args, display, false)
}

// formatStringWithQuoteMode formats one String.format pattern. Below API
// 51.0 (legacyFormat, NATIVE api50_51_gates fmt_quotes rows at
// saved-class API 50.0: lone=[its {0}]) a single quote opens a quoted
// span that ends at the next quote or the end of the pattern, the quote
// characters drop, and braces inside the span stay literal — the
// java.text.MessageFormat convention the pre-51 method documented. From
// 51.0 (NATIVE rows at 51.0: lone=[it's X]) a quote is literal unless it
// immediately precedes a syntax brace; the paired-quote form and the
// no-quote control are identical at both versions.
func formatStringWithQuoteMode(pattern string, args []Value, display func(Value) (string, error), legacyFormat bool) (string, error) {
	var out strings.Builder
	inQuote := false
	displayCache := make(map[int]string, len(args))
	for i, arg := range args {
		text, err := display(arg)
		if err != nil {
			return "", err
		}
		displayCache[i] = text
	}
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\'':
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				out.WriteByte('\'')
				i++
				continue
			}
			if legacyFormat {
				inQuote = !inQuote
				continue
			}
			// A quote begins a literal span only before a syntax brace.
			// Apostrophes in ordinary text retain their literal spelling.
			if inQuote {
				inQuote = false
			} else if i+1 < len(pattern) && (pattern[i+1] == '{' || pattern[i+1] == '}') {
				inQuote = true
			} else {
				out.WriteByte('\'')
			}
		case '{':
			if inQuote {
				out.WriteByte(pattern[i])
				continue
			}
			end := strings.IndexByte(pattern[i+1:], '}')
			if end < 0 {
				if legacyFormat {
					return "", newExceptionError("System.StringException", "Unmatched braces in the pattern.")
				}
				// Native cs05 (surf_collections_strings): a StringException that
				// quotes the whole raw pattern; quotes, backslashes, newlines and non-ASCII are not escaped (fm01, fm02).
				return "", newExceptionError("System.StringException", "Unmatched '{' braces in message \""+pattern+"\"")
			}
			raw := pattern[i+1 : i+1+end]
			token := strings.TrimSpace(raw)
			if negative, err := strconv.Atoi(token); err == nil && negative < 0 && legacyFormat {
				// NATIVE API 50 spells the same failure with the raw token
				// g2p_vmcore/org.tsv:363 anonymous 50.0.
				if raw == token {
					return "", newExceptionError("System.StringException", "negative argument number: "+token)
				}
				return "", newExceptionError("System.StringException", "can't parse argument number: "+raw)
			} else if err == nil && negative < 0 {
				// NATIVE negative placeholder index g2p_vmcore/org.tsv:375 anonymous 62.0
				// reports the trimmed token's pattern offset, not the brace's.
				start := i + 1 + strings.Index(raw, token)
				return "", newExceptionError("System.StringException", fmt.Sprintf("Bad argument syntax: [at pattern index %d] \"%s}\"", start, token))
			}
			replacement, err := formatStringTokenCached(token, args, display, displayCache, legacyFormat)
			if err != nil {
				return "", err
			}
			out.WriteString(replacement)
			i += end + 1
		case '}':
			if inQuote {
				out.WriteByte(pattern[i])
				continue
			}
			return "", fmt.Errorf("String.format unmatched '}' in format pattern")
		default:
			out.WriteByte(pattern[i])
		}
	}
	return out.String(), nil
}

func formatStringTokenCached(token string, args []Value, display func(Value) (string, error), cache map[int]string, legacyFormat bool) (string, error) {
	if index, formatType, typed, err := formatStringTypedTokenParts(token); typed {
		if err != nil {
			return "", err
		}
		if index >= len(args) {
			return "{" + strconv.Itoa(index) + "}", nil
		}
		return formatStringTypedToken(formatType, args[index], legacyFormat)
	}
	index, ok, err := formatStringTokenIndex(token)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("String.format invalid argument index %q", token)
	}
	if index >= len(args) {
		return "{" + strconv.Itoa(index) + "}", nil
	}
	if cached, ok := cache[index]; ok {
		return cached, nil
	}
	replacement, err := display(args[index])
	if err != nil {
		return "", err
	}
	cache[index] = replacement
	return replacement, nil
}

func formatStringTokenIndex(token string) (int, bool, error) {
	if token == "" {
		return 0, false, fmt.Errorf("String.format empty argument index")
	}
	if strings.Contains(token, ",") {
		return 0, false, nil
	}
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 {
		return 0, false, nil
	}
	return index, true, nil
}

func formatStringTypedTokenParts(token string) (int, string, bool, error) {
	comma := strings.IndexByte(token, ',')
	if comma < 0 {
		return 0, "", false, nil
	}
	indexToken := strings.TrimSpace(token[:comma])
	if indexToken == "" {
		return 0, "", true, fmt.Errorf("String.format empty argument index")
	}
	index, err := strconv.Atoi(indexToken)
	if err != nil || index < 0 {
		return 0, "", true, fmt.Errorf("String.format invalid argument index %q", token)
	}
	formatToken := strings.TrimSpace(token[comma+1:])
	if styleComma := strings.IndexByte(formatToken, ','); styleComma >= 0 {
		formatToken = strings.TrimSpace(formatToken[:styleComma])
	}
	if formatToken == "" {
		return 0, "", true, newExceptionError("StringException", fmt.Sprintf("Bad argument syntax: [at pattern index %d] %q", comma, token+"}"))
	}
	switch strings.ToLower(formatToken) {
	case "number", "date", "time", "choice":
	default:
		return 0, "", true, newExceptionError("StringException", fmt.Sprintf("Unknown format type %q", formatToken))
	}
	return index, formatToken, true, nil
}

func formatStringTypedToken(formatType string, value Value, legacyFormat bool) (string, error) {
	switch strings.ToLower(formatType) {
	case "number":
		return "", newExceptionError("StringException", "Cannot format given Object as a Number")
	case "date", "time":
		if legacyFormat {
			return "", newExceptionError("StringException", "Cannot format given Object as a Date")
		}
		return "", newExceptionError("StringException", "Cannot format given Object (java.lang.String) as a Date")
	case "choice":
		return "", newExceptionError("StringException", fmt.Sprintf("'%s' is not a Number", value.String()))
	default:
		return "", newExceptionError("StringException", fmt.Sprintf("Unknown format type %q", formatType))
	}
}

func stringAbbreviate(text string, args []Value) (string, error) {
	if len(args) == 1 && args[0].Kind == ValueInt {
		return abbreviateApexString(text, 0, int(args[0].Int))
	}
	if len(args) == 2 && args[0].Kind == ValueInt && args[1].Kind == ValueInt {
		return abbreviateApexString(text, int(args[1].Int), int(args[0].Int))
	}
	return "", fmt.Errorf("String.abbreviate expects maxWidth or offset and maxWidth")
}

func abbreviateApexString(text string, offset, maxWidth int) (string, error) {
	if maxWidth < 4 {
		return "", newExceptionError("StringException", "Minimum abbreviation width is 4")
	}
	length := apexStringLength(text)
	if length <= maxWidth {
		return text, nil
	}
	if offset < 0 {
		offset = 0
	}
	if offset > length {
		offset = length
	}
	if length-offset < maxWidth-3 {
		offset = length - (maxWidth - 3)
	}
	if offset <= 4 {
		return apexSubstringUnits(text, 0, maxWidth-3) + "...", nil
	}
	if maxWidth < 7 {
		return "", newExceptionError("StringException", "Minimum abbreviation width with offset is 7")
	}
	if offset+maxWidth-3 < length {
		abbreviated, err := abbreviateApexString(apexSubstringUnits(text, offset, length), 0, maxWidth-3)
		if err != nil {
			return "", err
		}
		return "..." + abbreviated, nil
	}
	return "..." + apexSubstringUnits(text, length-(maxWidth-3), length), nil
}

func stringDifference(left, right string) string {
	leftRunes := []rune(left)
	rightRunes := []rune(right)
	limit := len(leftRunes)
	if len(rightRunes) < limit {
		limit = len(rightRunes)
	}
	for i := 0; i < limit; i++ {
		if leftRunes[i] != rightRunes[i] {
			return string(rightRunes[i:])
		}
	}
	return string(rightRunes[limit:])
}

func commonPrefix(texts []string) string {
	if len(texts) == 0 {
		return ""
	}
	prefix := []rune(texts[0])
	for _, text := range texts[1:] {
		runes := []rune(text)
		limit := len(prefix)
		if len(runes) < limit {
			limit = len(runes)
		}
		i := 0
		for i < limit && prefix[i] == runes[i] {
			i++
		}
		prefix = prefix[:i]
		if len(prefix) == 0 {
			break
		}
	}
	return string(prefix)
}

func stringLevenshteinDistance(name, left string, args []Value) (int, error) {
	if len(args) != 1 && len(args) != 2 {
		return 0, fmt.Errorf("%s expects target String and optional threshold", name)
	}
	if args[0].Kind == ValueNull {
		return 0, newExceptionError("NullPointerException", "Argument cannot be null.")
	}
	if args[0].Kind != ValueString {
		return 0, fmt.Errorf("%s expects target String", name)
	}
	if len(args) == 1 {
		return levenshteinDistance(left, args[0].Text), nil
	}
	if args[1].Kind != ValueInt {
		return 0, fmt.Errorf("%s expects Integer threshold", name)
	}
	threshold := int(args[1].Int)
	if threshold < 0 {
		return 0, newExceptionError("StringException", "Threshold must not be negative")
	}
	return levenshteinDistanceThreshold(left, args[0].Text, threshold), nil
}

func levenshteinDistance(left, right string) int {
	return levenshteinDistanceThreshold(left, right, -1)
}

func levenshteinDistanceThreshold(left, right string, threshold int) int {
	a := apexStringUTF16Units(left)
	b := apexStringUTF16Units(right)
	if threshold >= 0 && absInt(len(a)-len(b)) > threshold {
		return -1
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr := make([]int, len(b)+1)
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			curr[j] = minInt(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = curr
	}
	distance := prev[len(b)]
	if threshold >= 0 && distance > threshold {
		return -1
	}
	return distance
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func minInt(values ...int) int {
	best := values[0]
	for _, value := range values[1:] {
		if value < best {
			best = value
		}
	}
	return best
}

func splitByCharacterType(text string, camelCase bool) []string {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	parts := []string{}
	start := 0
	lastType := characterType(runes[0])
	for i := 1; i < len(runes); i++ {
		currentType := characterType(runes[i])
		if currentType == lastType {
			continue
		}
		if camelCase && lastType == stringCharUpper && currentType == stringCharLower {
			if i-start > 1 {
				parts = append(parts, string(runes[start:i-1]))
				start = i - 1
			}
		} else {
			parts = append(parts, string(runes[start:i]))
			start = i
		}
		lastType = currentType
	}
	parts = append(parts, string(runes[start:]))
	return parts
}

type stringCharType int

const (
	stringCharUpper stringCharType = iota
	stringCharLower
	stringCharDigit
	stringCharSpace
	stringCharControl
	stringCharDashPunctuation
	stringCharOtherPunctuation
	stringCharOther
)

func characterType(r rune) stringCharType {
	switch {
	case unicode.IsUpper(r):
		return stringCharUpper
	case unicode.IsLower(r):
		return stringCharLower
	case unicode.IsDigit(r):
		return stringCharDigit
	case unicode.IsControl(r):
		return stringCharControl
	case unicode.IsSpace(r):
		return stringCharSpace
	case unicode.Is(unicode.Pd, r):
		return stringCharDashPunctuation
	case unicode.Is(unicode.Po, r):
		return stringCharOtherPunctuation
	default:
		return stringCharOther
	}
}

func transformFirstRune(text string, transform func(string) string) string {
	if text == "" || isLoneSurrogateAt(text, 0) {
		return text
	}
	runes := []rune(text)
	first := transform(string(runes[0]))
	return first + string(runes[1:])
}

func stringPad(text string, args []Value, left bool) (Value, bool, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, true, fmt.Errorf("String pad expects length and optional pad String")
	}
	if args[0].Kind != ValueInt {
		return Null, true, fmt.Errorf("String pad expects Integer length")
	}
	pad := " "
	if len(args) == 2 {
		if args[1].Kind != ValueString {
			return Null, true, fmt.Errorf("String pad expects String pad")
		}
		if args[1].Text != "" {
			pad = args[1].Text
		}
	}
	width := int(args[0].Int)
	current := len([]rune(text))
	if width <= current {
		return String(text), true, nil
	}
	padding := repeatRunes(pad, width-current)
	if left {
		return String(padding + text), true, nil
	}
	return String(text + padding), true, nil
}

func stringCenter(text string, args []Value) (Value, bool, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, true, fmt.Errorf("String.center expects size and optional pad String")
	}
	if args[0].Kind != ValueInt {
		return Null, true, fmt.Errorf("String.center expects Integer size")
	}
	pad := " "
	if len(args) == 2 {
		if args[1].Kind != ValueString {
			return Null, true, fmt.Errorf("String.center expects String pad")
		}
		if args[1].Text != "" {
			pad = args[1].Text
		}
	}
	width := int(args[0].Int)
	current := len([]rune(text))
	if width <= current {
		return String(text), true, nil
	}
	total := width - current
	left := total / 2
	right := total - left
	return String(repeatRunes(pad, left) + text + repeatRunes(pad, right)), true, nil
}

func repeatRunes(pattern string, count int) string {
	if count <= 0 {
		return ""
	}
	runes := []rune(pattern)
	if len(runes) == 0 {
		runes = []rune(" ")
	}
	var out []rune
	for len(out) < count {
		remaining := count - len(out)
		if remaining >= len(runes) {
			out = append(out, runes...)
			continue
		}
		out = append(out, runes[:remaining]...)
	}
	return string(out)
}

func substring(text string, args []Value) (Value, bool, error) {
	return substringWithASCII(text, args, false)
}

func substringWithASCII(text string, args []Value, ascii bool) (Value, bool, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, true, fmt.Errorf("String.substring expects 1 or 2 arguments")
	}
	if args[0].Kind != ValueInt || (len(args) == 2 && args[1].Kind != ValueInt) {
		return Null, true, fmt.Errorf("String.substring expects integer indexes")
	}
	start := int(args[0].Int)
	length := len(text)
	if !ascii {
		length = apexStringLength(text)
	}
	end := length
	if len(args) == 2 {
		end = int(args[1].Int)
	}
	if start >= 0 && end >= start && end <= len(text) && (ascii || asciiPrefixLen(text, end) == end) {
		return String(text[start:end]), true, nil
	}
	if start < 0 || start > length {
		return Null, true, newExceptionError("StringException", fmt.Sprintf("Starting position out of bounds: %d", start))
	}
	if end < 0 || end > length {
		return Null, true, newExceptionError("StringException", fmt.Sprintf("Ending position out of bounds: %d", end))
	}
	if start > end {
		return Null, true, newExceptionError("StringException", fmt.Sprintf("Ending position out of bounds: %d", end))
	}
	return String(apexSubstringUnits(text, start, end)), true, nil
}

func asciiPrefixLen(text string, limit int) int {
	if limit > len(text) {
		limit = len(text)
	}
	for i := 0; i < limit; i++ {
		if text[i] >= utf8.RuneSelf {
			return i
		}
	}
	return limit
}

func callObjectMember(receiver Value, method string, args []Value) (Value, bool, error) {
	method = canonicalObjectMemberMethod(method)
	switch method {
	case "toString":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Object.toString expects 0 arguments")
		}
		if receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap {
			// Crash guard only, native behavior uncaptured: see collection_display_guard.go.
			if collectionDisplayRecurses(receiver) {
				return Null, true, recursiveCollectionDisplayError()
			}
			return String(apexCollectionString(receiver)), true, nil
		}
		return String(receiver.String()), true, nil
	case "equals":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Object.equals expects 1 argument")
		}
		if equal, handled := datetimeMethodEquals(receiver, args[0]); handled {
			return Bool(equal), true, nil
		}
		if equal, handled := signedDoubleZeroEqual(receiver, args[0]); handled {
			return Bool(equal), true, nil
		}
		return Bool(receiver.Equal(args[0])), true, nil
	case "hashCode":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Object.hashCode expects 0 arguments")
		}
		if receiver.Kind == ValueDecimal {
			// Decimal.hashCode() is Double.hashCode of the value (cs13): 1.5 and
			// 1.50 agree, 0.00 is 0.
			bits := math.Float64bits(receiver.Decimal)
			return Int(int64(int32(bits ^ bits>>32))), true, nil
		}
		return Int(int64(valueHashCode(receiver))), true, nil
	case "clone":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Object.clone expects 0 arguments")
		}
		if receiver.Kind == ValueObject && strings.EqualFold(receiver.Type, "AccessLevel") {
			return accessLevelClone(receiver), true, nil
		}
		if receiver.Kind == ValueObject && receiver.classInstance {
			// Owned API 62/66/67 user-class rows: clone creates a new root
			// while retaining member references, including cycles to the source.
			cloned := receiver
			cloned.Ref = newValueRef()
			cloned.Fields = make(map[string]Value, len(receiver.Fields))
			for name, field := range receiver.Fields {
				cloned.Fields[name] = field
			}
			return cloned, true, nil
		}
		return cloneValue(receiver), true, nil
	default:
		return Null, false, nil
	}
}

func canonicalObjectMemberMethod(method string) string {
	for _, name := range []string{"toString", "equals", "hashCode", "clone"} {
		if strings.EqualFold(method, name) {
			return name
		}
	}
	return method
}

func javaStringHashCode(text string) int32 {
	if mayHoldLoneSurrogate(text) {
		return javaStringHashCodeExact(text)
	}
	var hash int32
	for _, r := range text {
		if r <= 0xffff {
			hash = 31*hash + int32(r)
			continue
		}
		hi, lo := utf16.EncodeRune(r)
		hash = 31*hash + int32(hi)
		hash = 31*hash + int32(lo)
	}
	return hash
}

// javaStringHashCodeExact folds the UTF-16 units of text that may hold an
// encoded lone surrogate, which counts as one unit.
func javaStringHashCodeExact(text string) int32 {
	var hash int32
	for _, unit := range apexStringUTF16Units(text) {
		hash = 31*hash + int32(unit)
	}
	return hash
}

func valueHashCode(value Value) int32 {
	return valueHashCodeEnv(hashEnv{}, value)
}

func valueHashCodeEnv(env hashEnv, value Value) int32 {
	value = value.currentMapKeySet()
	// An Id hashes its 18-character text, whether it was written as 15 or 18.
	if text, ok := typedIDValueText(value); ok {
		return idTextHashCode(displayIDText(text))
	}
	switch value.Kind {
	case ValueNull:
		return 0
	case ValueInt:
		// An Integer hashes as itself; a Long folds its two halves (cs19).
		if !strings.EqualFold(value.Type, "Long") && value.Int >= math.MinInt32 && value.Int <= math.MaxInt32 {
			return int32(value.Int)
		}
		return int32(value.Int ^ (value.Int >> 32))
	case ValueDecimal:
		// A Double hashes as Java Double.hashCode, which keeps +0.0 and -0.0
		// apart (signed_double_zero_operations c02-c04). Only a real Decimal
		// takes the BigDecimal path below.
		if isFloatBackedDecimal(value) {
			bits := math.Float64bits(value.Decimal)
			return int32(bits ^ bits>>32)
		}
		// Native hs rows (surf_collections_strings cs13-cs14): a Decimal inside a
		// List, Set or SObject field hashes as java.math.BigDecimal, so 1.5 and
		// 1.50 differ.
		return javaBigDecimalHashCode(value)
	case ValueBool:
		if value.Bool {
			return 1231
		}
		return 1237
	case ValueString:
		return javaStringHashCode(value.Text)
	case ValueList:
		hash := int32(1)
		for _, item := range value.List {
			hash = 31*hash + valueHashCodeEnv(env, item)
		}
		return hash
	case ValueSet:
		parts := make([]int, 0, len(value.Set))
		for _, item := range value.Set {
			parts = append(parts, int(valueHashCodeEnv(env, item)))
		}
		sort.Ints(parts)
		hash := int32(1)
		for _, part := range parts {
			hash += int32(part)
		}
		return hash
	case ValueMap:
		keys := make([]string, 0, len(value.Map))
		for key := range value.Map {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		hash := int32(1)
		for _, key := range keys {
			hash += valueHashCodeEnv(env, mapStoredKey(value, key)) ^ valueHashCodeEnv(env, value.Map[key])
		}
		return hash
	case ValueObject:
		if sObjectValueType(value.Type) {
			return sObjectHashCodeEnv(env, value, make(map[uint64]bool))
		}
		// Equal SObjectType and SObjectField tokens share a hash (org capture
		// schema_token_hash); equality ignores case, so the hash does too.
		if strings.EqualFold(value.Type, "Schema.SObjectType") {
			if objectName, ok := value.Fields["object"]; ok && objectName.Kind == ValueString {
				return javaStringHashCode("schema.sobjecttype:" + strings.ToLower(objectName.Text))
			}
		}
		if strings.EqualFold(value.Type, "Schema.SObjectField") {
			objectName, objectOK := value.Fields["object"]
			fieldName, fieldOK := value.Fields["field"]
			if objectOK && fieldOK && objectName.Kind == ValueString && fieldName.Kind == ValueString {
				return javaStringHashCode("schema.sobjectfield:" + strings.ToLower(objectName.Text) + "." + strings.ToLower(fieldName.Text))
			}
		}
		if isDescribeSObjectResultType(value.Type) {
			if sObjectType, ok := value.Fields["sObjectType"]; ok && sObjectType.Kind == ValueObject && strings.EqualFold(sObjectType.Type, "Schema.SObjectType") {
				if objectName, ok := sObjectType.Fields["object"]; ok && objectName.Kind == ValueString {
					return javaStringHashCode(strings.ToLower(sObjectType.Type) + ":" + schemaTokenObjectKey(objectName.Text))
				}
			}
		}
		if isDescribeFieldResultType(value.Type) {
			objectName, objectOK := value.Fields["sObjectName"]
			fieldName, fieldOK := value.Fields["name"]
			if objectOK && fieldOK && objectName.Kind == ValueString && fieldName.Kind == ValueString {
				return javaStringHashCode("schema.describefieldresult:" + strings.ToLower(objectName.Text) + "." + strings.ToLower(fieldName.Text))
			}
		}
		if value.Type == "Type" {
			if typeName := typeValueIdentityName(value); typeName != "" {
				// Type equality is case-insensitive, so equal tokens must share the
				// same hash even when their source spellings differ.
				return javaStringHashCode(canonicalTypeValueIdentity(typeName))
			}
		}
		if hash, ok := platformTemporalHashCode(env, value); ok {
			return hash
		}
		if platformScalarObject(value.Type) {
			if text, ok := platformScalarValue(value); ok {
				return javaStringHashCode(value.Type + ":" + text)
			}
		}
		// Alias snapshots retain Apex identity while copying the backing map.
		// Default object hashes must follow that identity, just like equals.
		if value.Ref != 0 {
			return int32(value.Ref ^ (value.Ref >> 32))
		}
		return javaStringHashCode(fmt.Sprintf("%p", value.Fields))
	default:
		return javaStringHashCode(value.String())
	}
}

func idTextHashCode(text string) int32 {
	if canonicalLegacyUnicodeID(text) {
		text = strings.ToUpper(text)
	}
	return javaStringHashCode(text)
}

func platformScalarValue(value Value) (string, bool) {
	raw, ok := value.Fields["value"]
	if !ok || raw.Kind != ValueString {
		return "", false
	}
	return raw.Text, true
}

func (vm *VM) callIdMember(receiver Value, method string, args []Value) (Value, bool, error) {
	idText, ok := idValueText(receiver)
	if !ok {
		return Null, false, nil
	}
	switch strings.ToLower(method) {
	case "equals":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Bool(false), true, nil
		}
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Id.equals expects 1 argument")
		}
		other, ok := idValueText(args[0])
		if !ok {
			return Bool(false), true, nil
		}
		if _, typed := typedIDValueText(args[0]); (!typed || !canonicalLegacyUnicodeID(other)) && validateApexID(other) != nil {
			return Null, true, newExceptionError("System.StringException", "Invalid id: "+other)
		}
		return Bool(apexIDTextEqual(idText, other)), true, nil
	case "tostring":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Id.toString expects 0 arguments")
		}
		return String(displayIDText(idText)), true, nil
	case "hashcode":
		// Native cs15: an Id hashes its 18-character text.
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Id.hashCode expects 0 arguments")
		}
		if len(idText) == 15 && validateApexIDShape(idText) == nil {
			return Int(int64(javaStringHashCode(apexIDTo18(idText)))), true, nil
		}
		return Int(int64(idTextHashCode(idText))), true, nil
	case "to15":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Id.to15 expects 0 arguments")
		}
		// Apex accepts shape-valid opaque IDs supplied by mocks and API
		// responses. to15 only removes the optional checksum suffix; it does
		// not validate that suffix.
		if canonicalLegacyUnicodeID(idText) {
			return String(apexSubstringUnits(idText, 0, 15)), true, nil
		}
		if err := validateApexIDShape(idText); err != nil {
			return Null, true, err
		}
		if len(idText) == 15 {
			return String(idText), true, nil
		}
		return String(idText[:15]), true, nil
	case "getsobjecttype":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Id.getSObjectType expects 0 arguments")
		}
		if err := validateApexIDShape(idText); err != nil {
			return Null, true, err
		}
		// An opaque Id may be valid without identifying an available object.
		objectName, ok := vm.sObjectNameForID(idText)
		if !ok {
			return Null, true, newExceptionError("System.SObjectException", "Cannot locate Apex Type for ID: "+displayIDText(idText))
		}
		if strings.EqualFold(objectName, "CaseComment") {
			if _, stored := vm.findOrgRecord(objectName, storage.ID(idText)); !stored {
				return Null, true, newExceptionError("System.SObjectException", "Cannot locate Apex Type for ID: "+displayIDText(idText))
			}
		}
		token := Object("Schema.SObjectType")
		token.Fields["object"] = String(objectName)
		return token, true, nil
	default:
		return Null, false, nil
	}
}

func idValueText(value Value) (string, bool) {
	if value.Kind == ValueString {
		return value.Text, true
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		return platformScalarObjectText(value)
	}
	return "", false
}

func typedIDValueText(value Value) (string, bool) {
	if value.Kind == ValueString && strings.EqualFold(value.Type, "Id") {
		return value.Text, true
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		return platformScalarObjectText(value)
	}
	return "", false
}

func displayIDText(text string) string {
	if len(text) == 15 {
		return apexIDTo18(text)
	}
	return text
}

func idMemberReceiver(value Value, method string) bool {
	switch strings.ToLower(method) {
	case "equals", "to15", "getsobjecttype", "hashcode":
	default:
		return false
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		return true
	}
	return value.Kind == ValueString && strings.EqualFold(value.Type, "Id")
}

func validateApexID(text string) error {
	if err := validateApexIDConversionShape(text); err != nil {
		return err
	}
	if len(text) == 18 && apexIDTo18(text[:15]) != text {
		return fmt.Errorf("System.StringException: Invalid id: %s", text)
	}
	return nil
}

func validateApexIDShape(text string) error {
	if err := validateApexIDLength(text); err != nil {
		return err
	}
	for i := range len(text) {
		if !apexIDAlphanumeric(text[i]) {
			return fmt.Errorf("System.StringException: Invalid id: %s", text)
		}
	}
	return nil
}

func validateApexIDLength(text string) error {
	// The all-zero 15 character form is the null Id and never converts, while
	// the 18 character zero string does (org capture id_literal_validity).
	if len(text) != 15 && len(text) != 18 || text == "000000000000000" {
		return fmt.Errorf("System.StringException: Invalid id: %s", text)
	}
	return nil
}

func apexIDAlphanumeric(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9'
}

// validateApexIDConversionShape adds the String to Id conversion rules of org
// capture id_letter_strings (3000 random strings at 62.0 and 67.0): the first
// character is never an upper case letter, and the fifth and seventh
// characters are never both non-zero. Id literals in queries and DML keep the
// plain shape check.
func validateApexIDConversionShape(text string) error {
	if err := validateApexIDShape(text); err != nil {
		return err
	}
	return validateApexIDConversionPrefix(text, true)
}

func validateLegacyApexIDConversionShape(text, api string) error {
	if err := validateApexIDLength(text); err != nil {
		return err
	}
	// Keep byte-based conversion for legacy non-ASCII input.
	ascii := isASCIIString(text)
	if apexversion.AtLeast(api, 50) || ascii && apexversion.AtLeast(api, 49) {
		return validateApexIDConversionPrefix(text, ascii || apexIDAlphanumeric(text[4]))
	}
	return nil
}

// A nonempty result is the canonical Id. Inputs outside the Unicode prefix
// segment in ledger 579 keep the existing legacy conversion.
func legacyUnicodeID(text string) (string, error) {
	if len(text) > 3*18 || isASCIIString(text) {
		return "", nil
	}
	units := apexStringUTF16Units(text)
	for i, unit := range units {
		if unit > 127 && (i < 4 || i > 6) {
			return "", nil
		}
	}
	if (len(units) == 15 || len(units) == 18) && !invalidApexIDPrefix(units[0], units[4], units[6], true) {
		suffix := apexIDChecksum(units)
		if len(units) == 15 {
			return text + suffix, nil
		}
		if strings.HasSuffix(text, suffix) {
			return text, nil
		}
	}
	return "", fmt.Errorf("System.StringException: Invalid id: %s", text)
}

func canonicalLegacyUnicodeID(text string) bool {
	if len(text) <= 18 {
		return false
	}
	canonical, _ := legacyUnicodeID(text)
	return canonical == text
}

func invalidApexIDPrefix[T byte | uint16](first, fifth, seventh T, checkFifth bool) bool {
	return first >= 'A' && first <= 'Z' || checkFifth && fifth != '0' && seventh != '0'
}

func validateApexIDConversionPrefix(text string, checkFifth bool) error {
	if invalidApexIDPrefix(text[0], text[4], text[6], checkFifth) {
		return fmt.Errorf("System.StringException: Invalid id: %s", text)
	}
	return nil
}

func apexIDTo18(text string) string {
	return text[:15] + apexIDChecksum([]byte(text[:15]))
}

// The three checksum groups correspond to the first fifteen Apex
// characters, including any non-ASCII units accepted before API 54.
func apexIDChecksum[T byte | uint16](units []T) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	var suffix [3]byte
	for chunk := range suffix {
		mask := 0
		for bit := range 5 {
			ch := units[chunk*5+bit]
			if ch >= 'A' && ch <= 'Z' {
				mask |= 1 << bit
			}
		}
		suffix[chunk] = alphabet[mask]
	}
	return string(suffix[:])
}

// idStatic implements Id.valueOf. From API 54 native requires alphanumeric
// characters and a matching suffix (org capture id_literal_validity, API 51 to
// 67). The earlier API 50–53 captures also validate the ID prefix.
func (vm *VM) idStatic(callee string, args []Value) (Value, error) {
	if callee != "Id.valueOf" {
		return Null, unsupportedCallError(callee)
	}
	if len(args) != 1 && len(args) != 2 {
		return Null, fmt.Errorf("Id.valueOf expects String[, Boolean]")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	idText := ""
	if args[0].Kind == ValueString {
		idText = args[0].Text
	} else if typedID, ok := typedIDValueText(args[0]); ok {
		idText = typedID
	} else {
		return Null, newExceptionError("System.StringException", "Invalid id: "+args[0].String())
	}
	if len(args) == 2 {
		if args[1].Kind != ValueBool {
			return Null, newExceptionError("System.StringException", "Invalid id: "+idText)
		}
		if args[1].Bool {
			if idText == "" {
				return platformScalar("Id", ""), nil
			}
			if len([]rune(idText)) == 15 && validateApexIDShape(idText) != nil {
				return Null, newExceptionError("System.StringException", "Unable to restore casing for 15 character ids")
			}
			restored, err := restoreApexIDCasing(idText)
			if err != nil {
				return Null, newExceptionError("System.StringException", "Invalid id: "+idText)
			}
			return platformScalar("Id", restored), nil
		}
	}
	if apexversion.Before(vm.currentMethod.APIVersion, 54) {
		converted, err := vm.convertIDText(idText)
		if err != nil {
			return Null, newExceptionError("System.StringException", "Invalid id: "+idText)
		}
		return platformScalar("Id", displayIDText(converted)), nil
	}
	if err := validateApexID(idText); err != nil {
		return Null, newExceptionError("System.StringException", "Invalid id: "+idText)
	}
	return platformScalar("Id", idText), nil
}

func restoreApexIDCasing(text string) (string, error) {
	if err := validateApexIDShape(text); err != nil {
		return "", err
	}
	if len(text) != 18 {
		return text, nil
	}
	checksum := strings.ToUpper(text[15:])
	out := []byte(strings.ToLower(text[:15]))
	for chunk := 0; chunk < 3; chunk++ {
		mask, ok := apexIDChecksumMask(checksum[chunk])
		if !ok {
			return "", fmt.Errorf("System.StringException: Invalid id: %s", text)
		}
		for bit := 0; bit < 5; bit++ {
			idx := chunk*5 + bit
			if mask&(1<<bit) != 0 && out[idx] >= 'a' && out[idx] <= 'z' {
				out[idx] -= 'a' - 'A'
			}
		}
	}
	return apexIDTo18(string(out)), nil
}

func apexIDChecksumMask(ch byte) (int, bool) {
	switch {
	case ch >= 'A' && ch <= 'Z':
		return int(ch - 'A'), true
	case ch >= '0' && ch <= '5':
		return int(ch-'0') + 26, true
	default:
		return 0, false
	}
}

// Observed Apex accepts Unicode decimal digits and an all-zero fractional
// suffix, but rejects whitespace, nonintegral fractions and exponent notation.
func parseApexIntegralText(text string, bits int) (int64, error) {
	var out strings.Builder
	for _, r := range text {
		if r > 127 && unicode.IsDigit(r) {
			for _, digitRange := range unicode.Digit.R16 {
				if uint32(r) >= uint32(digitRange.Lo) && uint32(r) <= uint32(digitRange.Hi) && (uint32(r)-uint32(digitRange.Lo))%uint32(digitRange.Stride) == 0 {
					r = '0' + rune(((uint32(r)-uint32(digitRange.Lo))/uint32(digitRange.Stride))%10)
					break
				}
			}
			if r > 127 {
				for _, digitRange := range unicode.Digit.R32 {
					if uint32(r) >= digitRange.Lo && uint32(r) <= digitRange.Hi && (uint32(r)-digitRange.Lo)%digitRange.Stride == 0 {
						r = '0' + rune(((uint32(r)-digitRange.Lo)/digitRange.Stride)%10)
						break
					}
				}
			}
		}
		out.WriteRune(r)
	}
	integer := out.String()
	if whole, fraction, ok := strings.Cut(integer, "."); ok {
		if strings.Trim(fraction, "0") != "" {
			return 0, fmt.Errorf("nonintegral fraction")
		}
		integer = whole
	}
	return strconv.ParseInt(integer, 10, bits)
}

// decimalValueOfText parses Decimal.valueOf(String). Native keeps at most 33
// significant digits (the same precision as division) and may exceed the
// Double range, so wide values are held as exact text with a clamped float.
func decimalValueOfText(text string) (Value, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Null, fmt.Errorf("decimal value cannot be empty")
	}
	// Only decimal digits, a sign, a point and an exponent are decimal lexemes;
	// big.Rat would also accept hexadecimal and underscore forms.
	for _, r := range text {
		if !(r >= '0' && r <= '9') && r != '+' && r != '-' && r != '.' && r != 'e' && r != 'E' {
			return Null, fmt.Errorf("invalid decimal %q", text)
		}
	}
	canonical, err := canonicalDecimalText(text)
	if err != nil {
		return Null, err
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil {
		var numErr *strconv.NumError
		// Only plain digit lexemes may exceed the Double range (native a7Magnitude);
		// the exponent form stays rejected, as before.
		if !errors.As(err, &numErr) || numErr.Err != strconv.ErrRange || strings.ContainsAny(text, "eE") {
			return Null, err
		}
		// ParseFloat returns the signed infinity on overflow; keep the text exact.
		parsed = math.MaxFloat64 * float64(1-2*b2i(strings.HasPrefix(text, "-")))
	}
	value := Value{Kind: ValueDecimal, Decimal: parsed, Text: canonical}
	if decimalPrecision(value) <= 33 {
		return value, nil
	}
	rat, ok := valueDecimalRat(value)
	if !ok {
		return value, nil
	}
	out, ok := decimalRound33Wide(rat, true)
	if !ok {
		return Null, fmt.Errorf("Decimal.valueOf value cannot be represented")
	}
	if math.IsInf(out.Decimal, 0) {
		out.Decimal = parsed
	}
	return out, nil
}

func b2i(value bool) int {
	if value {
		return 1
	}
	return 0
}

// apexToLowerCase lowers text like Java String.toLowerCase, including the
// context-sensitive GREEK CAPITAL SIGMA rule: it lowers to the final form
// (U+03C2) when a cased letter precedes it and none follows.
func apexToLowerCase(text string) string {
	if !strings.ContainsRune(text, 'Σ') {
		return mapApexStringSegments(text, strings.ToLower)
	}
	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		if r != 'Σ' {
			b.WriteString(strings.ToLower(string(r)))
			continue
		}
		if sigmaPrecededByCased(runes, i) && !sigmaFollowedByCased(runes, i) {
			b.WriteRune('ς')
		} else {
			b.WriteRune('σ')
		}
	}
	return b.String()
}

func sigmaCased(r rune) bool { return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) }

func sigmaCaseIgnorable(r rune) bool {
	switch r {
	case '\'', '.', ':', '^', '`', 0xA8, 0xAD, 0xAF, 0xB4, 0xB7, 0xB8, 0x2018, 0x2019, 0x2024, 0x2027:
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}

func sigmaPrecededByCased(runes []rune, at int) bool {
	for i := at - 1; i >= 0; i-- {
		if sigmaCaseIgnorable(runes[i]) {
			continue
		}
		return sigmaCased(runes[i])
	}
	return false
}

func sigmaFollowedByCased(runes []rune, at int) bool {
	for i := at + 1; i < len(runes); i++ {
		if sigmaCaseIgnorable(runes[i]) {
			continue
		}
		return sigmaCased(runes[i])
	}
	return false
}

// platformTemporalHashCode follows the native Date, Datetime and Time rows
// (surf_collections_strings cs19, cs22-cs32): a Date hashes as Long.hashCode of
// its UTC milliseconds, a Datetime as that hash XOR a calendar term, and a Time
// as its milliseconds of day.
//
// The calendar term is partly FITTED, not derived: a fitted base plus the
// Calendar week term of the user's locale (see hashEnv.calendarTerm). It matches
// 13 distinct instants, a nonzero millisecond, three time zones and 15 locales
// at APIs 62.0 and 67.0. KNOWN GAP: locales without a region, and regions
// outside the captured set, are unverified.
func platformTemporalHashCode(env hashEnv, value Value) (int32, bool) {
	if value.Kind != ValueObject || value.classInstance || value.projectClass {
		return 0, false
	}
	long := func(millis int64) int32 { return int32(millis ^ (millis >> 32)) }
	switch {
	case strings.EqualFold(value.Type, "Date"):
		if days, ok := datePreGregorian(value); ok {
			// The hash is Long.hashCode of the real instant of a Julian civil date.
			return long(days * 86400000), true
		}
		date, err := platformDateInstant(value)
		if err != nil {
			return 0, false
		}
		return long(date.UnixMilli()), true
	case strings.EqualFold(value.Type, "Datetime"):
		instant, err := parsePlatformDatetime(value)
		if err != nil {
			return 0, false
		}
		if value.datetimeWeekTerm != 0 {
			return long(instant.UnixMilli()) ^ calendarHashBase ^ int32(value.datetimeWeekTerm), true
		}
		return long(instant.UnixMilli()) ^ env.calendarTerm(), true
	case strings.EqualFold(value.Type, "Time"):
		clock, err := parsePlatformTime(value)
		if err != nil {
			return 0, false
		}
		return int32(clock.Milliseconds()), true
	}
	return 0, false
}
