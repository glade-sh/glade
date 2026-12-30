package dml

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// sharedEditLog has the edits that the parts of the running delete made to their
// targets. It finds those of one target without a walk through all: a delete can have
// 10,000 rows, and each can edit a target of its own or all the same one.
type sharedEditLog struct {
	edits []sharedEdit
	equal map[sharedEditKey][]int // The edits that may be equal, in their order.
	next  map[sharedTarget]int    // The place behind all edits of a target.
	last  map[flowQueryKey]int    // The last save of an element.
}

type sharedTarget struct {
	element flowQueryKey
	id      storage.ID
}

type sharedEditKey struct {
	sharedTarget
	content string
}

// sharedEdit is an edit that a part of the running delete made to a target. at
// is its place among the different edits of that target.
type sharedEdit struct {
	key    sharedEditKey
	record storage.Record
	at     int
	// next and last are those of the log before this edit.
	next, last int
}

// place gives the save that the rows of an element belong to and the element's last
// save before, and remembers the rows. An edit joins the save of an equal one of an
// earlier part. Any other comes behind all earlier edits of its target.
func (l *sharedEditLog) place(element flowQueryKey, rows []storage.Record) (save, last int) {
	last = l.last[element]
	var added []sharedEdit // The rows of one save do not count for each other.
	for _, row := range rows {
		target := sharedTarget{element, storage.IDIdentityKey(row.ID)}
		key := sharedEditKey{target, flowEditContent(row)}
		at, seen := 0, false
		for _, i := range l.equal[key] {
			if seen = sameFlowEdits(l.edits[i].record, row); seen {
				at = l.edits[i].at
				break
			}
		}
		if !seen {
			at = l.next[target]
			added = append(added, sharedEdit{key: key, record: row, at: at})
		}
		save = max(save, at)
	}
	for _, edit := range added {
		l.add(edit)
	}
	return save, last
}

func (l *sharedEditLog) add(edit sharedEdit) {
	if l.equal == nil {
		l.equal, l.next, l.last = make(map[sharedEditKey][]int), make(map[sharedTarget]int), make(map[flowQueryKey]int)
	}
	key := edit.key
	edit.next, edit.last = l.next[key.sharedTarget], l.last[key.element]
	l.equal[key] = append(l.equal[key], len(l.edits))
	l.next[key.sharedTarget] = max(edit.next, edit.at+1)
	l.last[key.element] = max(edit.last, edit.at)
	l.edits = append(l.edits, edit)
}

func (l *sharedEditLog) len() int {
	if l == nil {
		return 0
	}
	return len(l.edits)
}

// cut takes back all edits but the first kept ones.
func (l *sharedEditLog) cut(kept int) {
	for i := l.len() - 1; i >= kept; i-- {
		edit := l.edits[i]
		same := l.equal[edit.key]
		l.equal[edit.key] = same[:len(same)-1]
		l.next[edit.key.sharedTarget], l.last[edit.key.element] = edit.next, edit.last
		l.edits[i] = sharedEdit{}
		l.edits = l.edits[:i]
	}
}

// flowEditContent is one text for all edits that sameFlowEdits takes for equal. Two
// others can have the same text.
func flowEditContent(record storage.Record) string {
	var text strings.Builder
	for _, name := range slices.Sorted(maps.Keys(record.Fields)) {
		value := record.Fields[name]
		number, isNumber := storage.NumberKey(value)
		text.WriteString(name)
		text.WriteByte(0)
		if isNumber {
			text.WriteString(number)
		} else {
			text.WriteString(value.String)
			text.WriteString(string(value.ID))
			if value.Boolean {
				text.WriteByte('1')
			}
		}
		text.WriteByte(0)
	}
	return text.String()
}
