package sema

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestCapi2ConnectAPIExceptionExtension(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "capi2_exception_extension")
	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	if !slices.Equal(rows[0], []string{"api", "route", "case", "result"}) {
		t.Fatalf("unexpected native header %q", rows[0])
	}
	expected := make(map[[2]string]bool)
	for _, api := range testutil.ApexCaptureAPIs() {
		for _, base := range []string{"ConnectApiException", "NotFoundException", "RateLimitException"} {
			expected[[2]string{api, base}] = true
		}
	}
	if len(rows)-1 != len(expected) {
		t.Fatalf("captured %d exception-extension rows, want %d", len(rows)-1, len(expected))
	}
	source, err := os.ReadFile(filepath.Join(dir, "case.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		api, base, want := row[0], row[2], row[3]
		key := [2]string{api, base}
		if row[1] != "project-compile" || !expected[key] {
			t.Fatalf("unexpected or duplicate native row %q", row)
		}
		delete(expected, key)
		t.Run(api+"/"+base, func(t *testing.T) {
			cls := strings.ReplaceAll(string(source), "<case>", base)
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"ProbeException.cls": cls}, api)
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA017" && strings.Contains(d.Message, "non-virtual") && d.NativeMessage == want {
					return
				}
			}
			t.Fatalf("expected native diagnostic %q, got %#v", want, result.Diagnostics)
		})
	}
}
