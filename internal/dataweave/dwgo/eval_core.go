package dwgo

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

func (e *evaluator) groupBy(input value, callback func([]value) (value, error)) (value, error) {
	if !evalIsList(input) && !evalIsObject(input) && input.kind != "string" {
		return value{}, fmt.Errorf("groupBy expects an Array, Object, String or Null")
	}
	size := max(len(input.fields), len(input.items))
	if input.kind == "string" {
		size = utf8.RuneCountInString(input.text)
	}
	if size > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	positions := make(map[string]int)
	var groups []field
	var textGroups []*strings.Builder
	for index, offset := 0, 0; index < size; index++ {
		var item field
		position := evalInteger(int64(index))
		switch {
		case evalIsList(input):
			item.value = input.items[index]
		case evalIsObject(input):
			item = input.fields[index]
			position = value{kind: "key", text: item.name}
		default:
			_, width := utf8.DecodeRuneInString(input.text[offset:])
			item.value = evalText(input.text[offset : offset+width])
			offset += width
		}
		criterion, err := callback([]value{item.value, position})
		if err != nil {
			return value{}, err
		}
		key, err := evalCast(criterion, "String", evalNull())
		if err != nil {
			return value{}, fmt.Errorf("groupBy criterion cannot be converted to a Key")
		}
		i, found := positions[key.text]
		if !found {
			if err := e.allocate(1, evalFieldBytes); err != nil {
				return value{}, err
			}
			i = len(groups)
			positions[key.text] = i
			groups = append(groups, field{name: key.text, value: value{kind: input.kind}})
			if input.kind == "string" {
				textGroups = append(textGroups, new(strings.Builder))
			}
		}
		group := &groups[i].value
		switch {
		case evalIsList(input):
			if err := e.allocate(1, evalValueBytes); err != nil {
				return value{}, err
			}
			group.kind = "list"
			group.items = append(group.items, item.value)
		case evalIsObject(input):
			if err := e.allocate(1, evalFieldBytes); err != nil {
				return value{}, err
			}
			group.kind = "map"
			group.fields = append(group.fields, item)
		default:
			if err := e.allocate(len(item.value.text), 1); err != nil {
				return value{}, err
			}
			textGroups[i].WriteString(item.value.text)
		}
	}
	if input.kind == "string" {
		for i, text := range textGroups {
			groups[i].value = evalText(text.String())
		}
	} else {
		slices.Reverse(groups)
	}
	return value{kind: "map", fields: groups}, nil
}

func (e *evaluator) coreObjectCallback(op string, input value, callback func([]value) (value, error)) (value, error) {
	if !evalIsObject(input) {
		return value{}, fmt.Errorf("%s expects an Object or Null", op)
	}
	if len(input.fields) > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	if op == "pluck" {
		if err := e.allocate(len(input.fields), evalValueBytes); err != nil {
			return value{}, err
		}
		items := make([]value, len(input.fields))
		for i, item := range input.fields {
			var err error
			items[i], err = callback(coreFieldArguments(item, i))
			if err != nil {
				return value{}, err
			}
		}
		return value{kind: "list", items: items}, nil
	}
	if err := e.allocate(len(input.fields), evalFieldBytes); err != nil {
		return value{}, err
	}
	fields := make([]field, 0, len(input.fields))
	for i, item := range input.fields {
		criterion, err := callback(coreFieldArguments(item, i))
		if err != nil {
			return value{}, err
		}
		keep, err := evalBoolean(criterion)
		if err != nil {
			return value{}, err
		}
		if keep {
			fields = append(fields, item)
		}
	}
	return value{kind: "map", fields: fields}, nil
}

func coreFieldArguments(item field, index int) []value {
	return []value{item.value, {kind: "key", text: item.name}, evalInteger(int64(index))}
}

func (e *evaluator) distinctBy(input value, callback func([]value) (value, error)) (value, error) {
	criteria := make(map[string][]value)
	result := value{kind: "list"}
	var items []field
	if evalIsObject(input) {
		result.kind = "map"
		items = input.fields
	} else if !evalIsList(input) {
		return value{}, fmt.Errorf("distinctBy expects an Array, Object or Null")
	}
	count := max(len(items), len(input.items))
	if count > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	for i := range count {
		var criterion value
		var err error
		var name string
		if items != nil {
			item := items[i]
			name = strings.ToLower(item.name)
			criterion, err = callback(coreFieldArguments(item, i)[:2])
		} else {
			criterion, err = callback([]value{input.items[i], evalInteger(int64(i))})
		}
		if err != nil {
			return value{}, err
		}
		seen, err := e.coreHasValue(criteria[name], criterion)
		if err != nil {
			return value{}, err
		}
		if seen {
			continue
		}
		if err := e.allocate(1, evalValueBytes); err != nil {
			return value{}, err
		}
		criteria[name] = append(criteria[name], criterion)
		if items != nil {
			if err := e.allocate(1, evalFieldBytes); err != nil {
				return value{}, err
			}
			result.fields = append(result.fields, items[i])
		} else {
			if err := e.allocate(1, evalValueBytes); err != nil {
				return value{}, err
			}
			result.items = append(result.items, input.items[i])
		}
	}
	return result, nil
}

