package gladehome

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestVerifyLWCToolchainPreparation(t *testing.T) {
	const current, legacy = "prepare-lwc-shared.mjs", "apply-lwc-shared-api67.mjs"
	type preparationCase struct {
		name       string
		hook       string   // script named by the postinstall hook, if any
		present    []string // script files in the tree
		checkErr   error
		wantScript string // script passed to the check
		wantErr    string
	}
	cases := []preparationCase{
		{name: "no hook and no script"},
		{name: "no hook uses legacy script", present: []string{legacy}, wantScript: legacy},
		{name: "no hook prefers current script", present: []string{legacy, current}, wantScript: current},
		// A declared hook is authoritative: a leftover script never stands in for it.
		{name: "current hook with only legacy script", hook: current, present: []string{legacy}, wantErr: "script missing"},
		{name: "current hook with both scripts", hook: current, present: []string{legacy, current}, wantScript: current},
		{name: "legacy hook with both scripts", hook: legacy, present: []string{legacy, current}, wantScript: legacy},
	}
	// The current script and the earlier API 67-only script must both be checked.
	for _, scriptName := range []string{current, legacy} {
		cases = append(cases,
			preparationCase{name: scriptName + "/missing script", hook: scriptName, wantErr: "script missing"},
			preparationCase{name: scriptName + "/prepared", hook: scriptName, present: []string{scriptName}, wantScript: scriptName},
			preparationCase{name: scriptName + "/unprepared", hook: scriptName, present: []string{scriptName}, checkErr: errors.New("preimage requires preparation"), wantScript: scriptName, wantErr: "not prepared"},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			toolchain := filepath.Join(root, "third_party", "lwc")
			if err := os.MkdirAll(filepath.Join(toolchain, "scripts"), 0o755); err != nil {
				t.Fatal(err)
			}
			pkg := `{"scripts":{}}`
			if tc.hook != "" {
				pkg = `{"scripts":{"postinstall":"node scripts/` + tc.hook + `"}}`
			}
			if err := os.WriteFile(filepath.Join(toolchain, "package.json"), []byte(pkg), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, name := range tc.present {
				if err := os.WriteFile(filepath.Join(toolchain, "scripts", name), []byte("// owned fixture\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var checked []string
			err := verifyLWCToolchainPreparation(root, func(gotScript, gotRoot string) error {
				checked = append(checked, gotScript)
				if gotRoot != toolchain {
					t.Fatalf("wrong preparation root: %s", gotRoot)
				}
				return tc.checkErr
			})
			if tc.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("error=%v, want %q", err, tc.wantErr)
			}
			var want []string
			if tc.wantScript != "" {
				want = []string{filepath.Join(toolchain, "scripts", tc.wantScript)}
			}
			if strings.Join(checked, ",") != strings.Join(want, ",") {
				t.Fatalf("checked scripts=%v, want %v", checked, want)
			}
		})
	}
}

func TestInstallFromUsesExplicitNodeForPreparation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a POSIX shell")
	}
	root := t.TempDir()
	for _, rel := range []string{
		"third_party/lwc/compile.mjs", "third_party/lwc/node_modules/@lwc/compiler/package.json",
		"third_party/lwc/scripts/prepare-lwc-shared.mjs",
		"lwcruntime/src/experience/cmsDeliveryApi.mjs", "lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/shims/lds-cache.mjs", "lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/slds/slds-loader.mjs", "lwcruntime/src/lightning/button.mjs",
	} {
		writeMinimalToolchainFile(t, root, rel)
	}
	bin := t.TempDir()
	node := filepath.Join(bin, "custom node")
	marker := filepath.Join(bin, "preparation")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GLADE_TEST_PREPARATION\"\n"
	if err := os.WriteFile(node, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte("#!/bin/sh\nexit 99\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("GLADE_NODE", node)
	t.Setenv("GLADE_TEST_PREPARATION", marker)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := InstallFrom(root); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	toolchain := filepath.Join(root, "third_party", "lwc")
	want := filepath.Join(toolchain, "scripts", "prepare-lwc-shared.mjs") + "\n--check\n" + toolchain + "\n"
	if string(got) != want {
		t.Fatalf("preparation arguments = %q, want %q", got, want)
	}
}
