package config

import (
	"reflect"
	"testing"
)

func TestLegacyPackageDirectoryCommentBoundary(t *testing.T) {
	for _, fixture := range []struct {
		value string
		want  []string
	}{
		{`["src\test", "src\new"]`, []string{`src\test`, `src\new`}},
		{`["src\", force-app] # comment`, []string{`src\`, "force-app"}},
		{`['src] # comment`, []string{"src"}},
		{"[src\\archive\xff]", []string{"src\\archive\xff"}},
		{`[O'Brien, 'hash#dir', "other#dir", say"hello] # comment`, nil},
	} {
		t.Run(fixture.value, func(t *testing.T) {
			cfg, err := parseYAMLSubset("project:\n  packageDirs: " + fixture.value + "\n")
			if fixture.want == nil {
				if err == nil || err.Error() != "glade.yml:2: expected inline list" {
					t.Fatalf("error = %v; want the legacy inline-list error", err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(cfg.Project.PackageDirs, fixture.want) {
				t.Fatalf("package dirs = %q, error = %v; want %q", cfg.Project.PackageDirs, err, fixture.want)
			}
		})
	}
}
