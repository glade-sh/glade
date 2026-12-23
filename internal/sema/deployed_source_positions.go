package sema

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// DeployedSourcePositions gives each Apex error the position the deployed
// compiler reports. The org saves a class without the space before its first
// token, so a leading blank line shifts every line and leading spaces shift
// the first one. Columns count the line without its block comments. Range
// keeps the source position for editors.
//
// NATIVE deployed_source_positions internal/apextest/testdata/conformance/deployed_source_positions/deploy.tsv deploy 50.0, 62.0, 68.0
func DeployedSourcePositions(index typesys.Index, artifacts *typesys.BuildArtifacts, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	sources := newSemaSources(artifacts, nil)
	texts := make(map[string]string)
	files := make(map[string]bool)
	for _, d := range diagnostics {
		extension := strings.ToLower(filepath.Ext(d.File))
		if d.Severity == diagnostic.Error && (extension == ".cls" || extension == ".trigger") {
			files[d.File] = true
		}
	}
	for _, typ := range index.Types {
		if files[typ.File] && texts[typ.File] == "" {
			texts[typ.File], _ = sources.normalizedForType(typ)
		}
	}
	for _, trigger := range index.Triggers {
		if files[trigger.File] && texts[trigger.File] == "" {
			texts[trigger.File], _ = sources.normalizedForTrigger(trigger)
		}
	}
	lines := make(map[string]apexast.LineMap)
	var out []diagnostic.Diagnostic
	for i, d := range diagnostics {
		source := texts[d.File]
		if d.Severity != diagnostic.Error || d.Range == nil || source == "" {
			continue
		}
		written := d.Range.Start
		if d.NativePosition != nil {
			written = *d.NativePosition
		}
		if _, ok := lines[d.File]; !ok {
			lines[d.File] = apexast.NewLineMap(source)
		}
		// A position that already differs from its source offset is final.
		if written.Offset < 0 || written.Offset > len(source) || lines[d.File].Position(written.Offset) != written {
			continue
		}
		position, moved := deployedPosition(source, written)
		if !moved {
			continue
		}
		if out == nil {
			out = slices.Clone(diagnostics)
		}
		out[i].NativePosition = &position
	}
	if out == nil {
		return diagnostics
	}
	return out
}

func deployedPosition(source string, at diagnostic.Position) (diagnostic.Position, bool) {
	written := at
	if stripped := savedCommentPosition(source, at); stripped != nil {
		at = *stripped
	}
	leading := len(source) - len(strings.TrimLeft(source, " \t\r\n\f"))
	if leading > 0 && written.Offset >= leading {
		at.Line -= strings.Count(source[:leading], "\n")
		if at.Line == 1 {
			at.Column -= leading - strings.LastIndexByte(source[:leading], '\n') - 1
		}
	}
	return at, at != written
}
