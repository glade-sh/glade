package dwgo

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func stringAffix(name string, prefix bool) func([]value) (value, error) {
	return func(args []value) (value, error) {
		text, affix := args[0], args[1]
		if affix.kind != "string" || (text.kind != "string" && text.kind != "null") {
			return value{}, fmt.Errorf("%s expects a String or Null and a String affix", name)
		}
		if text.kind == "null" {
			return text, nil
		}
		if prefix && strings.HasPrefix(text.text, affix.text) || !prefix && strings.HasSuffix(text.text, affix.text) {
			return text, nil
		}
		if len(affix.text) > evalMaxBytes-len(text.text) {
			return value{}, outputLimit()
		}
		if prefix {
			return evalText(affix.text + text.text), nil
		}
		return evalText(text.text + affix.text), nil
	}
}

var irregularEnglishPlurals = map[string]string{
	"person": "people", "man": "men", "woman": "women", "child": "children",
	"tooth": "teeth", "foot": "feet", "goose": "geese", "mouse": "mice",
	"die": "dice", "datum": "data",
	"analysis": "analyses", "axis": "axes", "crisis": "crises", "basis": "bases",
	"fish": "fish", "sheep": "sheep", "deer": "deer", "series": "series", "species": "species",
	"equipment": "equipment", "information": "information", "news": "news",
	"bus": "buses", "status": "statuses", "octopus": "octopuses",
	"life": "lives", "leaf": "leaves", "knife": "knives", "wife": "wives", "wolf": "wolves",
	"potato": "potatoes", "tomato": "tomatoes", "hero": "heroes",
}

// Handle common English suffixes and irregular nouns used in transforms.
func pluralizeEnglish(input string) (string, error) {
	if input == "" {
		return "", nil
	}
	if len(input) > evalMaxBytes {
		return "", outputLimit()
	}
	word := strings.ToLower(input)
	// Inflect the last word of a space-separated label.
	prefix := ""
	if split := strings.LastIndexFunc(input, unicode.IsSpace); split >= 0 {
		_, width := utf8.DecodeRuneInString(input[split:])
		end := split + width
		prefix, input = input[:end], input[end:]
		word = strings.ToLower(input)
		if word == "" {
			return prefix, nil
		}
	}
	if replacement, ok := irregularEnglishPlurals[word]; ok {
		if replacement == word {
			return prefix + input, nil
		}
		switch {
		case strings.ToUpper(input) == input:
			replacement = strings.ToUpper(replacement)
		default:
			first, _ := utf8.DecodeRuneInString(input)
			if unicode.IsUpper(first) {
				r, n := utf8.DecodeRuneInString(replacement)
				replacement = string(unicode.ToUpper(r)) + replacement[n:]
			}
		}
		if len(replacement) > evalMaxBytes-len(prefix) {
			return "", outputLimit()
		}
		return prefix + replacement, nil
	}
	for _, plural := range irregularEnglishPlurals {
		if word == plural {
			return prefix + input, nil
		}
	}
	base, suffix := input, "s"
	switch {
	case strings.HasSuffix(word, "ss"), strings.HasSuffix(word, "sh"), strings.HasSuffix(word, "ch"),
		strings.HasSuffix(word, "x"), strings.HasSuffix(word, "z"):
		suffix = "es"
	case strings.HasSuffix(word, "s"):
		return prefix + input, nil
	case len(word) > 1 && word[len(word)-1] == 'y' && !strings.ContainsRune("aeiou", rune(word[len(word)-2])):
		base, suffix = base[:len(base)-1], "ies"
	}
	if strings.ToUpper(input) == input {
		suffix = strings.ToUpper(suffix)
	}
	if len(base)+len(suffix) > evalMaxBytes-len(prefix) {
		return "", outputLimit()
	}
	return prefix + base + suffix, nil
}
