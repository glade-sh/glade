package dataweave

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIdentityIsDeterministicAndComplete(t *testing.T) {
	a, b := Identity(), Identity()
	if a != b {
		t.Fatal("identity must be deterministic")
	}
	if a.EngineVersion != EngineVersion {
		t.Fatalf("engine version = %q", a.EngineVersion)
	}
	seen := map[string]string{}
	for name, value := range map[string]string{
		"manifest": a.ArtifactManifestSHA256, "adapter": a.AdapterSourceSHA256,
		"format": a.ApexFormatSourceSHA256, "service": a.ApexFormatServiceSHA256, "key": a.AdapterBuildKey,
	} {
		if len(value) != 64 || strings.Trim(value, "0123456789abcdef") != "" {
			t.Errorf("%s digest %q is not a SHA-256 hex string", name, value)
		}
		if other, dup := seen[value]; dup {
			t.Errorf("%s and %s share a digest", name, other)
		}
		seen[value] = name
	}
}

func TestEngineAndHostErrorMessages(t *testing.T) {
	if got := (&EngineError{Type: "Parse", Message: "bad"}).Error(); got != "Parse: bad" {
		t.Fatalf("engine error = %q", got)
	}
	cause := errors.New("boom")
	host := &HostError{Kind: "process", Detail: "failed", Cause: cause}
	if host.Error() != "failed: boom" || !errors.Is(host, cause) || host.Unwrap() != cause {
		t.Fatalf("host error = %q", host.Error())
	}
	if got := (&HostError{Detail: "plain"}).Error(); got != "plain" {
		t.Fatalf("host error without cause = %q", got)
	}
}

func TestRuntimeExecuteRejectsUnconfiguredAndUnverifiedToolchains(t *testing.T) {
	for name, r := range map[string]Runtime{
		"no java":      {AdapterDirectory: "a", ClassPath: []string{"x.jar"}},
		"no adapter":   {JavaPath: "java", ClassPath: []string{"x.jar"}},
		"no classpath": {JavaPath: "java", AdapterDirectory: "a"},
	} {
		_, err := r.Execute(context.Background(), Request{})
		var host *HostError
		if !errors.As(err, &host) || host.Kind != "toolchain" || !strings.Contains(host.Detail, "not configured") {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	r := Runtime{JavaPath: "java", AdapterDirectory: "a", ClassPath: []string{filepath.Join(t.TempDir(), "unlocked.jar")}}
	_, err := r.Execute(context.Background(), Request{})
	var host *HostError
	if !errors.As(err, &host) || host.Kind != "toolchain" || !strings.Contains(host.Detail, "verification failed") {
		t.Fatalf("unverified classpath error = %v", err)
	}
}

func TestCompileAdapterWithStubCompiler(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	if err := CompileAdapter(context.Background(), "", []string{"x"}, t.TempDir()); err == nil {
		t.Fatal("a missing compiler must fail")
	}
	if err := CompileAdapter(context.Background(), "javac", nil, t.TempDir()); err == nil {
		t.Fatal("a missing classpath must fail")
	}
	bin := t.TempDir()
	ok := filepath.Join(bin, "javac-ok")
	bad := filepath.Join(bin, "javac-bad")
	if err := os.WriteFile(ok, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("#!/bin/sh\necho compile problem\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "adapter")
	if err := CompileAdapter(context.Background(), ok, []string{"engine.jar"}, out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Adapter.java", "OwnedApexFormat.java", filepath.FromSlash(apexFormatServicePath)} {
		if info, err := os.Stat(filepath.Join(out, name)); err != nil || info.Size() == 0 {
			t.Errorf("%s was not written: %v", name, err)
		}
	}
	err := CompileAdapter(context.Background(), bad, []string{"engine.jar"}, filepath.Join(t.TempDir(), "adapter"))
	if err == nil || !strings.Contains(err.Error(), "compile problem") {
		t.Fatalf("failing compiler error = %v", err)
	}
	// An output path below a regular file cannot be created.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CompileAdapter(context.Background(), ok, []string{"engine.jar"}, filepath.Join(file, "sub")); err == nil {
		t.Fatal("an uncreatable output directory must fail")
	}
}

func TestIsolatedEnvironment(t *testing.T) {
	t.Setenv("SystemRoot", "")
	if env := isolatedEnvironment(); len(env) != 1 || env[0] != "LANG=C.UTF-8" {
		t.Fatalf("env = %v", env)
	}
	t.Setenv("SystemRoot", `C:\Windows`)
	if env := isolatedEnvironment(); len(env) != 2 || env[1] != `SystemRoot=C:\Windows` {
		t.Fatalf("env = %v", env)
	}
}
