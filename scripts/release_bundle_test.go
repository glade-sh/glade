package scripts

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReleaseBundleAddsArchiveJavaScriptComponentsToSBOM(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "glade.tar.gz")
	vsix := releaseBundleVSIX(t)
	writeReleaseBundleArchive(t, archive, map[string][]byte{
		"LICENSE": []byte("Glade license\n"),
		"NOTICE":  []byte("Glade\nCopyright 2026 Matt Simonis\n"),
		"share/glade/third_party/lwc/package.json":                                []byte(`{"dependencies":{"@babel/parser":"7.0.0","@lwc/compiler":"8.0.0"}}`),
		"share/glade/third_party/lwc/node_modules/@babel/parser/package.json":     []byte(`{"name":"@babel/parser","version":"7.0.0","license":"MIT"}`),
		"share/glade/third_party/lwc/node_modules/@babel/parser/lib/package.json": []byte(`{"private":true}`),
		"share/glade/third_party/lwc/node_modules/@lwc/compiler/package.json":     []byte(`{"name":"@lwc/compiler","version":"8.0.0","license":"MIT"}`),
		"share/glade/editor/vscode-glade.vsix":                                    vsix,
	})
	sbom := filepath.Join(root, "glade.sbom.json")
	writeReleaseFixtureFile(t, sbom, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[]}`)
	writeReleaseFixtureFile(t, filepath.Join(root, "package-lock.json"), `{"packages":{"node_modules/vscode-languageclient":{"version":"999.0.0"}}}`)

	cmd := exec.Command("python3", "release-bundle.py", "sbom", archive, sbom)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("extend SBOM: %v\n%s", err, out)
	}
	var document struct {
		Components []struct {
			Name       string `json:"name"`
			PURL       string `json:"purl"`
			Properties []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"properties"`
		} `json:"components"`
	}
	if err := json.Unmarshal(mustReadFile(t, sbom), &document); err != nil {
		t.Fatalf("parse extended SBOM: %v", err)
	}
	components := make(map[string]struct {
		PURL string
		Path string
	})
	for _, component := range document.Components {
		for _, property := range component.Properties {
			if property.Name == "glade:archive-path" {
				components[component.Name] = struct{ PURL, Path string }{component.PURL, property.Value}
			}
		}
	}
	for name, want := range map[string]struct{ PURL, Path string }{
		"@babel/parser":         {"pkg:npm/%40babel/parser@7.0.0", "share/glade/third_party/lwc/node_modules/@babel/parser/package.json"},
		"@lwc/compiler":         {"pkg:npm/%40lwc/compiler@8.0.0", "share/glade/third_party/lwc/node_modules/@lwc/compiler/package.json"},
		"vscode-languageclient": {"pkg:npm/vscode-languageclient@10.1.0", "share/glade/editor/vscode-glade.vsix!/extension/out/bundled-dependencies.json"},
	} {
		if got := components[name]; got != want {
			t.Fatalf("component %s = %#v, want %#v", name, got, want)
		}
	}
	if _, found := components["dev-only"]; found {
		t.Fatal("SBOM included a lockfile-only development dependency")
	}
}

