package dwgo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

const (
	projectStringsModule = "dw::core::Strings"
	projectRuntimeModule = "dw::Runtime"
)

var projectBuiltinModules = []string{projectStringsModule, projectRuntimeModule, urlModule, cryptoModule, datesModule, periodsModule, timerModule, numbersModule, mathModule, typesModule, coercionsModule, mimeModule, multipartModule, treeModule, diffModule}

var projectBuiltinRegistry = map[string]map[string]builtinSpec{
	projectStringsModule: {
		"appendIfMissing":  {2, 2, stringAffix("appendIfMissing", false)},
		"isNumeric":        {1, 1, projectIsNumeric},
		"prependIfMissing": {2, 2, stringAffix("prependIfMissing", true)},
		"pluralize":        {1, 1, projectStringTransform("pluralize", pluralizeEnglish)},
		"substringBefore":  {2, 2, projectSubstring("substringBefore", false)},
		"substringAfter":   {2, 2, projectSubstring("substringAfter", true)},
		"reverse":          {1, 1, projectStringTransform("reverse", projectReverse)},
		"capitalize":       {1, 1, projectStringTransform("capitalize", projectCapitalize)},
		"camelize":         {1, 1, projectStringTransform("camelize", projectCamelize)},
		"dasherize":        {1, 1, projectStringTransform("dasherize", projectDasherize)},
	},
	projectRuntimeModule: {
		"fail":   {0, 1, projectFail},
		"try":    {1, 1, projectTry},
		"orElse": {2, 2, projectOrElse},
	},
}

func projectBuiltin(module, name string) (value, bool) {
	spec, ok := projectBuiltinRegistry[module][name]
	if !ok {
		return value{}, false
	}
	fn := value{kind: "function", call: func(args []value) (value, error) {
		if len(args) < spec.min || len(args) > spec.max {
			if spec.min == spec.max {
				return value{}, fmt.Errorf("%s expects %d arguments, got %d", name, spec.min, len(args))
			}
			return value{}, fmt.Errorf("%s expects %d to %d arguments, got %d", name, spec.min, spec.max, len(args))
		}
		return spec.call(evalKeysAsStrings(args))
	}}
	if spec.min == spec.max {
		fn.class = strconv.Itoa(spec.min)
	}
	return fn, true
}

func projectIsNumeric(args []value) (value, error) {
	arg := args[0]
	if arg.kind == "null" {
		return evalBool(false), nil
	}
	if arg.kind != "string" {
		return value{}, fmt.Errorf("isNumeric expects a String or Null")
	}
	for _, r := range arg.text {
		if !unicode.IsDigit(r) {
			return evalBool(false), nil
		}
	}
	return evalBool(arg.text != ""), nil
}

func projectSubstring(name string, after bool) func([]value) (value, error) {
	return func(args []value) (value, error) {
		text, separator := args[0], args[1]
		if separator.kind != "string" || (text.kind != "string" && text.kind != "null") {
			return value{}, fmt.Errorf("%s expects a String or Null and a String separator", name)
		}
		if text.kind == "null" {
			return text, nil
		}
		before, rest, found := strings.Cut(text.text, separator.text)
		if !found {
			return evalText(""), nil
		}
		if after {
			return evalText(rest), nil
		}
		return evalText(before), nil
	}
}

func projectReverse(text string) (string, error) {
	var output strings.Builder
	output.Grow(len(text))
	for len(text) != 0 {
		_, size := utf8.DecodeLastRuneInString(text)
		end := len(text) - size
		output.WriteString(text[end:])
		text = text[:end]
	}
	return output.String(), nil
}

func projectStringTransform(name string, transform func(string) (string, error)) func([]value) (value, error) {
	return func(args []value) (value, error) {
		arg := args[0]
		switch arg.kind {
		case "null":
			return arg, nil
		case "string":
			if len(arg.text) > evalMaxBytes {
				return value{}, evalOutputLimit()
			}
			result, err := transform(arg.text)
			if err != nil {
				return value{}, err
			}
			return evalText(result), nil
		default:
			return value{}, fmt.Errorf("%s expects a String", name)
		}
	}
}

func projectWriteRune(output *strings.Builder, char rune) error {
	if utf8.RuneLen(char) > evalMaxBytes-output.Len() {
		return evalOutputLimit()
	}
	output.WriteRune(char)
	return nil
}

func projectCamelBoundary(text string, index int, prev, current rune) bool {
	if !unicode.IsUpper(current) {
		return false
	}
	if unicode.IsLower(prev) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[index+utf8.RuneLen(current):])
	return unicode.IsUpper(prev) && unicode.IsLower(next)
}

