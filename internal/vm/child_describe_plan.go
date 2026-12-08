package vm

import (
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

type childDescribeTargets struct {
	always   []string
	byParent map[string][]string
}

type childDescribePlan struct {
	childDescribeTargets
	all            []string
	physicalByFold map[string]string
	fallback       bool
}

func allDescribeChildNames(org *storage.OrgState) []string {
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func buildChildDescribePlan(org *storage.OrgState) *childDescribePlan {
	p := &childDescribePlan{all: allDescribeChildNames(org), childDescribeTargets: childDescribeTargets{byParent: map[string][]string{}}, physicalByFold: map[string]string{}}
	for _, child := range p.all {
		fold := strings.ToLower(strings.TrimSpace(child))
		// The VM's prepared-definition cache uses this key; preserve collisions
		// and unusual host-controlled spellings through the original scan.
		if _, duplicate := p.physicalByFold[fold]; duplicate || !isASCII(child) || child != strings.TrimSpace(child) || child == "" {
			p.fallback = true
			return p
		}
		p.physicalByFold[fold] = child
		d := org.Objects[child].Definition
		if d.APIName != child || !storage.ChildRelationshipTargetsComplete(d) {
			p.always = append(p.always, child)
			continue
		}
		p.add(child, d.Relations)
	}
	return p
}

func (targets *childDescribeTargets) add(child string, relations []storage.Relationship) {
	keys := map[string]bool{}
	for _, edge := range relations {
		for _, parent := range edge.ParentObjects {
			if !isASCII(parent) {
				targets.always = append(targets.always, child)
				return
			}
			for _, key := range jsonRelationshipParentCandidateKeys(parent) {
				keys[key] = true
			}
		}
	}
	for key := range keys {
		targets.byParent[key] = append(targets.byParent[key], child)
	}
}

func (vm *VM) describeChildCandidateNames(parent string, completeSource, syntheticParent bool) []string {
	full := func() []string {
		return allDescribeChildNames(vm.Org)
	}
	// System parent relations can be synthesized without a stored field.
	if vm.Org.RuntimeSchemaStamp == "" || !isASCII(parent) || syntheticParent {
		return full()
	}
	p := vm.childDescribePlan
	if p == nil {
		if completeSource {
			// Only a known source-backed transition which kept the generation
			// and stamp can share its *completed* shape with another clone.
			p = vm.Org.RuntimeGenerationCacheValue("complete-describe-child-edges", func() any {
				return buildChildDescribePlan(vm.Org)
			}).(*childDescribePlan)
		} else {
			p = buildChildDescribePlan(vm.Org)
		}
		vm.childDescribePlan = p
	}
	if p.fallback || len(p.all) != len(vm.Org.Objects) {
		return full()
	}
	selected := make(map[string]bool, len(p.always))
	for _, child := range p.always {
		selected[child] = true
	}
	// A prepared definition from another VM read route can have targets
	// absent from the raw plan. Index the actual published definitions once
	// the per-VM cache is large, retaining the scan for small caches.
	keys := jsonRelationshipParentCandidateKeys(parent)
	for _, key := range keys {
		for _, child := range p.byParent[key] {
			selected[child] = true
		}
	}
	if len(vm.describeDefCache) < 32 {
		for key := range vm.describeDefCache {
			if name, ok := p.physicalByFold[key]; ok {
				selected[name] = true
			}
		}
	} else {
		if vm.preparedChildTargets == nil {
			vm.preparedChildTargets = &childDescribeTargets{byParent: make(map[string][]string)}
			for key, definition := range vm.describeDefCache {
				vm.indexPreparedChildTargets(key, definition)
			}
		}
		for _, child := range vm.preparedChildTargets.always {
			selected[child] = true
		}
		for _, key := range keys {
			for _, child := range vm.preparedChildTargets.byParent[key] {
				selected[child] = true
			}
		}
	}
	names := make([]string, 0, len(selected))
	for name := range selected {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (vm *VM) indexPreparedChildTargets(key string, definition storage.ObjectDefinition) {
	if vm.preparedChildTargets != nil {
		if child, ok := vm.childDescribePlan.physicalByFold[key]; ok {
			vm.preparedChildTargets.add(child, definition.Relations)
		}
	}
}
