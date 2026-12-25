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
	// literals are the inline queries of literalSource. They follow from its
	// text alone.
	literalSource string
	literals      []semaQueryLiteral
}

// queryLiterals returns the inline queries of source, which the bodies of one
// file ask for once for every query.
func (v *semaTypeMemberView) queryLiterals(source string) []semaQueryLiteral {
	if v == nil || v.answers == nil {
		return semaSOQLLiterals(source, newSemaCodeSpans(source))
	}
	if v.answers.literalSource != source {
		v.answers.literalSource, v.answers.literals = source, semaSOQLLiterals(source, newSemaCodeSpans(source))
	}
	return v.answers.literals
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
