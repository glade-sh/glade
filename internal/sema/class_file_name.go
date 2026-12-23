package sema

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// classFileNameAPIs is the API window of the native rows: every captured
// version from 49.0 through 68.0 rejects the file.
var classFileNameAPIs = apexversion.Range{Since: 49, Until: 69}

// ClassFileNameCode marks a class that compiled but whose file has another name.
const ClassFileNameCode = "GLADESEMA_FILE_NAME"

// classFileNameDiagnostics reports a project Apex class file whose one
// top-level declaration is not named exactly like the file. Salesforce
// rejects the file at deploy with "File name mismatch with class name:
// <declared name>" and gives no line or column. The rule holds when all of
// these are true:
//   - the file is a project .cls source (not a dependency, artifact, flow or
//     DataWeave symbol);
//   - the file declares exactly one top-level type (class, interface or enum);
//   - the declared name differs from the file name, compared case-sensitively;
//   - the file has its .cls-meta.xml sidecar, and the apiVersion declared
//     there is in 49.0-68.0;
//   - the file has no other compile error (classFileNameBesideOtherErrors).
//
// No row covers a file with several top-level types, a class without a
// sidecar, or a sidecar version outside 49.0-68.0. Those keep their prior
// diagnostics.
//
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:6 deploy 50.0-68.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:2 istest 49.0-68.0
func classFileNameDiagnostics(index typesys.Index) []diagnostic.Diagnostic {
	topLevel := make(map[string][]int)
	var order []string
	for i, typ := range index.Types {
		if typ.NestingDepth != 0 || typ.OwnerName != "" || skipProjectDiagnosticType(typ) || !declarationFromParsedSource(typ) {
			continue
		}
		file := filepath.Clean(typ.File)
		if _, ok := topLevel[file]; !ok {
			order = append(order, file)
		}
		topLevel[file] = append(topLevel[file], i)
	}
	var diagnostics []diagnostic.Diagnostic
	for _, file := range order {
		indexes := topLevel[file]
		if len(indexes) != 1 {
			continue
		}
		typ := index.Types[indexes[0]]
		base := filepath.Base(file)
		ext := filepath.Ext(base)
		if !strings.EqualFold(ext, ".cls") {
			continue
		}
		if strings.TrimSuffix(base, ext) == typ.LocalName {
			continue
		}
		// Every native probe was a deployable ApexClass component: the file
		// had its -meta.xml sidecar declaring the row's apiVersion. The
		// sidecar's own version decides, before project fallback or the
		// window floor.
		meta, ok := index.ApexMetadataForType(typ)
		if !ok || !meta.Present || !classFileNameAPIs.Allows(meta.SavedAPIVersion) {
			continue
		}
		message := "File name mismatch with class name: " + typ.LocalName
		r := typ.Range
		noLine := 0
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity:      diagnostic.Error,
			Code:          ClassFileNameCode,
			Message:       message,
			NativeMessage: message,
			// Salesforce reports the component with no line or column.
			NativeLine: &noLine,
			File:       typ.File,
			Range:      &r,
		})
	}
	return diagnostics
}

// classFileNameBesideOtherErrors drops the file-name error from a file that
// also has another compile error. Salesforce reports only the other error
// for such a file.
//
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:2 istest 50.0
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:3 istest 67.0
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:4 istest 68.0
func classFileNameBesideOtherErrors(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	failed := make(map[string]bool)
	mismatch := false
	for _, d := range diagnostics {
		switch {
		case d.Code == ClassFileNameCode:
			mismatch = true
		case d.Severity == diagnostic.Error && d.File != "":
			failed[filepath.Clean(d.File)] = true
		}
	}
	if !mismatch || len(failed) == 0 {
		return diagnostics
	}
	return slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		return d.Code == ClassFileNameCode && failed[filepath.Clean(d.File)]
	})
}
