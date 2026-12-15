package dwgo

import (
	"errors"
	"fmt"
	"regexp"
	"regexp/syntax"
)

func (e *evaluator) elementCondition(condition *expression, scope *evalScope) (bool, error) {
	v, err := e.eval(condition, scope)
	if err != nil {
		return false, err
	}
	return evalBoolean(v)
}

func (e *evaluator) collectionSelection(expr *expression, scope *evalScope) (value, error) {
	target, err := e.eval(expr.args[0], scope)
	if err != nil {
		return value{}, err
	}
	if expr.kind == exprKeyPair {
		result := value{kind: "map"}
		err = e.visitSelected(target, expr.text, false, true, 0, func(item field) error {
			if len(result.fields) >= evalMaxItems {
				return evalCollectionLimit()
			}
			if err := e.allocate(1, evalFieldBytes); err != nil {
				return err
			}
			result.fields = append(result.fields, item)
			return nil
		})
		if err == nil && len(result.fields) == 0 {
			return evalNull(), nil
		}
		return result, err
	}
	result := value{kind: "list"}
	err = e.visitSelected(target, expr.text, true, expr.multi, 0, func(item field) error {
		if len(result.items) >= evalMaxItems {
			return evalCollectionLimit()
		}
		if err := e.allocate(1, evalValueBytes); err != nil {
			return err
		}
		result.items = append(result.items, item.value)
		return nil
	})
	if err == nil && len(result.items) == 0 {
		return evalNull(), nil
	}
	return result, err
}

func (e *evaluator) visitSelected(target value, name string, descendants, multi bool, depth int, add func(field) error) error {
	if err := e.tick(); err != nil {
		return err
	}
	if depth >= evalMaxDepth {
		return fmt.Errorf("evaluation depth limit exceeded")
	}
	if evalIsList(target) {
		for _, item := range target.items {
			if err := e.visitSelected(item, name, descendants, multi, depth+1, add); err != nil {
				return err
			}
		}
		return nil
	}
	if target.kind == "key" {
		return nil
	}
	for _, item := range target.fields {
		if item.name != name {
			continue
		}
		if err := add(item); err != nil {
			return err
		}
		if !multi {
			break
		}
	}
	if descendants {
		for _, item := range target.fields {
			if err := e.visitSelected(item.value, name, true, multi, depth+1, add); err != nil {
				return err
			}
		}
	}
	return nil
}

// patternScope binds successful cases in the caller of the match dispatch.
func (e *evaluator) patternScope(pattern *expression, scope *evalScope) (*evalScope, error) {
	input, err := e.lookup(scope, "$")
	if err != nil {
		return nil, err
	}
	names := pattern.names
	var bindings []field
	switch {
	case pattern.kind == exprRegexPattern:
		if input.value.kind != "string" && !evalIsNumber(input.value) {
			return nil, nil
		}
		regex, err := e.eval(pattern.args[0], scope)
		if err != nil {
			return nil, err
		}
		groups, err := e.caseRegexGroups(regex, input.value.text)
		if err != nil || len(groups.items) == 0 {
			return nil, err
		}
		if len(names) == 0 {
			names = []string{"$"}
		}
		bindings = []field{{value: groups}}
	case len(pattern.names) == 2:
		if !evalIsList(input.value) || len(input.value.items) == 0 {
			return nil, nil
		}
		tail := input.value
		tail.items = tail.items[1:]
		bindings = []field{{value: input.value.items[0]}, {value: tail}}
	default:
		if !evalIsObject(input.value) || len(input.value.fields) == 0 {
			return nil, nil
		}
		head := input.value.fields[0]
		tail := input.value
		tail.fields = tail.fields[1:]
		bindings = []field{{value: value{kind: "key", text: head.name, fields: head.attrs}}, head, {value: tail}}
	}
	local := &evalScope{parent: scope.parent, bindings: make(map[string]*evalBinding, len(bindings))}
	for i, name := range names {
		local.bindings[name] = &evalBinding{value: bindings[i].value, attrs: bindings[i].attrs}
	}
	return local, nil
}

// Ignore quoted and escaped text while detecting Java class intersections
// and the Java Unicode character class flag, which Go reads as ungreedy.
var javaCaseRegexTokens = regexp.MustCompile("\\\\Q(?s:.*?)\\\\E|\\\\Q(?s:.*)\\z|\\\\(?s:.)|\\[|\\]|&&|\\(\\?[idmsuxU-]*U[idmsuxU-]*[:)]")

func (e *evaluator) caseRegexGroups(regex value, text string) (value, error) {
	inClass := false
	for _, token := range javaCaseRegexTokens.FindAllString(regex.text, -1) {
		switch {
		case inClass && (token == "&&" || token == "["), token[0] == '(' && !inClass:
			return value{}, unsupportedDataWeaveFeature("Java-specific regular expressions in match cases")
		case token == "[":
			inClass = true
		case token == "]":
			inClass = false
		}
	}

	pattern, err := compileRegex(regex, true)
	if err != nil {
		var detail *syntax.Error
		if errors.As(err, &detail) {
			return value{}, unsupportedDataWeaveFeature("Java-specific regular expressions in match cases")
		}
		return value{}, err
	}
	indices := pattern.FindStringSubmatchIndex(text)
	if err := e.allocate(len(indices)/2, evalValueBytes); err != nil {
		return value{}, err
	}
	groups := value{kind: "list", items: make([]value, 0, len(indices)/2)}
	for i := 0; i < len(indices); i += 2 {
		start, end := indices[i], indices[i+1]
		group := evalNull()
		if start >= 0 {
			group = evalText(text[start:end])
		}
		groups.items = append(groups.items, group)
	}
	return groups, nil
}
