package storage

import (
	"strings"
	"unicode/utf8"
)

// FieldFilter rules out most names that a record does not hold, without the
// comparison with every key that GetField needs to miss. A defaults pass asks
// for each field of the object, and a record holds few of them.
type FieldFilter struct {
	bits [16]uint64
	all  bool // A key folds beyond ASCII, so every name has to be looked up.
}

// NewFieldFilter covers what GetField, LegacyPackageField and MatchesAPIName
// can find in the record: its keys, with and without a package prefix.
func NewFieldFilter(record Record) FieldFilter {
	var f FieldFilter
	for key := range record.Fields {
		f.Add(key)
	}
	if strings.EqualFold(record.Object, "Account") {
		f.Add("IsPartner") // GetField answers for it. See there.
	}
	return f
}

// Add enters a key that the record got since.
func (f *FieldFilter) Add(key string) {
	f.add(key)
	if short := StripAnyNamespaceToken(key); len(short) != len(key) {
		f.add(short)
	}
}

func (f *FieldFilter) add(key string) {
	at, ok := foldedBit(key)
	if !ok {
		f.all = true
		return
	}
	f.bits[at/64] |= 1 << (at % 64)
}

// MayHold is false only if the record has no such field, in any case of the
// letters and with or without a package prefix on either side.
func (f *FieldFilter) MayHold(name string) bool {
	if f.all || f.has(name) {
		return true
	}
	short := StripAnyNamespaceToken(name)
	return len(short) != len(name) && f.has(short)
}

func (f *FieldFilter) has(name string) bool {
	at, ok := foldedBit(name)
	return !ok || f.bits[at/64]&(1<<(at%64)) != 0
}

// foldedBit is the same for names that are equal under strings.EqualFold. It
// reports false for a name with a letter beyond ASCII.
func foldedBit(name string) (uint32, bool) {
	h := uint32(2166136261)
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= utf8.RuneSelf {
			return 0, false
		}
		h = (h ^ uint32(c|0x20)) * 16777619
	}
	return (h ^ h>>16) % 1024, true
}