func TestReleaseBundleResolvesPackagedLicenseFile(t *testing.T) {
	const pkg = "share/glade/third_party/lwc/node_modules/example/"
	const terms = "Example terms of use\n\nWith attribution.\n"
	for _, tc := range []struct {
		name, reference, contents, wantError string
	}{
		{"custom license", "legal/Terms of Use.txt", terms, ""},
		{"seeded component", "legal/Terms of Use.txt", terms, ""},
		{"missing file", "other.txt", terms, "missing license file"},
		{"empty file", "legal/Terms of Use.txt", " \n", "empty license file"},
		{"outside package", "../other/LICENSE", terms, "unsafe license reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			archive := filepath.Join(root, "glade.tar.gz")
			writeReleaseBundleArchive(t, archive, map[string][]byte{
				"LICENSE": []byte("Project license"),
				"NOTICE":  []byte("Project notice"),
				"share/glade/third_party/lwc/package.json": []byte(`{"dependencies":{"example":"1.0.0"}}`),
				pkg + "package.json":                       []byte(fmt.Sprintf(`{"name":"example","version":"1.0.0","license":"SEE LICENSE IN %s"}`, tc.reference)),
				pkg + "legal/Terms of Use.txt":             []byte(tc.contents),
			})
			sbom := filepath.Join(root, "glade.sbom.json")
			seed := "[]"
			if tc.name == "seeded component" {
				seed = `[{"type":"library","name":"example","version":"1.0.0","purl":"pkg:npm/example@1.0.0","licenses":[{"license":{"name":"SEE LICENSE IN other.txt"}}]}]`
			}
			writeReleaseFixtureFile(t, sbom, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":`+seed+"}")
			out, err := exec.Command("python3", "release-bundle.py", "sbom", archive, sbom).CombinedOutput()
			if tc.wantError != "" {
				if err == nil || !strings.Contains(string(out), tc.wantError) {
					t.Fatalf("expected %q, got %v\n%s", tc.wantError, err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("generate SBOM: %v\n%s", err, out)
			}
			var doc struct {
				Components []struct {
					PURL     string
					Licenses []struct {
						License struct {
							Name string
							Text struct{ ContentType, Content string }
						}
					}
				}
			}
			if err := json.Unmarshal(mustReadFile(t, sbom), &doc); err != nil {
				t.Fatal(err)
			}
			if len(doc.Components) != 1 || doc.Components[0].PURL != "pkg:npm/example@1.0.0" || len(doc.Components[0].Licenses) != 1 {
				t.Fatalf("unexpected inventory: %+v", doc)
			}
			license := doc.Components[0].Licenses[0].License
			if !strings.HasPrefix(license.Name, "LicenseRef-") || license.Text.ContentType != "text/plain" || license.Text.Content != terms {
				t.Fatalf("unexpected license: %+v", license)
			}
		})
	}
}

func TestReleaseBundleMergesPackagedLicenseEvidence(t *testing.T) {
	const purl = "pkg:npm/example@1.0.0"
	const pkg = "share/glade/third_party/lwc/node_modules/example/"
	const nested = "share/glade/third_party/lwc/node_modules/parent/node_modules/example/"
	const terms = "Example terms of use\n"
	const mit = `{"license":{"acknowledgement":"concluded","bom-ref":"mit-license","id":"MIT"}}`
	const expression = `{"acknowledgement":"concluded","bom-ref":"expression-license","expression":"MIT OR Apache-2.0"}`
	const priorEvidence = `{"license":{"id":"Apache-2.0"}}`
	const observedExpression = `{"expression":"Apache-2.0 OR BSD-3-Clause"}`

	for _, tc := range []struct {
		name, specVersion, seededChoice, seededEvidence, nestedTerms, wantError string
		archiveInLicenses, declared                                             bool
	}{
		{name: "seeded concluded license", seededChoice: mit, seededEvidence: priorEvidence},
		{name: "seeded SPDX expression", seededChoice: expression, seededEvidence: priorEvidence},
		{name: "seeded SPDX evidence", seededChoice: mit, seededEvidence: observedExpression, archiveInLicenses: true, declared: true},
		{name: "CycloneDX 1.3 SPDX expressions", specVersion: "1.3", seededChoice: `{"expression":"MIT OR Apache-2.0"}`, seededEvidence: observedExpression},
		{name: "CycloneDX 1.4 SPDX evidence", specVersion: "1.4", seededChoice: `{"license":{"id":"MIT"}}`, seededEvidence: observedExpression},
		{name: "CycloneDX 1.5 SPDX evidence", specVersion: "1.5", seededChoice: `{"license":{"id":"MIT"}}`, seededEvidence: observedExpression, archiveInLicenses: true},
		{name: "two seeded SPDX expressions", seededChoice: expression, seededEvidence: observedExpression, wantError: "component and evidence licenses both contain SPDX expressions"},
		{name: "CycloneDX 1.7 SPDX expressions", specVersion: "1.7", seededChoice: expression, seededEvidence: observedExpression},
		{name: "identical archive evidence", nestedTerms: terms},
		{name: "conflicting archive evidence", nestedTerms: "Different terms\n", wantError: "conflicting archive license evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			archive := filepath.Join(root, "glade.tar.gz")
			manifest := []byte(`{"name":"example","version":"1.0.0","license":"SEE LICENSE IN LICENSE.txt"}`)
			files := map[string][]byte{
				"LICENSE": []byte("Project license"),
				"NOTICE":  []byte("Project notice"),
				"share/glade/third_party/lwc/package.json": []byte(`{"dependencies":{"example":"1.0.0"}}`),
				pkg + "package.json":                       manifest,
				pkg + "LICENSE.txt":                        []byte(terms),
			}
			if tc.nestedTerms != "" {
				files[nested+"package.json"] = manifest
				files[nested+"LICENSE.txt"] = []byte(tc.nestedTerms)
			}
			writeReleaseBundleArchive(t, archive, files)

			sbom := filepath.Join(root, "glade.sbom.json")
			specVersion := tc.specVersion
			if specVersion == "" {
				specVersion = "1.6"
			}
			documentHeader := `{"bomFormat":"CycloneDX","specVersion":"` + specVersion + `","version":1,"components":`
			seed := documentHeader + `[]}`
			if tc.seededChoice != "" {
				seed = documentHeader + `[{"type":"library","name":"example","version":"1.0.0","purl":"` + purl +
					`","bom-ref":"example-component","licenses":[` + tc.seededChoice + `],"evidence":{"licenses":[` + tc.seededEvidence + `]}}]}`
			}
			writeReleaseFixtureFile(t, sbom, seed)
			generate := func() ([]byte, error) {
				return exec.Command("python3", "release-bundle.py", "sbom", archive, sbom).CombinedOutput()
			}
			out, err := generate()
			if tc.wantError != "" {
				if err == nil {
					t.Fatalf("SBOM generation succeeded, want %q", tc.wantError)
				}
				wantDetails := []string{tc.wantError, purl}
				if tc.nestedTerms != "" {
					wantDetails = append(wantDetails, pkg+"package.json", nested+"package.json")
				}
				for _, want := range wantDetails {
					if !strings.Contains(string(out), want) {
						t.Errorf("conflict diagnostic missing %q: %s", want, out)
					}
				}
				if got := string(mustReadFile(t, sbom)); got != seed {
					t.Fatal("failed generation modified the input SBOM")
				}
				return
			}
			if err != nil {
				t.Fatalf("generate SBOM: %v\n%s", err, out)
			}

			output := mustReadFile(t, sbom)
			var document struct {
				Components []struct {
					PURL     string
					BOMRef   string `json:"bom-ref"`
					Licenses []json.RawMessage
					Evidence struct{ Licenses []json.RawMessage }
				}
			}
			if err := json.Unmarshal(output, &document); err != nil {
				t.Fatal(err)
			}
			if len(document.Components) != 1 || document.Components[0].PURL != purl {
				t.Fatalf("unexpected inventory: %+v", document)
			}
			component := document.Components[0]
			assertChoice := func(got json.RawMessage, want string) {
				t.Helper()
				var actual, expected map[string]any
				if err := json.Unmarshal(got, &actual); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(want), &expected); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(actual, expected) {
					t.Fatalf("license choice = %s, want %s", got, want)
				}
			}
			wantAttachment := fmt.Sprintf(`{"license":{"name":"LicenseRef-%x","text":{"contentType":"text/plain","content":%q}}}`, sha256.Sum256([]byte(terms)), terms)
			if tc.seededChoice != "" {
				licenseCount, evidenceCount := 1, 2
				if tc.archiveInLicenses {
					licenseCount, evidenceCount = 2, 1
				}
				if component.BOMRef != "example-component" || len(component.Licenses) != licenseCount || len(component.Evidence.Licenses) != evidenceCount {
					t.Fatalf("unexpected seeded component: %s", output)
				}
				assertChoice(component.Licenses[0], tc.seededChoice)
				assertChoice(component.Evidence.Licenses[0], tc.seededEvidence)
				if tc.archiveInLicenses {
					if tc.declared {
						wantAttachment = strings.Replace(wantAttachment, `{"license":{`, `{"license":{"acknowledgement":"declared",`, 1)
					}
					assertChoice(component.Licenses[1], wantAttachment)
				} else {
					assertChoice(component.Evidence.Licenses[1], wantAttachment)
				}
			} else {
				if len(component.Licenses) != 1 {
					t.Fatalf("unexpected licenses: %s", output)
				}
				assertChoice(component.Licenses[0], wantAttachment)
			}
			if out, err := generate(); err != nil {
				t.Fatalf("rerun SBOM: %v\n%s", err, out)
			}
			if !bytes.Equal(mustReadFile(t, sbom), output) {
				t.Fatal("rerunning SBOM generation changed its license evidence")
			}
		})
	}
}