func (e *evaluator) coreHasValue(items []value, needle value) (bool, error) {
	for _, item := range items {
		match, err := e.equal(item, needle, false)
		if match || err != nil {
			return match, err
		}
	}
	return false, nil
}

func coreExtremeBy(op string, items []value, callback func([]value) (value, error)) (value, error) {
	best := evalNull()
	var bestKey value
	for i, item := range items {
		key, err := callback([]value{item})
		if err != nil {
			return value{}, err
		}
		if i == 0 {
			best, bestKey = item, key
			continue
		}
		var cmp int
		if key.kind == "boolean" && bestKey.kind == "boolean" {
			if key.flag != bestKey.flag {
				cmp = -1
				if key.flag {
					cmp = 1
				}
			}
		} else {
			cmp, err = evalCompare(key, bestKey)
			if err != nil {
				return value{}, err
			}
		}
		if op == "minBy" && cmp < 0 || op == "maxBy" && cmp > 0 {
			best, bestKey = item, key
		}
	}
	return best, nil
}

func (e *evaluator) subtractCollections(left, right value) (value, error) {
	switch {
	case left.kind == "null":
		return left, nil
	case evalIsList(left) && evalIsList(right):
		if len(left.items) > evalMaxItems {
			return value{}, evalCollectionLimit()
		}
		if err := e.allocate(len(left.items), evalValueBytes); err != nil {
			return value{}, err
		}
		items := make([]value, 0, len(left.items))
		for _, item := range left.items {
			remove, err := e.coreHasValue(right.items, item)
			if err != nil {
				return value{}, err
			}
			if !remove {
				items = append(items, item)
			}
		}
		return value{kind: "list", items: items}, nil
	case evalIsObject(left):
		return e.subtractObject(left, right)
	default:
		return value{}, fmt.Errorf("-- expects two Arrays, an Object and keys or pairs, or Null")
	}
}

func (e *evaluator) subtractObject(left, right value) (value, error) {
	if len(left.fields) > evalMaxItems || len(right.items) > evalMaxItems || len(right.fields) > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	toRemove := make(map[string][]value)
	if evalIsList(right) {
		for _, key := range right.items {
			if key.kind != "key" && key.kind != "string" {
				return value{}, fmt.Errorf("-- Object keys must be Strings or Keys")
			}
			toRemove[key.text] = nil
		}
	} else if evalIsObject(right) {
		for _, item := range right.fields {
			toRemove[item.name] = append(toRemove[item.name], item.value)
		}
	} else {
		return value{}, fmt.Errorf("-- Object removal expects an Object or an Array of keys")
	}
	if err := e.allocate(len(left.fields), evalFieldBytes); err != nil {
		return value{}, err
	}
	fields := make([]field, 0, len(left.fields))
	for _, item := range left.fields {
		matches, remove := toRemove[item.name]
		if len(matches) != 0 {
			var err error
			remove, err = e.coreHasValue(matches, item.value)
			if err != nil {
				return value{}, err
			}
		}
		if !remove {
			fields = append(fields, item)
		}
	}
	return value{kind: "map", fields: fields}, nil
}

func (e *evaluator) coreSearch(op string, input, needle value) (value, error) {
	result := value{kind: "list"}
	found := -1
	switch {
	case input.kind == "null":
	case evalIsList(input):
		for i, item := range input.items {
			match, err := e.equal(item, needle, false)
			if err != nil {
				return value{}, err
			}
			if !match {
				continue
			}
			if op == "indexOf" {
				return evalInteger(int64(i)), nil
			}
			found = i
			if op == "find" {
				if err := e.appendSearchIndex(&result, i); err != nil {
					return value{}, err
				}
			}
		}
	case input.kind == "string" && needle.kind == "string":
		if op != "find" {
			offset := strings.Index(input.text, needle.text)
			if op == "lastIndexOf" {
				offset = strings.LastIndex(input.text, needle.text)
			}
			if offset >= 0 {
				found = utf8.RuneCountInString(input.text[:offset])
			}
			break
		}
		index := 0
		for offset := range input.text {
			if strings.HasPrefix(input.text[offset:], needle.text) {
				if err := e.appendSearchIndex(&result, index); err != nil {
					return value{}, err
				}
			}
			index++
		}
	case input.kind == "string" && needle.kind == "regex" && op == "find":
		return e.coreFindRegex(input.text, needle)
	default:
		return value{}, fmt.Errorf("%s does not support these input types", op)
	}
	if op == "find" {
		return result, nil
	}
	return evalInteger(int64(found)), nil
}

