package dwgo

import (
	"fmt"
	"regexp"
)

func compileRegex(v value, whole bool) (*regexp.Regexp, error) {
	if v.kind != "regex" || len(v.text) > 4096 {
		return nil, gapf("expected a Regex value with at most 4096 bytes")
	}
	pattern := v.text
	if whole {
		pattern = "\\A(?:" + pattern + ")\\z"
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid or unsupported DataWeave regular expression: %w", err)
	}
	if re.NumSubexp() > 128 {
		return nil, fmt.Errorf("DataWeave regular expression has too many capture groups")
	}
	return re, nil
}

func regexPredicate(name string, args []value) (value, error) {
	if args[0].kind == "null" {
		return evalBool(false), nil
	}
	if args[0].kind != "string" {
		return value{}, fmt.Errorf("%s expects a String and Regex", name)
	}
	pattern, err := compileRegex(args[1], name == "matches")
	if err != nil {
		return value{}, err
	}
	return evalBool(pattern.MatchString(args[0].text)), nil
}

func regexGroups(name string, args []value) (value, error) {
	if args[0].kind == "null" {
		return args[0], nil
	}
	if args[0].kind != "string" {
		return value{}, fmt.Errorf("%s expects a String and Regex", name)
	}
	pattern, err := compileRegex(args[1], name == "match")
	if err != nil {
		return value{}, err
	}
	result := value{kind: "list"}
	text := args[0].text
	if name == "match" {
		captures := pattern.FindStringSubmatch(text)
		for _, group := range captures {
			result.items = append(result.items, evalText(group))
		}
		return result, nil
	}
	limit := evalMaxItems / (pattern.NumSubexp() + 2)
	matches := pattern.FindAllStringSubmatch(text, limit+1)
	if len(matches) > limit {
		return value{}, evalCollectionLimit()
	}
	for _, groups := range matches {
		match := value{kind: "list", items: make([]value, len(groups))}
		for i, group := range groups {
			match.items[i] = evalText(group)
		}
		result.items = append(result.items, match)
	}
	return result, nil
}