func TestReleaseBundleWritesSBOMFromSourceAndPackagedLocks(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "glade.tar.gz")
	const lwcLock = `{"packages":{"":{},"node_modules/@lwc/compiler":{"version":"9.4.3"}}}`
	const vsixLockPath = "contrib/vscode-glade/package-lock.json"
	const vsixLock = `{"packages":{"":{},"node_modules/vscode-languageclient":{"version":"10.1.0"},"node_modules/dev-only":{"version":"1.0.0","dev":true}}}`
	const designSystemPath = "share/glade/lwcruntime/src/slds/design-system/package.json"
	const designSystem2 = "share/glade/lwcruntime/src/slds/design-system-2/"
	files := map[string][]byte{
		"LICENSE": []byte("Glade license\n"),
		"NOTICE":  []byte("Glade notice\n"),
		"THIRD_PARTY_NOTICES/NOTICE-MANIFEST.json": []byte(`{"components":[
			{"kind":"module-cache","module":"github.com/muesli/termenv","version":"v0.16.0"},
			{"kind":"vendored","module":"github.com/glade-sh/apex-parser","version":"v0.1.0","replacement":{"path":"third_party/glade-apex-parser"}},
			{"kind":"replacement","module":"example.com/replaced","version":"v1.0.0","replacement":{"module":"example.com/actual","version":"v1.5.0"}}
		]}`),
		"share/glade/third_party/lwc/package.json":                            []byte(`{"dependencies":{"@lwc/compiler":"9.4.3"}}`),
		"share/glade/third_party/lwc/package-lock.json":                       []byte(lwcLock),
		"share/glade/third_party/lwc/node_modules/@lwc/compiler/package.json": []byte(`{"name":"@lwc/compiler","version":"9.4.3","license":"MIT"}`),
		"share/glade/editor/vscode-glade.vsix":                                releaseBundleVSIX(t),
		designSystemPath:                                                      []byte(`{"name":"@salesforce-ux/design-system","version":"2.30.4","license":"BSD-3-Clause"}`),
		designSystem2 + "package.json":                                        []byte(`{"name":"@salesforce-ux/design-system-2","version":"2.0.2","license":"SEE LICENSE IN LICENSE.txt"}`),
		designSystem2 + "LICENSE.txt":                                         []byte("Design system terms\n"),
	}
	writeReleaseBundleArchive(t, archive, files)
	writeReleaseFixtureFile(t, filepath.Join(root, "go.mod"), `module example.com/glade

go 1.26.0

require (
	github.com/erikgeiser/coninput v0.0.1
	github.com/muesli/termenv v0.16.0
	github.com/glade-sh/apex-parser v0.1.0
	example.com/replaced v1.0.0
)

replace github.com/glade-sh/apex-parser => ./third_party/glade-apex-parser
replace example.com/replaced => example.com/actual v1.5.0
`)
	writeReleaseFixtureFile(t, filepath.Join(root, "third_party/lwc/package-lock.json"), lwcLock)
	writeReleaseFixtureFile(t, filepath.Join(root, vsixLockPath), vsixLock)
	writeReleaseFixtureFile(t, filepath.Join(root, "internal/playground/web/package-lock.json"), `{"packages":{
		"":{},
		"node_modules/react":{"version":"19.2.6","license":"MIT"},
		"node_modules/tailwindcss":{"version":"4.3.0","dev":true,"license":"MIT"},
		"node_modules/rolldown":{"version":"1.2.19","dev":true,"license":"MIT"},
		"node_modules/@rolldown/binding-linux-x64-gnu":{"version":"1.2.19","dev":true,"optional":true},
		"node_modules/@types/react":{"version":"19.2.15","devOptional":true,"dependencies":{"csstype":"^3.2.2"}},
		"node_modules/@types/react-dom":{"version":"19.2.3","devOptional":true},
		"node_modules/csstype":{"version":"3.2.3","devOptional":true},
		"node_modules/test-tool":{"version":"2.0.0","dev":true}
	}}`)
	writeReleaseFixtureFile(t, filepath.Join(root, "lwcruntime/package-lock.json"), `{"packages":{"":{},"node_modules/@salesforce-ux/design-system":{"version":"2.30.4","dev":true},"node_modules/@salesforce-ux/design-system-2":{"version":"2.0.2","dev":true},"node_modules/esbuild":{"version":"0.28.1","dev":true}}}`)

	generate := func(t *testing.T, sbom string) ([]byte, error) {
		t.Helper()
		return exec.Command("python3", "release-bundle.py", "sbom", archive, sbom, "--source-root", root, "--version", "v1.2.3").CombinedOutput()
	}
	assertInventory := func(t *testing.T, sbom, applicationVersion, linkedPURL, parserPURL string) {
		t.Helper()
		var document struct {
			BOMFormat   string `json:"bomFormat"`
			SpecVersion string `json:"specVersion"`
			Metadata    struct {
				Component struct {
					Name    string `json:"name"`
					Version string `json:"version"`
				} `json:"component"`
			} `json:"metadata"`
			Components []struct {
				PURL       string `json:"purl"`
				Properties []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"properties"`
			} `json:"components"`
		}
		if err := json.Unmarshal(mustReadFile(t, sbom), &document); err != nil {
			t.Fatal(err)
		}
		if document.BOMFormat != "CycloneDX" || document.SpecVersion != "1.6" {
			t.Fatalf("unexpected SBOM format %s %s", document.BOMFormat, document.SpecVersion)
		}
		application := document.Metadata.Component
		if application.Name != "example.com/glade" || application.Version != applicationVersion {
			t.Fatalf("unexpected SBOM application %#v", application)
		}
		want := map[string]struct{ name, value string }{
			linkedPURL:                                       {"glade:archive-path", "THIRD_PARTY_NOTICES/NOTICE-MANIFEST.json"},
			parserPURL:                                       {"glade:go-mod-local-replacement", "third_party/glade-apex-parser"},
			"pkg:golang/example.com/actual@v1.5.0":           {"glade:go-mod-required", "example.com/replaced@v1.0.0"},
			"pkg:npm/%40lwc/compiler@9.4.3":                  {"glade:lockfile-path", "third_party/lwc/package-lock.json"},
			"pkg:npm/vscode-languageclient@10.1.0":           {"glade:lockfile-path", vsixLockPath},
			"pkg:npm/react@19.2.6":                           {"glade:lockfile-path", "internal/playground/web/package-lock.json"},
			"pkg:npm/rolldown@1.2.19":                        {"glade:lockfile-path", "internal/playground/web/package-lock.json"},
			"pkg:npm/tailwindcss@4.3.0":                      {"glade:lockfile-path", "internal/playground/web/package-lock.json"},
			"pkg:npm/%40salesforce-ux/design-system@2.30.4":  {"glade:archive-path", designSystemPath},
			"pkg:npm/%40salesforce-ux/design-system-2@2.0.2": {"glade:archive-path", designSystem2 + "package.json"},
		}
		for _, component := range document.Components {
			property, ok := want[component.PURL]
			if !ok {
				t.Fatalf("unexpected or duplicate component %s", component.PURL)
			}
			found := false
			for _, actual := range component.Properties {
				found = found || (actual.Name == property.name && actual.Value == property.value)
			}
			if !found {
				t.Errorf("component %s misses provenance property %#v", component.PURL, property)
			}
			delete(want, component.PURL)
		}
		if len(want) != 0 {
			t.Fatalf("missing components: %v", want)
		}
	}

	t.Run("new CycloneDX document", func(t *testing.T) {
		sbom := filepath.Join(t.TempDir(), "glade.sbom.json")
		if out, err := generate(t, sbom); err != nil {
			t.Fatalf("generate SBOM: %v\n%s", err, out)
		}
		assertInventory(t, sbom, "v1.2.3", "pkg:golang/github.com/muesli/termenv@v0.16.0", "pkg:golang/github.com/glade-sh/apex-parser@v0.1.0")
	})
	t.Run("seeded CycloneDX document", func(t *testing.T) {
		const parserPURL = "pkg:golang/./third_party/glade-apex-parser@(devel)?goarch=amd64&goos=linux&type=module"
		const linkedPURL = "pkg:golang/github.com/muesli/termenv@v0.16.0?goarch=amd64&goos=linux&type=module"
		sbom := filepath.Join(t.TempDir(), "glade.sbom.json")
		writeReleaseFixtureFile(t, sbom, `{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":{"component":{"type":"application","name":"example.com/glade","version":"linked"}},"components":[
            {"type":"library","name":"github.com/muesli/termenv","version":"v0.16.0","purl":"`+linkedPURL+`","bom-ref":"linked-bin-ref"},
            {"type":"library","name":"./third_party/glade-apex-parser","version":"(devel)","purl":"`+parserPURL+`","bom-ref":"parser-ref"}
        ]}`)
		if out, err := generate(t, sbom); err != nil {
			t.Fatalf("extend SBOM: %v\n%s", err, out)
		}
		assertInventory(t, sbom, "linked", linkedPURL, parserPURL)
		output := mustReadFile(t, sbom)
		if !bytes.Contains(output, []byte(`"bom-ref": "linked-bin-ref"`)) || !bytes.Contains(output, []byte(`"bom-ref": "parser-ref"`)) {
			t.Fatal("extend SBOM discarded linked-binary component evidence")
		}
	})
	t.Run("packaged npm version mismatch", func(t *testing.T) {
		sbom := filepath.Join(t.TempDir(), "glade.sbom.json")
		writeReleaseFixtureFile(t, filepath.Join(root, vsixLockPath), strings.Replace(vsixLock, "10.1.0", "10.2.0", 1))
		out, err := generate(t, sbom)
		if err == nil || !strings.Contains(string(out), "vscode-languageclient@10.1.0 does not match "+vsixLockPath) {
			t.Fatalf("SBOM accepted a packaged dependency with a different locked version: %v\n%s", err, out)
		}
		if _, err := os.Stat(sbom); !os.IsNotExist(err) {
			t.Fatalf("failed SBOM generation left output: %v", err)
		}
	})
}

func TestReleaseBundleArchiveLicenseSources(t *testing.T) {
	fixture := filepath.Join("internal", "apextest", "testdata", "conformance", "g2p_archive_licenses", "probe.py")
	cmd := exec.Command("python3", fixture)
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("archive license controls: %v\n%s", err, out)
	}
}

func TestReleaseBundleRejectsMixedPackagedLicenses(t *testing.T) {
	const lwc = "share/glade/third_party/lwc/"
	const direct = "node_modules/example/"
	const nested = "node_modules/parent/node_modules/example/"
	const lock = `{"packages":{"":{},"node_modules/example":{"version":"1.0.0"},"node_modules/parent/node_modules/example":{"version":"1.0.0"}}}`
	const mit = `{"name":"example","version":"1.0.0","license":"MIT"}`
	const gpl = `{"name":"example","version":"1.0.0","license":"GPL-3.0-only"}`
	const file = `{"name":"example","version":"1.0.0","license":"SEE LICENSE IN LICENSE.txt"}`

	for _, tc := range []struct {
		name, directManifest, nestedManifest, licensePath string
	}{
		{"file-backed copy first", file, mit, direct},
		{"named license first", mit, file, nested},
		{"different named licenses", mit, gpl, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeReleaseFixtureFile(t, filepath.Join(root, "go.mod"), "module example.com/glade\n")
			writeReleaseFixtureFile(t, filepath.Join(root, "third_party/lwc/package-lock.json"), lock)
			writeReleaseFixtureFile(t, filepath.Join(root, "internal/playground/web/package-lock.json"), `{"packages":{"":{}}}`)
			archive := filepath.Join(root, "glade.tar.gz")
			files := map[string][]byte{
				"LICENSE": []byte("Project license"),
				"NOTICE":  []byte("Project notice"),
				"THIRD_PARTY_NOTICES/NOTICE-MANIFEST.json": []byte(`{"components":[]}`),
				lwc + "package.json":                       []byte(`{"dependencies":{"example":"1.0.0"}}`),
				lwc + "package-lock.json":                  []byte(lock),
				lwc + direct + "package.json":              []byte(tc.directManifest),
				lwc + nested + "package.json":              []byte(tc.nestedManifest),
			}
			if tc.licensePath != "" {
				files[lwc+tc.licensePath+"LICENSE.txt"] = []byte("Example terms of use\n")
			}
			writeReleaseBundleArchive(t, archive, files)
			assertConflict := func(t *testing.T, sbom string, options ...string) {
				t.Helper()
				args := append([]string{"release-bundle.py", "sbom", archive, sbom}, options...)
				out, err := exec.Command("python3", args...).CombinedOutput()
				if err == nil {
					t.Fatalf("SBOM accepted mixed declarations: %s", mustReadFile(t, sbom))
				}
				for _, want := range []string{"conflicting archive license evidence for pkg:npm/example@1.0.0", lwc + direct + "package.json", lwc + nested + "package.json"} {
					if !strings.Contains(string(out), want) {
						t.Errorf("conflict diagnostic missing %q: %s", want, out)
					}
				}
			}
			t.Run("source-backed", func(t *testing.T) {
				sbom := filepath.Join(t.TempDir(), "glade.sbom.json")
				assertConflict(t, sbom, "--source-root", root)
				if _, err := os.Stat(sbom); !os.IsNotExist(err) {
					t.Fatalf("failed SBOM generation left output: %v", err)
				}
			})
			t.Run("archive-only", func(t *testing.T) {
				sbom := filepath.Join(t.TempDir(), "glade.sbom.json")
				const seed = `{"bomFormat":"CycloneDX","specVersion":"1.6","version":1,"components":[]}`
				writeReleaseFixtureFile(t, sbom, seed)
				assertConflict(t, sbom)
				if got := string(mustReadFile(t, sbom)); got != seed {
					t.Fatal("failed generation modified the input SBOM")
				}
			})
		})
	}
}

func TestReleaseBundleRejectsUnboundVSIXEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		vsix func(*testing.T) []byte
		want string
	}{
		{name: "missing-extension", vsix: func(t *testing.T) []byte { return releaseBundleVSIXWith(t, false, "") }, want: "missing bundled dependency evidence"},
		{name: "hash-mismatch", vsix: func(t *testing.T) []byte {
			return releaseBundleVSIXWith(t, true, "0000000000000000000000000000000000000000000000000000000000000000")
		}, want: "does not match extension.js"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			archive := filepath.Join(root, "glade.tar.gz")
			writeReleaseBundleArchive(t, archive, map[string][]byte{
				"LICENSE": []byte("Glade license\n"),
				"NOTICE":  []byte("Glade\nCopyright 2026 Matt Simonis\n"),
				"share/glade/third_party/lwc/package.json":                            []byte(`{"dependencies":{"@babel/parser":"7.0.0"}}`),
				"share/glade/third_party/lwc/node_modules/@babel/parser/package.json": []byte(`{"name":"@babel/parser","version":"7.0.0","license":"MIT"}`),
				"share/glade/editor/vscode-glade.vsix":                                tc.vsix(t),
			})
			sbom := filepath.Join(root, "glade.sbom.json")
			writeReleaseFixtureFile(t, sbom, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[]}`)
			cmd := exec.Command("python3", "release-bundle.py", "sbom", archive, sbom)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.want) {
				t.Fatalf("SBOM evidence rejection = err %v, output %s; want %q", err, out, tc.want)
			}
		})
	}
}

