package vm_test

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// flow_record_merge holds native Custom Error text for merge fields of $Record
// Number, Currency, Percent, DateTime and Time fields and
// of flow variables, constants and formulas. The anonymous and @IsTest native
// routes agree on every row; the project runs the @IsTest route.
func TestFlowRecordMergeNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "flow_record_merge")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	native := map[string]string{}
	anonymous := map[string]string{}
	versions := map[string]bool{"62.0": true, "67.0": true}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	scanner.Scan()
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), "\t", 4)
		if len(parts) != 4 {
			t.Fatalf("bad row %q", scanner.Text())
		}
		versions[parts[0]] = true
		key := parts[0] + "/" + parts[2]
		var observed map[string]string
		switch parts[1] {
		case "istest":
			observed = native
		case "anonymous":
			observed = anonymous
		default:
			t.Fatalf("unknown route %q", parts[1])
		}
		if _, exists := observed[key]; exists {
			t.Fatalf("duplicate %s row for %s", parts[1], key)
		}
		observed[key] = parts[3]
	}
	const casesPerVersion = 19
	total := casesPerVersion * len(versions)
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(native) != total || len(anonymous) != total {
		t.Fatalf("native rows: istest %d anonymous %d, want %d each", len(native), len(anonymous), total)
	}
	for key, want := range native {
		if anonymous[key] != want {
			t.Fatalf("native routes disagree for %s:\n istest: %s\n anonymous: %s", key, want, anonymous[key])
		}
	}
	root := t.TempDir()
	source := filepath.Join(dir, "project")
	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return os.WriteFile(target, body, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	for api := range versions {
		if api != "62.0" && api != "67.0" {
			addFlowRecordMergeVersion(t, root, api)
		}
	}
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	report := apextest.Run(typesys.Build(p, sch), apextest.Options{NoDiskCache: true})
	seen := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			name := c.MethodName
			index := strings.Index(name, "api")
			if index < 0 {
				t.Fatalf("unexpected method %s", name)
			}
			key := name[index+3:] + ".0/" + name[:index]
			want, ok := native[key]
			if !ok {
				t.Fatalf("no native row for %s", key)
			}
			seen++
			got := ""
			if c.Problem != nil {
				got = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: OBS ")
			}
			if got != want {
				t.Errorf("%s\n got: %s\nwant: %s", key, got, want)
			}
		}
	}
	if seen != total {
		t.Fatalf("ran %d methods, want %d", seen, total)
	}
}

func addFlowRecordMergeVersion(t *testing.T, root, api string) {
	t.Helper()
	metadata := filepath.Join(root, "force-app", "main", "default")
	v := strings.TrimSuffix(api, ".0")
	read := func(path string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(metadata, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(metadata, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"Err", "Var"} {
		file := filepath.Join("flows", "Mf_"+kind+"_62.flow-meta.xml")
		body := strings.NewReplacer("<apiVersion>62.0", "<apiVersion>"+api, "Mf "+kind+" 62", "Mf "+kind+" "+v, "ERR62", "ERR"+v, "VAR62", "VAR"+v).Replace(read(file))
		write(strings.Replace(file, "_62.", "_"+v+".", 1), body)
	}
	original := read("classes/MfProbe.cls")
	var class strings.Builder
	class.WriteString(strings.Replace(strings.SplitN(original, "  @IsTest static void", 2)[0], "class MfProbe", "class MfProbe"+v, 1))
	methods := regexp.MustCompile(`(?s)  @IsTest static void \w+api62\(\) \{
.*?
 \}`).FindAllString(original, -1)
	for _, method := range methods {
		class.WriteString(strings.NewReplacer("api62", "api"+v, "ERR62", "ERR"+v, "VAR62", "VAR"+v).Replace(method))
		class.WriteByte('\n')
	}
	class.WriteString("}\n")
	write("classes/MfProbe"+v+".cls", class.String())
	write("classes/MfProbe"+v+".cls-meta.xml", read("classes/MfProbe.cls-meta.xml"))
}
