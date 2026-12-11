package dwgo

import (
	"errors"
	"fmt"
	"regexp/syntax"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

func (e *evaluator) infixSearch(name string, input, needle value) (value, error) {
	findAll := name == "find"
	result := value{kind: "list"}
	if input.kind == "null" {
		if findAll {
			return result, nil
		}
		return evalInteger(-1), nil
	}
	if evalIsList(input) {
		for i := range input.items {
			if name == "lastIndexOf" {
				i = len(input.items) - 1 - i
			}
			same, err := e.equal(input.items[i], needle, false)
			if err != nil {
				return value{}, err
			}
			if !same {
				continue
			}
			index := evalInteger(int64(i))
			if !findAll {
				return index, nil
			}
			if err := e.allocate(1, evalValueBytes); err != nil {
				return value{}, err
			}
			result.items = append(result.items, index)
		}
		if findAll {
			return result, nil
		}
		return evalInteger(-1), nil
	}
	if input.kind != "string" || (needle.kind != "string" && !(findAll && needle.kind == "regex")) {
		return value{}, fmt.Errorf("%s expects an Array or a String with a compatible search value", name)
	}
	if !findAll {
		index := strings.Index(input.text, needle.text)
		if name == "lastIndexOf" {
			index = strings.LastIndex(input.text, needle.text)
		}
		if index >= 0 {
			index = utf8.RuneCountInString(input.text[:index])
		}
		return evalInteger(int64(index)), nil
	}

	matches, err := e.infixMatches(input.text, needle)
	if err != nil {
		return value{}, err
	}
	offset, index := 0, 0
	for _, match := range matches {
		if err := e.tick(); err != nil {
			return value{}, err
		}
		index += utf8.RuneCountInString(input.text[offset:match[0]])
		offset = match[0]
		if needle.kind == "string" {
			result.items = append(result.items, evalInteger(int64(index)))
			continue
		}
		groups := make([]value, 0, len(match)/2)
		for i := 0; i < len(match); i += 2 {
			groupIndex := -1
			switch {
			case match[i] >= offset:
				groupIndex = index + utf8.RuneCountInString(input.text[offset:match[i]])
			case match[i] >= 0:
				groupIndex = index - utf8.RuneCountInString(input.text[match[i]:offset])
			}
			groups = append(groups, evalInteger(int64(groupIndex)))
		}
		result.items = append(result.items, value{kind: "list", items: groups})
	}
	return result, nil
}

func (e *evaluator) infixMatches(text string, matcher value) ([][]int, error) {
	var matches [][]int
	groups := 1
	if matcher.kind == "regex" {
		pattern, err := compileRegex(matcher, false)
		if err != nil {
			var syntaxError *syntax.Error
			if errors.As(err, &syntaxError) && (strings.HasPrefix(syntaxError.Expr, "(?<=") || strings.HasPrefix(syntaxError.Expr, "(?<!")) {
				return e.infixLookbehindMatches(text, matcher.text)
			}
			return nil, unsupportedInfix("DataWeave infix regular expression is unavailable: " + err.Error())
		}
		groups += pattern.NumSubexp()
		matches = pattern.FindAllStringSubmatchIndex(text, evalMaxItems/(groups+1)+1)
	} else if matcher.text == "" {
		for index := range text {
			matches = append(matches, []int{index, index})
			if len(matches) >= evalMaxItems/2 {
				return nil, evalCollectionLimit()
			}
		}
		matches = append(matches, []int{len(text), len(text)})
	} else {
		for start := 0; start <= len(text); {
			index := strings.Index(text[start:], matcher.text)
			if index < 0 {
				break
			}
			index += start
			start = index + len(matcher.text)
			matches = append(matches, []int{index, start})
			if len(matches) > evalMaxItems/2 {
				return nil, evalCollectionLimit()
			}
		}
	}
	if len(matches) > evalMaxItems/(groups+1) {
		return nil, evalCollectionLimit()
	}
	if err := e.allocate(len(matches)*(groups+1), evalValueBytes); err != nil {
		return nil, err
	}
	return matches, nil
}

// Find and replace share capture indexes, including groups inside lookbehind.
func (e *evaluator) infixLookbehindMatches(text, source string) ([][]int, error) {
	pattern, err := regexp2.Compile(source, regexp2.RE2)
	if err != nil {
		return nil, unsupportedInfix("DataWeave infix regular expression is unavailable: " + err.Error())
	}
	pattern.MatchTimeout = time.Second
	groupCount := len(pattern.GetGroupNumbers())
	if groupCount > 129 {
		return nil, unsupportedInfix("DataWeave infix regular expression has too many capture groups")
	}
	runeCount := utf8.RuneCountInString(text)
	if err := e.allocate(runeCount, 4); err != nil {
		return nil, err
	}
	var offsets []int
	if runeCount != len(text) {
		if err := e.allocate(runeCount+1, 8); err != nil {
			return nil, err
		}
		offsets = make([]int, 0, runeCount+1)
		for offset := range text {
			offsets = append(offsets, offset)
		}
		offsets = append(offsets, len(text))
	}
	byteOffset := func(index int) int {
		if offsets != nil {
			return offsets[index]
		}
		return index
	}
	var matches [][]int
	for match, matchErr := pattern.FindRunesMatch([]rune(text)); ; match, matchErr = pattern.FindNextMatch(match) {
		if matchErr != nil {
			return nil, matchErr
		}
		if match == nil {
			return matches, nil
		}
		if len(matches) == evalMaxItems/(groupCount+1) {
			return nil, evalCollectionLimit()
		}
		if err := e.tick(); err != nil {
			return nil, err
		}
		if err := e.allocate(groupCount+1, evalValueBytes); err != nil {
			return nil, err
		}
		indices := make([]int, 0, 2*groupCount)
		for _, group := range match.Groups() {
			if len(group.Captures) == 0 {
				indices = append(indices, -1, -1)
				continue
			}
			indices = append(indices, byteOffset(group.Index), byteOffset(group.Index+group.Length))
		}
		matches = append(matches, indices)
	}
}

func (e *evaluator) infixReplace(args []value) (value, error) {
	input, matcher := args[0], args[1]
	if input.kind != "null" && (input.kind != "string" || matcher.kind != "string" && matcher.kind != "regex") {
		return value{}, fmt.Errorf("replace expects a String and a String or Regex matcher")
	}
	return value{kind: "function", class: "1", call: func(args []value) (value, error) {
		if len(args) != 1 || args[0].kind != "function" {
			return value{}, fmt.Errorf("replace requires a replacement callback")
		}
		if input.kind == "null" {
			return input, nil
		}
		matches, err := e.infixMatches(input.text, matcher)
		if err != nil {
			return value{}, err
		}
		if len(matches) == 0 {
			return input, nil
		}
		offset := 0
		var output strings.Builder
		for i, match := range matches {
			groups := make([]value, 0, len(match)/2)
			for j := 0; j < len(match); j += 2 {
				group := ""
				if match[j] >= 0 {
					group = input.text[match[j]:match[j+1]]
				}
				groups = append(groups, evalText(group))
			}
			replacement, err := e.call(args[0], []value{{kind: "list", items: groups}, evalInteger(int64(i))}, true)
			if err != nil {
				return value{}, err
			}
			replacement = evalKeyAsString(replacement)
			if replacement.kind != "string" {
				return value{}, fmt.Errorf("replace callback must return a String")
			}
			if match[0]-offset+len(replacement.text) > evalMaxBytes-output.Len() {
				return value{}, evalOutputLimit()
			}
			output.WriteString(input.text[offset:match[0]])
			output.WriteString(replacement.text)
			offset = match[1]
		}
		size := output.Len() + len(input.text) - offset
		if size > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
		if err := e.allocate(size, 1); err != nil {
			return value{}, err
		}
		output.WriteString(input.text[offset:])
		return evalText(output.String()), nil
	}}, nil
}