func TestReleaseBundleRejectsMissingProjectNotices(t *testing.T) {
	for _, tc := range []struct {
		name          string
		archiveNotice bool
		vsix          []byte
		want          string
	}{
		{name: "archive", vsix: releaseBundleVSIX(t), want: "archive is missing NOTICE"},
		{name: "vsix", archiveNotice: true, vsix: releaseBundleVSIXWithoutProjectNotice(t), want: "VSIX is missing extension/NOTICE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			archive := filepath.Join(root, "glade.tar.gz")
			files := map[string][]byte{
				"LICENSE": []byte("Glade license\n"),
				"share/glade/third_party/lwc/package.json":                            []byte(`{"dependencies":{"@babel/parser":"7.0.0"}}`),
				"share/glade/third_party/lwc/node_modules/@babel/parser/package.json": []byte(`{"name":"@babel/parser","version":"7.0.0","license":"MIT"}`),
				"share/glade/editor/vscode-glade.vsix":                                tc.vsix,
			}
			if tc.archiveNotice {
				files["NOTICE"] = []byte("Glade\nCopyright 2026 Matt Simonis\n")
			}
			writeReleaseBundleArchive(t, archive, files)
			sbom := filepath.Join(root, "glade.sbom.json")
			writeReleaseFixtureFile(t, sbom, `{"bomFormat":"CycloneDX","specVersion":"1.6","components":[]}`)
			cmd := exec.Command("python3", "release-bundle.py", "sbom", archive, sbom)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.want) {
				t.Fatalf("project notice rejection = err %v, output %s; want %q", err, out, tc.want)
			}
		})
	}
}

