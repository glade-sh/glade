package vm

import (
	"strings"
	"unicode"
	"unsafe"
)

// keptName is a name that was found once and is handed out again. A name can
// become the text of a value, as in Account.class.getName() and Type.forName,
// and the heap model counts a text once per address of its bytes
// (heapStringKeyOf). So a kept name has the bytes a fresh answer would have:
// where the answer is a part of the question, each asker gets that part of
// their own text, else the text the registry holds. A name built anew for each
// question ("Schema." + record) has no such bytes and is kept only where it
// cannot become the text of a value.
type keptName struct {
	text string
	// own says that the answer is the question from at on.
	own bool
	at  int32
	ok  bool
}

// ownPart is the answer question[at : at+length].
func ownPart(question string, at, length int) keptName {
	return keptName{text: question[at : at+length], own: true, at: int32(at), ok: true}
}

// itselfOr is the question, as it is or without the blanks around it, or name.
func itselfOr(question, name string, itself, ok bool) keptName {
	switch {
	case !itself:
		return keptName{text: name, ok: ok}
	case len(name) == len(question):
		return ownPart(question, 0, len(name))
	}
	return ownPart(question, len(question)-len(strings.TrimLeftFunc(question, unicode.IsSpace)), len(name))
}

// of returns the answer for an asker who spells the question alike.
func (kept keptName) of(question string) string {
	if !kept.own {
		return kept.text
	}
	return question[kept.at : int(kept.at)+len(kept.text)]
}

// checkBytes finds a kept name whose bytes are not those of the fresh answer.
func (kept keptName) checkBytes(question, fresh string) {
	if typeContextVerify && fresh != "" && unsafe.StringData(kept.of(question)) != unsafe.StringData(fresh) {
		panic(verificationFault("type context: the answer " + fresh + " to " + question + " is another copy than a fresh one"))
	}
}
