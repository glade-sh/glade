package gladecli

import (
	"context"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
)

func TestDAPTestIndexLoaderCachesFrontend(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	restore := apextest.EnableDiskCacheForTesting()
	t.Cleanup(restore)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/SampleTest.cls"), `@isTest private class SampleTest { @isTest static void pass() {} }`)
	if _, _, _, _, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, dapLoadSeams{}, &dap.LaunchRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".glade", "semantic", "frontend.json")); err != nil {
		t.Fatalf("frontend snapshot missing: %v", err)
	}
}

func TestDAPTestIndexLoaderNoCachePolicy(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "1")
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/SampleTest.cls"), `@isTest private class SampleTest { @isTest static void pass() {} }`)
	if _, _, _, _, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, dapLoadSeams{}, &dap.LaunchRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".glade", "semantic", "frontend.json")); !os.IsNotExist(err) {
		t.Fatalf("unexpected frontend snapshot: %v", err)
	}
}

func TestDAPWarmTestIndexSkipsBuild(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	restore := apextest.EnableDiskCacheForTesting()
	t.Cleanup(restore)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/classes/SampleTest.cls"), `@isTest private class SampleTest { @isTest static void pass() {} }`)
	builds := 0
	seams := dapLoadSeams{beforeBuildFrontend: func(int) { builds++ }}
	if _, _, _, _, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, seams, &dap.LaunchRequest{}); err != nil {
		t.Fatal(err)
	}
	if builds != 1 {
		t.Fatalf("cold builds = %d", builds)
	}
	if _, _, _, _, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, seams, &dap.LaunchRequest{}); err != nil {
		t.Fatal(err)
	}
	if builds != 1 {
		t.Fatalf("warm access rebuilt index: %d builds", builds)
	}
}

