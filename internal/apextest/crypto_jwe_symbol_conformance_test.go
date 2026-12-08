package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native rows for the Crypto JWE symbol-availability probe
// (crypto_jwe_symbol/org.tsv, istest classes saved at 67.0 and 68.0).
// The archived 67->68 Apex Reference Guide signature diff added
// System.Crypto.parseJwe(Blob) and System.JweToken, and the wave-3 packet
// expected the probe class to fail compiling at 67.0. The capture shows the
// class compiles and runs at BOTH APIs, and the junk blob throws the same
// System.SecurityException at both, so the symbol boundary is org runtime
// state, not an API-version gate. The control class proves the
// long-established Crypto surface (generateAesKey, generateDigest) at both
// APIs after its sha256(Blob) repair (see RUN-FACTS.txt).
func TestCryptoJweSymbolNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "crypto_jwe_symbol")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 4 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	probes := map[string]struct{ class, method string }{
		"jwe-parse-68":   {"GladeJweObservation", "parseJweSymbolShape"},
		"crypto-control": {"GladeCryptoControl", "existingCryptoSurface"},
	}
	for _, row := range rows {
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		probe, ok := probes[id]
		if !ok || route != "istest" || compiled != "true" || row[4] != "Failed" {
			t.Fatalf("unexpected native row %q", row)
		}
		want, ok := strings.CutPrefix(outcome, probe.method+"=Fail System.AssertException: ")
		if !ok {
			t.Fatalf("unexpected native row %q", row)
		}
		t.Run(id+"@"+api, func(t *testing.T) {
			runCryptoJweProbeClass(t, dir, probe.class, probe.method, api, want, platformEncryptionScratchDef)
		})
	}
}

// platformEncryptionScratchDef: this capture reached the parser. Model that
// capability with Glade's PlatformEncryption switch. The earlier api68_native/crypto-jwe
// capture exercises the closed gate in a separate replay.
const platformEncryptionScratchDef = `{"edition":"Developer","features":["PlatformEncryption"]}`

// runCryptoJweProbeClass runs the saved class at the captured API and
// compares the test's terminal assertion to the complete native outcome.
func runCryptoJweProbeClass(t *testing.T, dir, class, method, api, want, scratchDef string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), scratchDef)
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	for _, suffix := range []string{".cls", ".cls-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(dir, "project", "force-app", "main", "default", "classes", class+suffix))
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		if suffix == ".cls-meta.xml" {
			text = strings.Replace(text, "68.0", api, 1)
		}
		writeFile(t, filepath.Join(classes, class+suffix), text)
	}
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatalf("native compiles %s at %s; Glade rejects: %v", class, api, index.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("%s.%s@%s: expected one test result, got %+v", class, method, api, run.Summary())
	}
	result := run.Suites[0].Cases[0]
	if result.MethodName != method || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.Message != want {
		t.Fatalf("%s.%s@%s: native %q, Glade %+v", class, method, api, want, result.Problem)
	}
}