func (e *evaluator) appendSearchIndex(result *value, index int) error {
	if len(result.items) == evalMaxItems {
		return evalCollectionLimit()
	}
	if err := e.allocate(1, evalValueBytes); err != nil {
		return err
	}
	result.items = append(result.items, evalInteger(int64(index)))
	return nil
}

func (e *evaluator) coreFindRegex(text string, pattern value) (value, error) {
	re, err := compileRegex(pattern, false)
	if err != nil {
		return value{}, unsupportedCoreFeature(err.Error())
	}
	limit := evalMaxItems / (re.NumSubexp() + 2)
	matches := re.FindAllStringSubmatchIndex(text, limit+1)
	if len(matches) > limit {
		return value{}, evalCollectionLimit()
	}
	if err := e.allocate(len(matches)*(re.NumSubexp()+2), evalValueBytes); err != nil {
		return value{}, err
	}
	result := value{kind: "list", items: make([]value, len(matches))}
	offset, index := 0, 0
	for i, match := range matches {
		index += utf8.RuneCountInString(text[offset:match[0]])
		offset = match[0]
		starts := make([]value, len(match)/2)
		for j := range starts {
			start := -1
			if match[j*2] >= 0 {
				start = index + utf8.RuneCountInString(text[offset:match[j*2]])
			}
			starts[j] = evalInteger(int64(start))
		}
		result.items[i] = value{kind: "list", items: starts}
	}
	return result, nil
}

func (e *evaluator) coreReplace(input, matcher value) (value, error) {
	if input.kind == "null" {
		return value{kind: "function", class: "1", call: func([]value) (value, error) { return input, nil }}, nil
	}
	if input.kind != "string" || (matcher.kind != "string" && matcher.kind != "regex") {
		return value{}, fmt.Errorf("replace expects a String and String or Regex matcher")
	}
	pattern := matcher
	if matcher.kind == "string" {
		pattern = value{kind: "regex", text: regexp.QuoteMeta(matcher.text)}
	}
	re, err := compileRegex(pattern, false)
	if err != nil {
		return value{}, unsupportedCoreFeature(err.Error())
	}
	return value{kind: "function", class: "1", call: func(args []value) (value, error) {
		if len(args) != 1 {
			return value{}, fmt.Errorf("replace expects one replacement callback")
		}
		replacer := args[0]
		var out strings.Builder
		write := func(text string) error {
			if len(text) > evalMaxBytes-out.Len() {
				return evalOutputLimit()
			}
			if err := e.allocate(len(text), 1); err != nil {
				return err
			}
			out.WriteString(text)
			return nil
		}
		end := 0
		limit := evalMaxItems / (re.NumSubexp() + 2)
		matches := re.FindAllStringSubmatchIndex(input.text, limit+1)
		if len(matches) > limit {
			return value{}, evalCollectionLimit()
		}
		for i, match := range matches {
			replacement := replacer
			if replacer.kind == "function" {
				if err := e.allocate(len(match)/2, evalValueBytes); err != nil {
					return value{}, err
				}
				captures := make([]value, len(match)/2)
				for j := range captures {
					text := ""
					if start := match[j*2]; start >= 0 {
						text = input.text[start:match[j*2+1]]
					}
					captures[j] = evalText(text)
				}
				var err error
				replacement, err = e.call(replacer, []value{
					{kind: "list", items: captures}, evalInteger(int64(i)),
				}, true)
				if err != nil {
					return value{}, err
				}
			}
			replacement = evalKeyAsString(replacement)
			if replacement.kind != "string" {
				return value{}, fmt.Errorf("replace callback must return a String")
			}
			if err := write(input.text[end:match[0]]); err != nil {
				return value{}, err
			}
			if err := write(replacement.text); err != nil {
				return value{}, err
			}
			end = match[1]
		}
		if len(matches) == 0 {
			return input, nil
		}
		if err := write(input.text[end:]); err != nil {
			return value{}, err
		}
		return evalText(out.String()), nil
	}}, nil
}

func (e *evaluator) coreOperation(name string) (value, bool) {
	switch name {
	case "find", "indexOf", "lastIndexOf", "replace", "with", "onNull", "to":
	default:
		return value{}, false
	}
	return value{kind: "function", class: "2", call: func(args []value) (value, error) {
		if len(args) != 2 {
			return value{}, fmt.Errorf("%s expects two arguments", name)
		}
		switch name {
		case "with":
			return e.call(args[0], args[1:], false)
		case "onNull":
			if args[0].kind != "null" {
				return args[0], nil
			}
			return e.call(args[1], nil, false)
		}
		args = evalKeysAsStrings(args)
		switch name {
		case "find", "indexOf", "lastIndexOf":
			return e.coreSearch(name, args[0], args[1])
		case "replace":
			return e.coreReplace(args[0], args[1])
		default:
			return e.numberRange(args[0], args[1])
		}
	}}, true
}
