package apextest

import (
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// dependencyTriggerFiles finds the excluded triggers and their reachable helpers
// that a filtered test runtime still needs to execute.
func (g *compileGate) dependencyTriggerFiles() ([]typesys.TriggerSymbol, map[string]bool, error) {
	if g == nil || g.dependencyIndex == nil || len(g.excluded) == 0 {
		return nil, nil, nil
	}
	sources := g.dependencySources
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		return nil, nil, err
	}
	index := *g.dependencyIndex
	explainer := newDependencyExplainer(index)
	units := explainer.compileGateUnits()
	roots := map[string]bool{}
	for _, entry := range g.excluded {
		if entry.DependsOn != "" {
			continue
		}
		message := entry.Message
		for _, problem := range entry.Problems {
			if !strings.Contains(message, problem.Message) {
				message += "\n" + problem.Message
			}
		}
		ref := dependencyErrorReference(message)
		missing := false
		if ref != "" && !explainer.typeKnown(ref) {
			root, _, _ := strings.Cut(strings.ToLower(ref), ".")
			targets := compileGateUnits{fileOf: map[string]string{root: root}, types: units.types, namespace: units.namespace}
			source, err := sources.read(entry.File)
			if err != nil {
				return nil, nil, err
			}
			missing = explainer.referenceAnswer(entry.File, source, root, targets).referenced
		}
		if missing || g.hasKnownSchemaMemberError(index, entry.File) {
			roots[strings.ToLower(entry.Root)] = true
		}
	}
	affected := func(file string) bool {
		entry, ok := g.fileEntry[file]
		return ok && roots[strings.ToLower(g.excluded[entry].Root)]
	}
	var triggers []typesys.TriggerSymbol
	for _, trigger := range index.Triggers {
		if affected(trigger.File) {
			triggers = append(triggers, trigger)
		}
	}
	if len(triggers) == 0 {
		return nil, nil, nil
	}
	// An exclusion records only one root, but a trigger can reach several
	// independently excluded helpers. Follow bound references from every
	// restored trigger instead of using that single attribution as its closure.
	requiredFiles := map[string]bool{}
	var pending []string
	for _, trigger := range triggers {
		requiredFiles[trigger.File] = true
		pending = append(pending, trigger.File)
	}
	for len(pending) > 0 {
		file := pending[0]
		pending = pending[1:]
		source, err := sources.read(file)
		if err != nil {
			return nil, nil, err
		}
		for _, target := range compileGateReferences(file, source, units) {
			dependency := units.fileOf[target]
			if affected(dependency) && !requiredFiles[dependency] {
				requiredFiles[dependency] = true
				pending = append(pending, dependency)
			}
		}
	}
	return triggers, requiredFiles, nil
}

func (g *compileGate) restoreDependencyTriggers(machine *vm.VM) ([]typesys.TriggerSymbol, error) {
	triggers, requiredFiles, err := g.dependencyTriggerFiles()
	if err != nil || len(triggers) == 0 {
		return nil, err
	}
	index, sources := *g.dependencyIndex, g.dependencySources
	include := func(typ typesys.TypeSymbol) bool {
		return requiredFiles[typ.File]
	}
	methods := compileProjectMethodsWhere(index, include, sources)
	classes := compileProjectClassesWhere(index, methods, include, sources)
	index.Triggers = triggers
	compiled, errs := compileProjectTriggers(index, sources)
	if err := sources.sourceSnapshotError(); err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, errs[0]
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		return nil, err
	}
	return triggers, registerBaseRuntime(machine, methods, classes, compiled)
}

// A known Schema object with an invalid member is not a missing dependency.
// Preserve its trigger too, so the missing-dependency boundary cannot hide the
// real member error by removing the trigger and letting DML succeed.
func (g *compileGate) hasKnownSchemaMemberError(index typesys.Index, file string) bool {
	for _, diag := range g.diagnostics {
		if diag.Code != "GLADESEMA008" || filepath.Clean(diag.File) != filepath.Clean(file) {
			continue
		}
		reference := dependencyErrorReference(diag.Message)
		qualifier, object, qualified := strings.Cut(reference, ".")
		if qualified && strings.EqualFold(qualifier, "Schema") && !strings.Contains(object, ".") && dependencyTypeKnown(index, reference) {
			return true
		}
	}
	return false
}
