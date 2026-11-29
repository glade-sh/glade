package cliui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/config"
)

func healthyDoctorInfo() DoctorInfo {
	return DoctorInfo{
		PDFRenderer: "built-in", Version: "1.2.3", GoVersion: "go1.x", OSArch: "linux/amd64",
		CWD: "/work/proj", ConfigPath: "/work/proj/glade.yml", ConfigOK: true,
		ProjectOK: true, ProjectRoot: "/work/proj",
		ParserOK: true, ParserStatus: "ok", ToolchainOK: true, ToolchainStatus: "ok", ToolchainPath: "/share/glade",
	}
}

func renderDoctor(t *testing.T, info DoctorInfo) string {
	t.Helper()
	var out bytes.Buffer
	if err := WriteDoctor(&out, info); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestWriteDoctorReadyWithEverySection(t *testing.T) {
	info := healthyDoctorInfo()
	info.DefaultNamespace = "ns"
	info.SourceAPIVersion = "62.0"
	info.SourceAPIInCheckedWindow = true
	info.LocalData = &DoctorLocalData{Env: "dev", Path: "/work/proj/.glade/dev.db", Status: "ready", OK: true, Objects: 3, Records: 12}
	info.TestEnvironment = &config.TestEnvironment{
		User:  config.TestUserConfig{TimeZone: "UTC", Locale: "en_US", Language: "en_US", DefaultCurrencyISOCode: "USD"},
		Clock: config.TestClockConfig{Start: "2026-01-01T00:00:00Z"},
	}
	info.SalesforceBoundary = "no org connection"
	info.Advisories = []string{"upgrade soon"}
	info.Suggestions = []string{"glade test"}
	info.OrgSetup = []DoctorOrgSetup{{Kind: "feature", Feature: "Chatter", Reason: "used", YAML: "org:\n  features: [Chatter]"}}
	text := renderDoctor(t, info)
	for _, want := range []string{
		"Glade doctor", "Project", "Parser", "LWC tools", "/share/glade (ok)", "PDF", "built-in",
		"Apex default", "62.0", "Config", "glade.yml", "Namespace", "ns",
		"Local data", "dev .glade/dev.db (3 objects, 12 records)",
		"Test time zone", "UTC", "Test locale", "Test language", "Test currency", "USD", "Test clock start", "2026-01-01T00:00:00Z",
		"Runtime", "glade 1.2.3 · go1.x · linux/amd64", "Salesforce", "no org connection",
		"Org setup the project uses but glade.yml does not declare:", "  Chatter: used", "Add to glade.yml:",
		"Ready.", "Advisory:", "  upgrade soon", "Next:", "  glade test",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("doctor output missing %q:\n%s", want, text)
		}
	}
}

