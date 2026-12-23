package sema

import "fmt"

// semaNameAnswers remembers what the names in a body mean. A class asks for the
// same few types and fields in every statement. The answers depend on the
// question alone while the types a view can see stay the same; the view drops
// them when it gets other types, and between types when lookups are recorded.
type semaNameAnswers struct {
	names        map[semaNameQuestion]string
	hiddenTypes  map[semaNameQuestion]semaHiddenAnswer
	hiddenFields map[semaNameQuestion]semaHiddenAnswer
}

// semaNameQuestion asks for name in the scope of owner, a type of unit.
type semaNameQuestion struct {
	unit, owner, receiver, name, api string
	reader                           semaFieldReader
	referenceObjects                 bool
}

type semaHiddenAnswer struct {
	fieldType, message string
	hidden             bool
}

// semaRepeatNameAnswers answers every remembered question again and compares.
// The tests of this package set it.
var semaRepeatNameAnswers bool

func semaSameNameAnswer[V comparable](key semaNameQuestion, known, again V) {
	if known != again {
		panic(fmt.Sprintf("the answer to %+v changed from %+v to %+v", key, known, again))
	}
}

// semaNameAnswerLimit bounds the memory of one view in a large project.
const semaNameAnswerLimit = 1 << 15

func semaRemember[V any](known map[semaNameQuestion]V, key semaNameQuestion, answer V) map[semaNameQuestion]V {
	if known == nil {
		known = make(map[semaNameQuestion]V)
	} else if len(known) >= semaNameAnswerLimit {
		clear(known)
	}
	known[key] = answer
	return known
}