func TestDAPColdLaunchPopulatesWarmIndex(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	restore := apextest.EnableDiskCacheForTesting()
	t.Cleanup(restore)
	for _, tc := range []struct {
		name    string
		request dap.LaunchRequest
	}{
		{"saved-test", dap.LaunchRequest{ClassName: "SampleTest", MethodName: "pass", AnonymousBody: "SampleTest.pass();"}},
		{"anonymous-insert", dap.LaunchRequest{AnonymousBody: "insert new Account(Name='warm'); Choice.check();"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_DATA_HOME", filepath.Join(root, "xdg"))
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/classes/SampleTest.cls"), `@isTest private class SampleTest { @isTest static void pass() { Choice.check(); } }`)
			choice := filepath.Join(root, "force-app/main/classes/Choice.cls")
			const source = `public class Choice {
				static String choose(String s) { return 's'; }
				static String choose(List<String> l) { return 'l'; }
				public static void check() { System.assertEquals('s', choose(true ? null : ('a' + 'b'))); }
			}`
			writeTestFile(t, choice, source)
			writeLabel := func(value string) {
				writeTestFile(t, filepath.Join(root, "force-app/main/labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>CacheProbe</fullName><language>en_US</language><protected>false</protected><shortDescription>Cache probe</shortDescription><value>`+value+`</value></labels></CustomLabels>`)
			}
			writeLabel("old")
			builds, compiles := 0, 0
			seams := dapLoadSeams{
				beforeBuildFrontend:  func(int) { builds++ },
				beforeCompileRuntime: func(int) { compiles++ },
			}
			previous := dapStartupLoader
			dapStartupLoader = func(ctx context.Context, root string, launch *dap.LaunchRequest) dapStartup {
				org, runtime, api, index, err := loadDAPStartupStateWithIndexAndSeams(ctx, root, seams, launch)
				return dapStartup{org: org, runtime: runtime, apiVersion: api, index: index, err: err}
			}
			t.Cleanup(func() { dapStartupLoader = previous })
			launch := func() {
				t.Helper()
				if _, err := runDAPLaunchForTest(t, root, tc.request); err != nil {
					t.Fatal(err)
				}
			}
			launch()
			if builds != 1 || compiles != 1 {
				t.Fatalf("cold launch: %d frontend builds, %d runtime compilations", builds, compiles)
			}
			launch()
			if builds != 1 || compiles != 1 {
				t.Fatalf("second identical launch: %d frontend builds, %d runtime compilations", builds-1, compiles-1)
			}
			// Edit after runtime validation but before the frontend captures its sources.
			seams.beforeLoad = func(int) { writeTestFile(t, choice, source+"\n") }
			launch()
			if compiles != 2 {
				t.Fatalf("an intervening source edit reused the stale runtime: %d compilations", compiles)
			}
			seams.beforeLoad = func(int) { writeLabel("new") }
			tc.request.AnonymousBody += " System.assertEquals('new', System.Label.CacheProbe);"
			launch()
			seams.beforeLoad = nil
			launch()
		})
	}
}

func TestDAPNamedLaunchRebuildsWhenWarmIndexSeesNewSidecar(t *testing.T) {
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	root := t.TempDir()
	writeTestProject(t, root)
	sidecar := filepath.Join(root, "force-app/main/classes/MathUtilTest.cls-meta.xml")
	writeVersion := func(version string) {
		writeTestFile(t, sidecar, "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
	}
	writeVersion("20.0")
	if _, _, _, err := loadDAPStartupState(root); err != nil {
		t.Fatal(err)
	}

	for _, changed := range []bool{false, true} {
		rebuilt := false
		_, runtime, _, index, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, dapLoadSeams{
			beforeLoad: func(int) {
				if changed {
					writeVersion("22.0")
				}
			},
			beforeCompileRuntime: func(int) { rebuilt = true },
		}, &dap.LaunchRequest{})
		if err != nil || index == nil || rebuilt != changed {
			t.Fatalf("sidecar changed=%t, rebuilt=%t, index present=%t, err=%v", changed, rebuilt, index != nil, err)
		}
		want := "20.0"
		if changed {
			want = "22.0"
		}
		found := false
		for _, class := range runtime.Classes {
			if class.Name == "MathUtilTest" {
				found = true
				if class.SavedAPIVersion != want {
					t.Fatalf("class saved API = %q, want %q", class.SavedAPIVersion, want)
				}
			}
		}
		if !found {
			t.Fatal("runtime omitted MathUtilTest")
		}
	}
}

func TestDAPWarmIndexMatchesRuntimeApex(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_DISABLE_DISK_CACHE", "")
	t.Cleanup(apextest.EnableDiskCacheForTesting())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"50.0"}`)
	path := filepath.Join(root, "force-app/main/classes/Probe.cls")
	const original = "public class Probe { public static String value() { return 'Text'; } }"
	writeTestFile(t, path, original)
	if _, _, _, err := loadDAPStartupState(root); err != nil {
		t.Fatal(err)
	}

	for _, named := range []bool{false, true} {
		if cache, err := readVerifiedDAPCache(root); err != nil || cache == nil {
			t.Fatalf("expected a verified warm cache before launch, cache present=%t, err=%v", cache != nil, err)
		}
		if err := os.Remove(filepath.Join(root, ".glade/semantic/frontend.json")); err != nil {
			t.Fatal(err)
		}
		launch := &dap.LaunchRequest{}
		if named {
			launch.ClassName, launch.MethodName = "Probe", "value"
		}
		loads := 0
		_, _, _, index, err := loadDAPStartupStateWithIndexAndSeams(t.Context(), root, dapLoadSeams{
			beforeFrontend: func(attempt int) {
				if attempt == 1 {
					loads++
					writeTestFile(t, path, "public class Probe { public static Integer value() { return 2; } }")
				}
			},
			afterFrontend: func(attempt int) {
				if attempt == 1 {
					writeTestFile(t, path, original)
				}
			},
		}, launch)
		if err != nil || index == nil {
			t.Fatalf("startup: index present=%t, err=%v", index != nil, err)
		}
		if loads != 1 {
			t.Fatal("warm path was not exercised")
		}
		if digest, ok := index.SourceDigest(path); !ok || digest != sha256.Sum256([]byte(original)) {
			t.Fatal("warm index used Apex from a different generation")
		}
	}
}
