package apextest

import (
	"path/filepath"
	"testing"
)

func TestRuntimeCacheRefreshesSiteSeedWithReusedIndex(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"54.0"}`)
	writeFile(t, filepath.Join(root, "force-app/classes/Example.cls"), "public class Example {}")
	index := loadTestIndex(t, root)

	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Sites"]}`)
	warmKey, warm, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(warm.restored.CloneOrg().Objects["Site"].Records); got != 0 {
		t.Fatalf("scratch capability: got %d Site rows, want 0", got)
	}

	writeFile(t, filepath.Join(root, "force-app/sites/Demo.site-meta.xml"), `<CustomSite xmlns="http://soap.sforce.com/2006/04/metadata"><active>false</active><label>Demo</label><siteType>Visualforce</siteType></CustomSite>`)
	fresh, err := orgFromIndexWithError(index)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(fresh.Objects["Site"].Records); got != 1 {
		t.Fatalf("fresh org with packaged site: got %d Site rows, want 1", got)
	}
	key, runtime, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), false)
	if err != nil {
		t.Fatal(err)
	}
	if key == warmKey {
		t.Error("runtime key did not change after adding a packaged site")
	}
	if got := len(runtime.restored.CloneOrg().Objects["Site"].Records); got != 1 {
		t.Errorf("cached runtime with packaged site: got %d Site rows, want 1", got)
	}
}
