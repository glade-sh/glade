package redact

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOperationalPathPresentation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	secret := "diagnostic-" + "credential"
	r := New(secret)
	path := filepath.Join(home, secret, "socket")
	nearby := home + "-other"
	if got, want := r.DiagnosticText("reject "+path+" near "+nearby), "reject "+filepath.Join("~", marker, "socket")+" near "+nearby; got != want {
		t.Error("diagnostic lost its path suffix or exposed the home or credential")
	}
	buildHomes := []string{filepath.ToSlash(home)}
	for _, parent := range []string{"/home", "/Users", "C:/Users"} {
		buildHomes = append(buildHomes, parent+"/build fixture")
	}
	for _, buildHome := range buildHomes {
		stack := "goroutine 1 [running]:\nexample.worker()\n\t" + buildHome + "/" + secret + "/worker.go:27 +0xa\n"
		if got := r.Stack(stack); strings.Contains(got, buildHome) || !strings.Contains(got, "\t~/"+marker+"/worker.go:27 +0xa\n") || !strings.Contains(got, "example.worker()") {
			t.Error("stack exposed its build home or credential, or lost its frame")
		}
	}
}

func TestCredentialContainingHomeIsMaskedBeforeAbbreviation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	credential := filepath.ToSlash(filepath.Join(home, "accountSecret"))
	r := New(credential)
	if got := r.DiagnosticText("rejected " + credential); got != "rejected "+marker {
		t.Error("diagnostic exposed part of a credential containing the home prefix")
	}
	stack := "worker()\n\t" + credential + "/build.go:91 +0xf\n"
	if got, want := r.Stack(stack), "worker()\n\t"+marker+"/build.go:91 +0xf\n"; got != want {
		t.Error("stack exposed part of a credential containing the home prefix")
	}
}

func TestDiagnosticHomeWithArbitraryBytes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX path bytes")
	}
	home := filepath.Join(t.TempDir(), "home-\xff")
	t.Setenv("HOME", home)
	if got := (Redactor{}).DiagnosticText("open " + home + "/config"); got != "open ~/config" {
		t.Error("home was not abbreviated")
	}
}
