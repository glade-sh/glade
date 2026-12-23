package project

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// The scan shares files out to all processors. What it reports may not depend
// on how many there are or on which file finishes first.
func TestSuggestOrgSetupDoesNotDependOnScheduling(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const dir = "force-app/main/default/"
	write("sfdx-project.json", `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for i := range 60 {
		class := fmt.Sprintf("Uses%02d", i)
		body := "Integer value = 1;"
		switch i % 4 {
		case 0:
			body = "Decimal rate = [SELECT ConversionRate FROM CurrencyType LIMIT 1].ConversionRate;"
		case 1:
			body = "Account person = [SELECT Id FROM Account WHERE IsPersonAccount = true LIMIT 1];"
		case 2:
			body = fmt.Sprintf("Integer held = [SELECT COUNT() FROM PermissionSetAssignment WHERE PermissionSet.Name = 'Access_%d'];", i%3)
		}
		write(dir+"classes/"+class+".cls", "public class "+class+" { public static void run() { "+body+" } }")
	}
	for i := range 3 {
		write(fmt.Sprintf("%spermissionsets/Access_%d.permissionset-meta.xml", dir, i), "<PermissionSet/>")
	}
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)
	want := SuggestOrgSetup(root)
	kinds := map[string]bool{}
	for _, suggestion := range want {
		kinds[suggestion.Kind] = true
	}
	if !kinds["feature"] || !kinds["permissionSet"] {
		t.Fatalf("the project gives no feature and permission set evidence: %+v", want)
	}
	runtime.GOMAXPROCS(8)
	for range 10 {
		if got := SuggestOrgSetup(root); !reflect.DeepEqual(got, want) {
			t.Fatalf("with 8 processors:\n %+v\nwith one:\n %+v", got, want)
		}
	}
}
