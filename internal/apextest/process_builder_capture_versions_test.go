package apextest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func writeProcessBuilderCaptureClassesForRows(t *testing.T, root, stem string, rows []byte) {
	t.Helper()
	versions := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		api, _, _ := strings.Cut(line, "\t")
		if !versions[api] {
			writeProcessBuilderCaptureClasses(t, root, stem, api)
			versions[api] = true
		}
	}
}

// The capture deploys versioned copies of the checked-in Apex and test classes.
func writeProcessBuilderCaptureClasses(t *testing.T, root, stem, api string) {
	t.Helper()
	if api == "62.0" || api == "67.0" {
		return
	}
	major := strings.TrimSuffix(api, ".0")
	n, err := strconv.Atoi(major)
	if err != nil || n < 50 || n > 68 || api != strconv.Itoa(n)+".0" {
		t.Fatalf("invalid capture API version %q", api)
	}
	template := "62"
	if n > 62 {
		template = "67"
	}
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	for _, suffix := range []string{".cls", ".cls-meta.xml", "Test.cls", "Test.cls-meta.xml"} {
		source, err := os.ReadFile(filepath.Join(dir, stem+template+suffix))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.NewReplacer(
			stem+template, stem+major,
			"api="+template+".0", "api="+api,
			"<apiVersion>"+template+".0</apiVersion>", "<apiVersion>"+api+"</apiVersion>",
		).Replace(string(source))
		writeFile(t, filepath.Join(dir, stem+major+suffix), text)
	}
}

// Each row links the checked-in project and its own generated capture pair.
func processBuilderCaptureIndexForVersion(index typesys.Index, stem, api string) typesys.Index {
	types := make([]typesys.TypeSymbol, 0, len(index.Types))
	for _, symbol := range index.Types {
		version := symbol.EffectiveAPIVersion
		name := stem + strings.TrimSuffix(version, ".0")
		isGenerated := version != "62.0" && version != "67.0" &&
			(symbol.Name == name || symbol.Name == name+"Test")
		if !isGenerated || version == api {
			types = append(types, symbol)
		}
	}
	index.Subset = index.Subset || len(types) != len(index.Types)
	index.Types = types
	return index
}
