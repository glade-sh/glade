package dataweave

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const testDataWeaveExecutableEnv = "GLADE_DATAWEAVE_TEST_EXECUTABLE"

func requireDataWeaveExecutable(t *testing.T) Runtime {
	t.Helper()
	source := os.Getenv(testDataWeaveExecutableEnv)
	if source == "" {
		t.Skip("set GLADE_DATAWEAVE_TEST_EXECUTABLE to the built glade-dataweave helper")
	}
	path, err := filepath.Abs(source)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return Runtime{Executable: path, SHA256: digestBytes(data)}
}

func digestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestNativeEngineVersion(t *testing.T) {
	rt := requireDataWeaveExecutable(t)
	output, err := exec.CommandContext(t.Context(), rt.Executable, "--version").CombinedOutput()
	if err != nil || string(output) != "glade-dataweave go-2\n" {
		t.Fatalf("helper --version = %q, %v", output, err)
	}
}

func TestRuntimeExecutableIntegrity(t *testing.T) {
	const fixture = "#!/bin/sh\nprintf 'started' > \"$0.started\"\n"
	req := Request{Name: "owned", APIVersion: "67.0", Source: "%dw 2.0\n---\n7"}
	for _, tc := range []struct {
		name    string
		changed []byte
	}{
		{"changed bytes", []byte(fixture[:len(fixture)-1] + " ")},
		{"extra bytes", []byte(fixture + "\n")},
		{"missing bytes", []byte(fixture[:len(fixture)-1])},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "owned-helper")
			if err := os.WriteFile(path, tc.changed, 0o700); err != nil {
				t.Fatal(err)
			}
			rt := Runtime{Executable: path, SHA256: digestBytes([]byte(fixture))}
			_, err := rt.Execute(context.Background(), req)
			requireHostError(t, err, "toolchain")
			if _, err := os.Stat(path + ".started"); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unverified executable ran: %v", err)
			}
		})
	}
}