func TestWriteDoctorSetupStepsNeeded(t *testing.T) {
	info := healthyDoctorInfo()
	info.ConfigOK = false
	info.ConfigMissing = true
	info.ProjectOK = false
	info.ProjectStatus = ""
	info.ParserOK = false
	info.ParserStatus = "broken"
	info.ToolchainOK = false
	info.ToolchainPath = ""
	info.ToolchainStatus = "missing"
	info.Recovery = []string{"run glade init"}
	text := renderDoctor(t, info)
	for _, want := range []string{"project could not be loaded", "no glade.yml found", "broken", "missing", "Setup steps needed.", "Fix:", "  run glade init"} {
		if !strings.Contains(text, want) {
			t.Errorf("doctor output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Ready.") {
		t.Errorf("a failed check must not report Ready:\n%s", text)
	}
}

func TestWriteDoctorPropagatesWriteErrors(t *testing.T) {
	info := healthyDoctorInfo()
	info.Advisories = []string{"a"}
	info.Suggestions = []string{"s"}
	info.OrgSetup = []DoctorOrgSetup{{Kind: "recordType", Names: []string{"R"}, Reason: "r", Files: []string{"f"}}}
	failing := info
	failing.ConfigOK = false
	failing.Recovery = []string{"fix"}
	for _, subject := range []DoctorInfo{info, failing} {
		counter := &failAfterWriter{n: 1 << 20}
		if err := WriteDoctor(counter, subject); err != nil {
			t.Fatal(err)
		}
		writes := 1<<20 - counter.n
		for n := 0; n < writes; n++ {
			if err := WriteDoctor(&failAfterWriter{n: n}, subject); err == nil {
				t.Fatalf("write %d of %d: expected an error", n, writes)
			}
		}
	}
}

func TestDoctorValueHelpers(t *testing.T) {
	if !ParserStatusOK("ok (v1)") || ParserStatusOK("failed") || ParserStatusOK("") {
		t.Error("ParserStatusOK")
	}
	cfg := DoctorInfo{CWD: "/w", ConfigPath: "/w/glade.yml", ConfigStatus: "bad yaml"}
	if got := doctorConfigValue(cfg); got != "glade.yml (bad yaml)" {
		t.Errorf("config = %q", got)
	}
	cfg.ConfigPath = ""
	if got := doctorConfigValue(cfg); got != "bad yaml" {
		t.Errorf("config without path = %q", got)
	}
	cfg.ConfigOK = true
	cfg.ConfigPath = "/w/glade.yml"
	if got := doctorConfigValue(cfg); got != "glade.yml" {
		t.Errorf("ok config = %q", got)
	}
	if got := toolchainDoctorValue(DoctorInfo{ToolchainStatus: "ok"}); got != "ok" {
		t.Errorf("toolchain status only = %q", got)
	}
	if got := toolchainDoctorValue(DoctorInfo{ToolchainPath: "/p"}); got != "/p" {
		t.Errorf("toolchain path only = %q", got)
	}
	if got := doctorProjectValue(DoctorInfo{ProjectOK: true}); got != "project root found" {
		t.Errorf("project = %q", got)
	}
	if got := doctorProjectValue(DoctorInfo{ProjectStatus: "no sfdx-project.json"}); got != "no sfdx-project.json" {
		t.Errorf("failed project = %q", got)
	}
	if doctorSourceAPIValue(DoctorInfo{SourceAPIStatus: "old", SourceAPIVersion: "50.0"}) != "old" || doctorSourceAPIValue(DoctorInfo{SourceAPIVersion: "50.0"}) != "50.0" {
		t.Error("source API value")
	}
	data := func(status, detail string) DoctorInfo {
		return DoctorInfo{CWD: "/w", LocalData: &DoctorLocalData{Env: "dev", Path: "/w/db", Status: status, Detail: detail, Objects: 1, Records: 2}}
	}
	for _, tc := range []struct {
		info DoctorInfo
		want string
	}{
		{data("missing", ""), "dev db (not created)"},
		{data("ready", ""), "dev db (1 objects, 2 records)"},
		{data("mismatch", "v1 vs v2"), "dev db (v1 vs v2)"},
		{data("mismatch", ""), "dev db (schema mismatch)"},
		{data("other", "why"), "dev db (why)"},
		{data("other", ""), "dev db"},
		{DoctorInfo{}, ""},
	} {
		if got := doctorLocalDataValue(tc.info); got != tc.want {
			t.Errorf("doctorLocalDataValue = %q, want %q", got, tc.want)
		}
	}
}

func TestWriteDoctorOrgSetupVariants(t *testing.T) {
	var out bytes.Buffer
	if err := writeDoctorOrgSetup(&out, nil); err != nil || out.Len() != 0 {
		t.Fatalf("empty setup wrote %q (%v)", out.String(), err)
	}
	items := []DoctorOrgSetup{
		{Kind: "permissionSet", Names: []string{"A", "B"}, Reason: "assigned", YAML: "org:\n  permissionSets: [A, B]"},
		{Kind: "permissionSet", Names: []string{"A", "B"}, Reason: "assigned again", YAML: "org:\n  permissionSets: [A, B]"},
		{Kind: "role", Names: []string{"CEO"}, Reason: "owner role"},
		{Kind: "recordType", Names: []string{"Big"}, Reason: "used", Files: []string{"a.cls", "b.cls"}},
		{Kind: "scratchFeature", Feature: "Communities", Reason: "scratch", YAML: "features: [Communities]"},
		{Kind: "scratchFeature", Feature: "Odd", Reason: "scratch", YAML: "NOT MODELLED"},
		{Kind: "scratchFeature", Feature: "Plain", Reason: "scratch"},
		{Kind: "dependency", Names: []string{"pkg"}, Reason: "dep", YAML: "org:\n  dependencies: [pkg]"},
	}
	out.Reset()
	if err := writeDoctorOrgSetup(&out, items); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"  permission sets A, B: assigned", "  roles CEO: owner role", "    add matching Role metadata under roles/",
		"  record types Big: used", "    e.g. a.cls, b.cls", "    add matching metadata under objects/<object>/recordTypes/",
		"  scratch feature Communities: scratch", "    glade.yml line: org.features: [Communities]",
		"    glade.yml line: not modelled", "    glade.yml line: org.features: [Plain]",
		"  SFDX dependencies pkg: dep", "Add to glade.yml:",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("org setup missing %q:\n%s", want, text)
		}
	}
	if strings.Count(text, "permissionSets: [A, B]") != 1 {
		t.Errorf("identical YAML must be listed once:\n%s", text)
	}

	if got := orgFeaturesSuggestionLine("a: b\n  features: [X]"); got != "org.features: [X]" {
		t.Errorf("suggestion line = %q", got)
	}
	if orgFeaturesSuggestionLine("nothing") != "" {
		t.Error("no features line must give an empty suggestion")
	}
}
