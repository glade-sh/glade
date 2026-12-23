package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// RecordTypeParentObjectError reports a record type that the org rejects
// because it has no SObject type for the record type's parent object.
type RecordTypeParentObjectError struct {
	reference string
}

func (e *RecordTypeParentObjectError) Error() string {
	return fmt.Sprintf("Unable to find the SObject type for the record type '%s'", e.reference)
}

// recordTypeParentRejectionCaptured lists the standard parents whose record
// type deploy is captured in the plain Developer shape. Only parents backed
// by native rows belong here; any other absent parent keeps its previous
// behavior until a capture establishes the deploy result.
var recordTypeParentRejectionCaptured = map[string]bool{
	// record_type_parent_object/org.tsv:2-20 (50.0-68.0).
	"BusinessLicenseApplication": true,
}

// validateProjectRecordTypeParents rejects the deploy when all of these hold
// (testdata/conformance/record_type_parent_object/org.tsv):
//   - the org shape is the captured plain Developer shape;
//   - the project's source API version is 50.0–68.0;
//   - a source-format record type sits under objects/<Object>/recordTypes/;
//   - <Object> is a catalog standard object absent from the native plain
//     Developer global describe, outside the Account record type family,
//     with a captured record type deploy (recordTypeParentRejectionCaptured);
//   - the project declares no package dependency or shim;
//   - the project declares no object, field, field set, validation rule,
//     list view, compact layout or web link for <Object>.
//
// Any other shape keeps its previous behavior.
func validateProjectRecordTypeParents(p project.Project, features []string) error {
	if len(p.RecordTypeFiles) == 0 || !slices.Contains(features, project.PlainDeveloperObjectShape) || recordTypeParentProjectHasDependency(p) {
		return nil
	}
	if major, ok := apexversion.Major(p.RequestedSourceVersion()); !ok || major < 50 || major > 68 {
		return nil
	}
	declared := make(map[string]bool)
	for _, files := range [][]string{p.ObjectFiles, p.FieldFiles, p.FieldSetFiles, p.ValidationRuleFiles, p.ListViewFiles, p.CompactLayoutFiles, p.WebLinkFiles} {
		for _, file := range files {
			if object := objectsDirectoryChild(file); object != "" {
				declared[strings.ToLower(object)] = true
			}
		}
	}
	for _, file := range p.RecordTypeFiles {
		parts := strings.Split(filepath.ToSlash(file), "/")
		n := len(parts)
		if n < 4 || !strings.EqualFold(parts[n-4], "objects") || !strings.EqualFold(parts[n-2], "recordTypes") {
			continue
		}
		object := parts[n-3]
		// PersonAccount record types belong to the Account family.
		if declared[strings.ToLower(object)] || isAccountRecordTypeObject(object) {
			continue
		}
		canonical, known := storage.ResolveKnownStandardObjectName(object)
		if !known || canonical != object || !recordTypeParentRejectionCaptured[canonical] ||
			storage.PlainDeveloperObjectPresent(object, storage.PlainDeveloperAnyRoute) {
			continue
		}
		name := parts[n-1]
		if len(name) <= len(".recordType-meta.xml") || !strings.EqualFold(name[len(name)-len(".recordType-meta.xml"):], ".recordType-meta.xml") {
			continue
		}
		return &RecordTypeParentObjectError{reference: object + "." + name[:len(name)-len(".recordType-meta.xml")]}
	}
	return nil
}

// recordTypeParentProjectHasDependency reports whether the project declares
// any package dependency or shim. The captured projects declare none.
func recordTypeParentProjectHasDependency(p project.Project) bool {
	if len(p.ManagedPackageDependencies) != 0 || len(p.PackageShims) != 0 || len(p.DependencyDiagnostics) != 0 {
		return true
	}
	for _, dir := range p.PackageDirectories {
		if len(dir.Dependencies) != 0 {
			return true
		}
	}
	return false
}

// objectsDirectoryChild returns the object named by the entry under the last
// objects directory of a metadata path.
func objectsDirectoryChild(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for i := len(parts) - 2; i >= 0; i-- {
		if !strings.EqualFold(parts[i], "objects") {
			continue
		}
		child := parts[i+1]
		lower := strings.ToLower(child)
		switch {
		case strings.HasSuffix(lower, ".object-meta.xml"):
			child = child[:len(child)-len(".object-meta.xml")]
		case strings.HasSuffix(lower, ".object"):
			child = child[:len(child)-len(".object")]
		}
		return child
	}
	return ""
}
