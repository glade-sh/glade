package watch

import (
	"path/filepath"
	"testing"
)

func TestAllMetadataScopeSeesWhatTheTestWatcherLeavesOut(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	files := []string{
		filepath.Join(base, "labels/CustomLabels.labels-meta.xml"), filepath.Join(base, "labels/Old.labels"),
		filepath.Join(base, "permissionsets/Reader.permissionset-meta.xml"),
		filepath.Join(base, "objects/Item__c/validationRules/NotBad.validationRule-meta.xml"),
		filepath.Join(base, "customMetadata/Conf.One.md-meta.xml"),
	}
	for _, path := range append(files, filepath.Join(root, "README.md"), filepath.Join(base, "classes/A.cls")) {
		writeWatchFile(t, path, "1")
	}
	for _, all := range []bool{false, true} {
		scope := NormalizeScope(Scope{Roots: []string{root}, AllMetadata: all})
		before, err := CaptureScope(scope)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := before.Files[filepath.Join(scope.Roots[0], "README.md")]; ok {
			t.Error("the scope has README.md")
		}
		want := 1
		if all {
			want += len(files)
		}
		if len(before.Files) != want {
			t.Errorf("AllMetadata %t: %d files, want %d", all, len(before.Files), want)
		}
		writeWatchFile(t, files[0], "22")
		changes, _, err := snapshotPendingScope(scope, before, []string{files[0]}, false)
		if err != nil {
			t.Fatal(err)
		}
		if (len(changes) == 1) != all || all && changes[0].Kind != FileKindMetadata {
			t.Errorf("AllMetadata %t: changes = %+v", all, changes)
		}
		writeWatchFile(t, files[0], "1")
	}
}
