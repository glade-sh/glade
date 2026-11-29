package semanticcache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPersistedGateRoundTripAndInvalidEntries(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gate")
	defer SetPersistedGateDirForTesting(dir)()
	fingerprint, ok := persistedGateFingerprint()
	if !ok {
		t.Skip("this build has no stable fingerprint, so gate entries are never persisted")
	}

	if _, ok := LoadPersistedGate("k"); ok {
		t.Fatal("an empty cache must miss")
	}
	StorePersistedGate("k", []byte("payload"))
	got, ok := LoadPersistedGate("k")
	if !ok || string(got) != "payload" {
		t.Fatalf("round trip = %q %v", got, ok)
	}
	if _, ok := LoadPersistedGate("other"); ok {
		t.Fatal("another key must miss")
	}

	// A later store replaces the entry.
	StorePersistedGate("k", []byte("second"))
	if got, ok := LoadPersistedGate("k"); !ok || string(got) != "second" {
		t.Fatalf("replaced entry = %q %v", got, ok)
	}

	path := persistedGatePath(dir, "k", fingerprint)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	corrupt := map[string][]byte{
		"bad magic":       append([]byte("nope\n"), original[len(persistedGateMagic):]...),
		"truncated":       original[:len(persistedGateMagic)+10],
		"tampered body":   append(append([]byte{}, original...), 'x'),
		"missing newline": append([]byte(persistedGateMagic), make([]byte, 80)...),
	}
	for name, data := range corrupt {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := LoadPersistedGate("k"); ok {
			t.Errorf("%s: corrupt entry must miss", name)
		}
	}

	// A non-regular entry is a miss.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadPersistedGate("k"); ok {
		t.Error("a directory entry must miss")
	}
}

func TestPersistedGateDisabledAndRejected(t *testing.T) {
	restore := SetPersistedGateDirForTesting("")
	StorePersistedGate("k", []byte("x"))
	if _, ok := LoadPersistedGate("k"); ok {
		t.Fatal("an empty directory disables persistence")
	}
	restore()

	dir := filepath.Join(t.TempDir(), "gate")
	defer SetPersistedGateDirForTesting(dir)()
	StorePersistedGate("", []byte("x"))
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("an empty key must not create the directory")
	}
	if _, ok := LoadPersistedGate(""); ok {
		t.Fatal("an empty key must miss")
	}
}

func TestPersistedGateSumAndPathDependOnInputs(t *testing.T) {
	a := persistedGateSum("k", "fp", []byte("p"))
	if a != persistedGateSum("k", "fp", []byte("p")) || len(a) != 64 {
		t.Fatal("sum must be deterministic hex")
	}
	for name, other := range map[string]string{
		"key":         persistedGateSum("k2", "fp", []byte("p")),
		"fingerprint": persistedGateSum("k", "fp2", []byte("p")),
		"payload":     persistedGateSum("k", "fp", []byte("p2")),
	} {
		if other == a {
			t.Errorf("sum ignores %s", name)
		}
	}
	p := persistedGatePath("/d", "k", "fp")
	if filepath.Dir(p) != "/d" || len(filepath.Base(p)) != 32 || p == persistedGatePath("/d", "k", "fp2") {
		t.Fatalf("path = %q", p)
	}
}

func TestPersistedGateDirInDisabledForForeignBase(t *testing.T) {
	base := t.TempDir()
	if got := persistedGateDirIn(base, os.Getuid()); got != filepath.Join(base, "glade", "controller-gate") {
		t.Fatalf("own base dir = %q", got)
	}
}
