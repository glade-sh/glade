package project

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
)

func TestSFDXPackagePathSeparators(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"forward slashes", `modules/core`},
		{"backslashes", `modules\\core`},
		{"mixed separators", `modules\\core/staging\\..\\`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			packageRoot := filepath.Join(root, "modules", "core")
			class := filepath.Join(packageRoot, "main", "default", "classes", "PathProbe.cls")
			writeFile(t, filepath.Join(root, "sfdx-project.json"),
				`{"packageDirectories":[{"path":"`+tc.path+`","default":true}],"sourceApiVersion":"67.0"}`)
			writeFile(t, class, "public class PathProbe {}")
			writeFile(t, filepath.Join(root, "force-app", "classes", "Outside.cls"), "public class Outside {}")

			view := inputview.New()
			p, err := LoadForBuild(root, view)
			if err != nil {
				t.Fatal(err)
			}
			if got := p.PackageRoots(); !slices.Equal(got, []string{packageRoot}) {
				t.Errorf("package roots = %v, want %q", got, packageRoot)
			}
			if !slices.Equal(p.ApexFiles, []string{class}) {
				t.Errorf("Apex files = %v, want %q", p.ApexFiles, class)
			}
			if got := p.PackagePathForFile(class); got != "modules/core" {
				t.Errorf("package for class = %q, want modules/core", got)
			}
			if err := view.Recheck(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSFDXMissingNonDefaultPackagePath(t *testing.T) {
	root := t.TempDir()
	class := filepath.Join(root, "modules", "core", "main", "default", "classes", "PathProbe.cls")
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"packageDirectories":[{"path":"modules/core","default":true},{"path":"modules/missing"}],"sourceApiVersion":"67.0"}`)
	writeFile(t, class, "public class PathProbe {}")

	p, err := LoadForBuild(root, nil)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), filepath.Join("modules", "missing")) {
		t.Fatalf("build error = %v, want missing package directory", err)
	}
	if !slices.Equal(p.ApexFiles, []string{class}) {
		t.Errorf("Apex files = %v, want %q from the existing package", p.ApexFiles, class)
	}
}
