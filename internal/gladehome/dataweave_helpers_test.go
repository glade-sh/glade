package gladehome

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func buildDataWeaveFixture(t *testing.T, banner string) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	program := fmt.Sprintf(`package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "--version" {
		os.Exit(1)
	}
	fmt.Print(%q)
}
`, banner)
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	engine := filepath.Join(dir, dataweave.ExecutableName())
	if output, err := exec.CommandContext(t.Context(), "go", "build", "-o", engine, source).CombinedOutput(); err != nil {
		t.Fatalf("build owned DataWeave fixture: %v\n%s", err, output)
	}
	return engine
}

func TestDataWeaveCommandOutputCapsAtSixteenKiB(t *testing.T) {
	var output dataWeaveCommandOutput
	if n, err := output.Write([]byte(strings.Repeat("a", 16<<10))); n != 16<<10 || err != nil || output.exceeded {
		t.Fatalf("write at cap: n=%d err=%v exceeded=%t", n, err, output.exceeded)
	}
	if n, err := output.Write([]byte("extra")); n != 5 || err != nil || !output.exceeded || len(output.String()) != 16<<10 {
		t.Fatalf("write above cap: n=%d err=%v exceeded=%t length=%d", n, err, output.exceeded, len(output.String()))
	}
}

func TestDataWeaveCommandOutputCapsThroughIOCopy(t *testing.T) {
	var output dataWeaveCommandOutput
	input := struct{ io.Reader }{strings.NewReader(strings.Repeat("a", 32<<10))}
	if n, err := io.Copy(&output, input); n != 32<<10 || err != nil || !output.exceeded || len(output.String()) != 16<<10 {
		t.Fatalf("io.Copy: n=%d err=%v exceeded=%t length=%d", n, err, output.exceeded, len(output.String()))
	}
}

func TestDataWeaveRejectsWrongVersionBanner(t *testing.T) {
	for _, banner := range []string{"glade-dataweave go-1\n", "glade-dataweave go-2\nextra\n"} {
		t.Run(banner[:len(banner)-1], func(t *testing.T) {
			source := buildDataWeaveFixture(t, banner)
			t.Setenv("GLADE_HOME", t.TempDir())
			if _, err := InstallDataWeaveFrom(context.Background(), source); err == nil || !strings.Contains(err.Error(), "glade-dataweave go-2") {
				t.Fatalf("wrong helper version: %v", err)
			}
			if status := DataWeaveStatus(); status.OK {
				t.Fatalf("wrong helper installed: %+v", status)
			}
		})
	}
}
