package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMatcherReplaceAllUTF16NativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "matcher-replace-all-utf16", "MatcherReplaceAllUTF16Probe", 38)
}

func TestRegexLoneSurrogateRegressionsNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "regex-lone-surrogate-regressions", "RegexSurrogateRegressionProbe", 4)
}

func replayRegexProbeRoutes(t *testing.T, family, class string, rowCount int) {
	t.Helper()
	fixture := filepath.Join("testdata/conformance", family)
	body, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "api,route,observation")
	if len(rows) != rowCount {
		t.Fatalf("native matrix: got %d rows, want %d", len(rows), rowCount)
	}
	for _, row := range rows {
		api, route, observation := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			switch route {
			case "anonymous":
				program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				if got := machine.Globals["observation"].Text; got != observation {
					t.Fatalf("Glade %q, native %q", got, observation)
				}
			case "istest":
				source := "@IsTest private class " + class + " { @IsTest static void probe() {\n" + string(body) + "\n} }"
				want := vmCoreNativeObservation{Status: testreport.StatusPass, Method: "probe", Debug: []string{"GLADE_OBS=" + observation}}
				runVMCoreSavedTest(t, class+".cls", []byte(source), nil, api, want)
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}

func TestStringLiteralReplacementMissNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "string-literal-replacement-miss", "StringLiteralReplacementMissProbe", 4)
}

func TestMatcherReplaceAllUTF16CursorNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "matcher-replace-all-utf16-cursor", "MatcherReplaceAllUTF16CursorProbe", 4)
}

func TestMatcherRegionalLoneSurrogateNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "matcher-regional-lone-surrogate", "MatcherRegionalLoneSurrogateProbe", 4)
}

func TestRegexGraphemeLoneSurrogateNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "regex-grapheme-lone-surrogate", "RegexGraphemeLoneSurrogateProbe", 14)
}

func TestMatcherLoneSurrogateRequireEndNativeConformance(t *testing.T) {
	replayRegexProbeRoutes(t, "matcher-lone-surrogate-require-end", "MatcherLoneSurrogateRequireEndProbe", 4)
}
