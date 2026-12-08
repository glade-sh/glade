package apextest

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestUncachedRuntimePublishesVisualforcePagesOnlyAfterFinalValidation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"65.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default")
	class := filepath.Join(base, "classes/Owner.cls")
	writeFile(t, class, `public class Owner {}`)
	child := filepath.Join(base, "pages/Child.page")
	writeFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, filepath.Join(base, "pages/Parent.page"), `<apex:page><apex:include pageName="Child"/></apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	rejected := p
	rejected.SourceAPIVersion = "64.0"
	if got := visualforce.PageNames(rejected); len(got) != 0 {
		t.Fatalf("initial registration published pages: %v", got)
	}

	func() {
		index := loadTestIndex(t, root)
		defer setSnapshotValidationHookForTesting(func(stage string) {
			if stage == "uncached_runtime_before_final_validation" {
				writeFile(t, class, `public class Owner { public Integer value; }`)
			}
		})()
		err := RegisterUncachedProjectRuntimeForRequest(vm.New(nil), index)
		var mismatch *SourceSnapshotMismatchError
		if !errors.As(err, &mismatch) || mismatch.File != class {
			t.Fatalf("registration error = %v, want a source snapshot mismatch for Owner", err)
		}
	}()

	if got := visualforce.PageNames(rejected); len(got) != 0 {
		t.Fatalf("rejected request published pages: %v", got)
	}

	if err := RegisterUncachedProjectRuntimeForRequest(vm.New(nil), loadTestIndex(t, root)); err != nil {
		t.Fatal(err)
	}
	want := []string{"Child", "Parent"}
	if got := visualforce.PageNames(rejected); !slices.Equal(got, want) {
		t.Fatalf("accepted request published %v, want %v", got, want)
	}
}

func TestUncachedRuntimeRejectsProjectManifestChangeBeforePublication(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "sfdx-project.json")
	writeManifest := func(version string) {
		writeFile(t, manifest, `{"sourceApiVersion":"`+version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	}
	writeManifest("65.0")
	writeFile(t, filepath.Join(root, "force-app/main/default/pages/Example.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	index := loadTestIndex(t, root)

	err := func() error {
		defer setSnapshotValidationHookForTesting(func(stage string) {
			if stage == "uncached_runtime_before_final_validation" {
				writeManifest("64.0")
			}
		})()
		return RegisterUncachedProjectRuntimeForRequest(vm.New(nil), index)
	}()
	var mismatch *SourceSnapshotMismatchError
	if !errors.As(err, &mismatch) || mismatch.File != manifest {
		t.Errorf("registration error = %v, want a source snapshot mismatch for the project manifest", err)
	}

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := visualforce.PageNames(p); len(got) != 0 {
		t.Fatalf("request using the obsolete API fallback published pages: %v", got)
	}
}