func releaseBundleVSIX(t *testing.T) []byte {
	return releaseBundleVSIXFixture(t, true, "", true)
}

func releaseBundleVSIXWith(t *testing.T, includeBundle bool, hashOverride string) []byte {
	return releaseBundleVSIXFixture(t, includeBundle, hashOverride, true)
}

func releaseBundleVSIXWithoutProjectNotice(t *testing.T) []byte {
	return releaseBundleVSIXFixture(t, true, "", false)
}

func releaseBundleVSIXFixture(t *testing.T, includeBundle bool, hashOverride string, includeNotice bool) []byte {
	t.Helper()
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	bundle := []byte("actual extension bundle\n")
	bundleHash := sha256.Sum256(bundle)
	if hashOverride != "" {
		bundleHash = [sha256.Size]byte{}
	}
	files := map[string]string{
		"extension/LICENSE.txt":                   "extension license\n",
		"extension/out/extension.meta.json":       `{"outputs":{"out/extension.js":{"inputs":{"node_modules/vscode-languageclient/lib/node/main.js":{"bytesInOutput":12},"node_modules/dev-only/index.js":{"bytesInOutput":0}}}}}`,
		"extension/out/bundled-dependencies.json": fmt.Sprintf(`{"schemaVersion":1,"bundle":{"path":"out/extension.js","sha256":"%x"},"packages":[{"name":"vscode-languageclient","version":"10.1.0","license":"MIT","packagePath":"node_modules/vscode-languageclient","noticeFiles":["License.txt"]}]}`, bundleHash),
		"extension/out/THIRD_PARTY_NOTICES.txt":   "vscode-languageclient@10.1.0\n--- License.txt ---\nMIT notice\n",
	}
	if includeNotice {
		files["extension/NOTICE"] = "Glade\nCopyright 2026 Matt Simonis\n"
	}
	if includeBundle {
		files["extension/out/extension.js"] = string(bundle)
	}
	for name, body := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func writeReleaseBundleArchive(t *testing.T, archive string, files map[string][]byte) {
	t.Helper()
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, body := range files {
		if err := tarWriter.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseBundleResumesWithoutChangingUploadedBytes(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "dist")
	writeReleaseFixtureFile(t, filepath.Join(source, "index.json"), "release index\n")
	bundle := filepath.Join(root, "release.tar.gz")
	f, err := os.Create(bundle)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	gz.Header.ModTime = time.Unix(100, 0)
	tw := tar.NewWriter(gz)
	body := []byte("release index\n")
	if err := tw.WriteHeader(&tar.Header{Name: "./index.json", Mode: 0o644, Size: int64(len(body)), ModTime: time.Unix(100, 0)}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	original := string(mustReadFile(t, bundle))
	cmd := exec.Command("python3", "release-bundle.py", source, bundle)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("resume: %v\n%s", err, out)
	}
	if string(mustReadFile(t, bundle)) != original {
		t.Fatal("resume changed uploaded bundle bytes")
	}
	writeReleaseFixtureFile(t, filepath.Join(source, "index.json"), "different release\n")
	cmd = exec.Command("python3", "release-bundle.py", source, bundle)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("accepted changed payload: %s", out)
	}
	if string(mustReadFile(t, bundle)) != original {
		t.Fatal("rejection changed uploaded bundle bytes")
	}
}

func TestReleaseBundleIgnoresSourceTimestamps(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "dist")
	file := filepath.Join(source, "v1.2.3", "release-manifest.json")
	writeReleaseFixtureFile(t, file, "{}\n")
	first, second := filepath.Join(root, "first.tar.gz"), filepath.Join(root, "second.tar.gz")
	for i, output := range []string{first, second} {
		stamp := time.Unix(int64(i+1), 0)
		if err := os.Chtimes(file, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("python3", "release-bundle.py", source, output)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("bundle: %v\n%s", err, out)
		}
	}
	if string(mustReadFile(t, first)) != string(mustReadFile(t, second)) {
		t.Fatal("bundle depends on source timestamps")
	}
}
