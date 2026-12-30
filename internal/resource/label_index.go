package resource

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// LabelIndex answers LabelsForOwner for one list of labels without reading the
// whole list. It does not change after NewLabelIndex, so tests can share it.
type LabelIndex struct {
	labels   []storage.LabelMetadata
	byName   map[string][]int32
	packages map[string]bool // Namespaces with a label from a package artifact.
}

// NewLabelIndex files each label under its name, with and without the prefix.
func NewLabelIndex(labels []storage.LabelMetadata) *LabelIndex {
	index := &LabelIndex{labels: labels, byName: make(map[string][]int32, len(labels)), packages: make(map[string]bool)}
	for i, label := range labels {
		if strings.HasPrefix(label.File, artifactLabelOrigin) {
			index.packages[storage.FoldKey(label.Namespace)] = true
		}
		name := strings.TrimSpace(label.Name)
		key := storage.FoldKey(name)
		index.byName[key] = append(index.byName[key], int32(i))
		if short := storage.FoldKey(strings.TrimSpace(stripAnyNamespaceToken(name))); short != key {
			index.byName[short] = append(index.byName[short], int32(i))
		}
	}
	return index
}

// ForOwner returns what LabelsForOwner returns for labels. A list other than
// the one of the index is read in full.
func (x *LabelIndex) ForOwner(labels []storage.LabelMetadata, owner, name string, standIns bool) []storage.LabelMetadata {
	if len(labels) != len(x.labels) || len(labels) != 0 && &labels[0] != &x.labels[0] {
		return LabelsForOwner(labels, owner, name, standIns)
	}
	// Every form of the name that ownedLabels compares. It then decides.
	trimmed := strings.TrimSpace(name)
	forms := [...]string{trimmed, stripAnyNamespaceToken(trimmed), storage.StripNamespaceToken(owner, name), owner + "__" + name}
	var places []int32
	for i, form := range forms {
		key := storage.FoldKey(strings.TrimSpace(form))
		forms[i] = key
		if !slices.Contains(forms[:i], key) {
			places = append(places, x.byName[key]...)
		}
	}
	slices.Sort(places)
	places = slices.Compact(places)
	candidates := make([]storage.LabelMetadata, len(places))
	for i, place := range places {
		candidates[i] = labels[place]
	}
	owned, fallback, _ := ownedLabels(candidates, owner, name, standIns)
	if len(owned) == 0 && !x.packages[storage.FoldKey(owner)] {
		return fallback
	}
	return owned
}