func projectCapitalize(text string) (string, error) {
	var output strings.Builder
	var prev rune
	for index, current := range text {
		char := current
		switch {
		case current == '_':
			char = ' '
		case !unicode.IsLetter(current):
		case projectCamelBoundary(text, index, prev, current):
			if err := projectWriteRune(&output, ' '); err != nil {
				return "", err
			}
			char = unicode.ToUpper(current)
		case !unicode.IsLetter(prev):
			char = unicode.ToUpper(current)
		default:
			char = unicode.ToLower(current)
		}
		if err := projectWriteRune(&output, char); err != nil {
			return "", err
		}
		prev = current
	}
	return output.String(), nil
}

func projectCamelize(text string) (string, error) {
	var output strings.Builder
	afterUnderscore := false
	for _, char := range text {
		if char == '_' {
			afterUnderscore = true
			continue
		}
		if output.Len() == 0 {
			char = unicode.ToLower(char)
		} else if afterUnderscore {
			char = unicode.ToUpper(char)
		}
		if err := projectWriteRune(&output, char); err != nil {
			return "", err
		}
		afterUnderscore = false
	}
	return output.String(), nil
}

func projectDasherize(text string) (string, error) {
	var prev rune
	for index, current := range text {
		if current == '_' || unicode.IsSpace(current) || projectCamelBoundary(text, index, prev, current) {
			return projectDashWords(text)
		}
		prev = current
	}
	return text, nil
}

func projectDashWords(text string) (string, error) {
	var output strings.Builder
	var prev rune
	for index, current := range text {
		char := unicode.ToLower(current)
		if current == '_' || unicode.IsSpace(current) {
			char = '-'
		} else if projectCamelBoundary(text, index, prev, current) {
			if err := projectWriteRune(&output, '-'); err != nil {
				return "", err
			}
		}
		if err := projectWriteRune(&output, char); err != nil {
			return "", err
		}
		prev = current
	}
	return output.String(), nil
}

type projectUserException string

func (e projectUserException) Error() string { return string(e) }

func projectFail(args []value) (value, error) {
	if len(args) == 0 {
		return value{}, projectUserException("Error")
	}
	if args[0].kind != "string" {
		return value{}, fmt.Errorf("fail expects a String message")
	}
	return value{}, projectUserException(args[0].text)
}

func projectIsDelegate(v value) bool {
	return v.kind == "function" && v.call != nil && (v.class == "" || v.class == "0")
}

func projectTry(args []value) (value, error) {
	delegate := args[0]
	if !projectIsDelegate(delegate) {
		return value{}, fmt.Errorf("try expects a function with no arguments")
	}
	result, err := delegate.call(nil)
	if err == nil {
		return value{kind: "map", fields: []field{
			{name: "success", value: evalBool(true)},
			{name: "result", value: result},
		}}, nil
	}
	var host *dataweave.HostError
	var unsupported unsupportedCoreFeature
	var native apexTypeError
	var compile compileDiagnostic
	if errors.As(err, &host) || errors.As(err, &unsupported) || errors.As(err, &native) || errors.As(err, &compile) ||
		errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return value{}, err
	}
	var gap *gapError
	if errors.As(err, &gap) && !gap.recoverable {
		return value{}, err
	}
	kind, message := "EvaluationError", ""
	var failure projectUserException
	var d *diagnostic
	switch {
	case errors.As(err, &failure):
		kind, message = "UserException", string(failure)
	case errors.As(err, &d):
		message = d.message
	default:
		message = err.Error()
	}
	// Evaluator guard errors are not typed. Keep them fatal, even inside try.
	if kind == "EvaluationError" {
		switch message {
		case "evaluation work limit exceeded", "evaluation allocation limit exceeded", "evaluation depth limit exceeded",
			"evaluation collection limit exceeded", "array projection depth limit exceeded", "comparison depth limit exceeded",
			"module import depth limit exceeded", "object spread depth limit exceeded":
			return value{}, err
		}
	}
	return value{kind: "map", fields: []field{
		{name: "success", value: evalBool(false)},
		{name: "error", value: value{kind: "map", fields: []field{
			{name: "kind", value: evalText(kind)},
			{name: "message", value: evalText(message)},
		}}},
	}}, nil
}

func projectOrElse(args []value) (value, error) {
	previous, fallback := args[0], args[1]
	if !evalIsObject(previous) || !projectIsDelegate(fallback) {
		return value{}, fmt.Errorf("orElse expects a Result and a function with no arguments")
	}
	var success, result, failure value
	for _, item := range previous.fields {
		switch item.name {
		case "success":
			if success.kind == "" {
				success = item.value
			}
		case "result":
			if result.kind == "" {
				result = item.value
			}
		case "error":
			if failure.kind == "" {
				failure = item.value
			}
		}
	}
	if success.kind == "boolean" {
		if success.flag && result.kind != "" {
			return result, nil
		}
		if !success.flag && failure.kind != "" {
			return fallback.call(nil)
		}
	}
	return value{}, fmt.Errorf("orElse expects a Result with success and result or error fields")
}
