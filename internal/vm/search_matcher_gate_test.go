package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLUnimplementedMatcherStillRejectsWithoutTestResults(t *testing.T) {
	machine := New(nil)
	// R004/R007: a valid FIND does not require an index matcher without hits.
	_, query, err := machine.parseSOSLQuery("FIND 'Alpha?' RETURNING Contact(Id)")
	if err != nil {
		t.Fatal(err)
	}
	_, err = machine.soslRecordMatchesExpression("Contact", storage.Record{}, query.Terms, query.Expression, query.Scope, Null)
	if err == nil || !strings.Contains(err.Error(), "SOSL wildcard index matching") {
		t.Fatalf("actual unsupported index matching accepted: %v", err)
	}
}

func TestSOSLLongFlatSearchMatches(t *testing.T) {
	machine := New(nil)
	machine.Org = &storage.OrgState{}
	for _, tc := range []struct {
		first, join, rest string
		terms             int
		label             bool // a conjunction is one phrase for entity labels
	}{
		{"missing", " OR ", "Alpha", 2048, true},
		{"Alpha", " AND ", "Alpha", 2048, false},
		{"Alpha", " ", "Alpha", 4096, false},
		{"Alpha", " AND NOT ", "missing", 1365, true},
	} {
		_, query, err := New(nil).parseSOSLQuery("FIND '" + tc.first + strings.Repeat(tc.join+tc.rest, tc.terms-1) + "' RETURNING Contact(Id)")
		if err != nil || len(query.Terms) != tc.terms {
			t.Fatalf("%q: %d terms, error %v", tc.join, len(query.Terms), err)
		}
		if got, err := machine.soslRecordMatchesExpression("Contact", storage.Record{ID: "Alpha"}, query.Terms, query.Expression, query.Scope, Null); err != nil || !got {
			t.Fatalf("%q record: %t, %v", tc.join, got, err)
		}
		if got, err := soslEntityLabelMatches("Alpha", query.Terms, query.Expression); err != nil || got != tc.label {
			t.Fatalf("%q label: %t, %v", tc.join, got, err)
		}
	}
}
