package resource

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The index has to find the labels that the whole list gives, in its order.
func TestLabelIndexAnswersLikeTheWholeList(t *testing.T) {
	names := []string{"Title", "title", " TITLE ", "garden__Title", "Garden__title", "shed__Title", "a__b__Title", "b__Title", "Tit\u212Ae", "Tit\u017Fe", "Titke", "Titse", "__Title", "Title__", "garden__ Title", "", " "}
	owners := []string{"", "garden", "GARDEN", "shed", " ", "a"}
	files := []string{"CustomLabels.labels", "de.translation", artifactLabelOrigin + "garden"}
	random := rand.New(rand.NewPCG(5, 6))
	found := 0
	for round := range 400 {
		labels := make([]storage.LabelMetadata, random.IntN(12))
		for i := range labels {
			labels[i] = storage.LabelMetadata{
				Name: names[random.IntN(len(names))], Namespace: owners[random.IntN(len(owners))],
				File: files[random.IntN(len(files))], Value: string(rune('A' + i)),
			}
		}
		index := NewLabelIndex(labels)
		for _, owner := range owners {
			for _, name := range names {
				for _, standIns := range []bool{false, true} {
					want := LabelsForOwner(labels, owner, name, standIns)
					found += len(want)
					if got := index.ForOwner(labels, owner, name, standIns); !reflect.DeepEqual(got, want) {
						t.Fatalf("round %d owner %q name %q stand-ins %v:\n got %+v\nwant %+v\nlist %+v", round, owner, name, standIns, got, want, labels)
					}
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("no label was found")
	}
}

func TestLabelIndexReadsAnotherListInFull(t *testing.T) {
	index := NewLabelIndex([]storage.LabelMetadata{{Name: "Title", Value: "old"}})
	labels := []storage.LabelMetadata{{Name: "Title", Value: "new"}}
	if got := index.ForOwner(labels, "", "Title", true); len(got) != 1 || got[0].Value != "new" {
		t.Fatalf("got %+v", got)
	}
}
