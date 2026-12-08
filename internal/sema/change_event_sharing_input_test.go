package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestChangeEventAnalysisPreservesSharingReasonStorage(t *testing.T) {
	backing := []string{"First__c", "Original"}
	index := typesys.Index{Objects: []schema.Object{
		{Name: "Probe__c", SharingReasons: backing[:1]},
		{Name: "Probe__C", SharingReasons: []string{"Second__c"}},
	}}
	Analyze(index)
	if got := backing[1]; got != "Original" {
		t.Fatalf("analysis overwrote caller-owned sharing reason storage with %q", got)
	}
}
