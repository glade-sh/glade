package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSavedReturnValueTypeErrorsExitOne(t *testing.T) {
	for _, tc := range []struct {
		name, caller, problem string
		column                int
	}{
		{
			"receiver",
			"ProbeProvider.value().addDays(2);",
			"void addDays(Integer) from the type Object",
			91,
		},
		{
			"enum map key",
			"Map<ProbeProvider.Hue,Integer> m = new Map<ProbeProvider.Hue,Integer>(); m.put(ProbeProvider.key(), 1);",
			"void put(String, Integer) from the type Map<ProbeProvider.Hue,Integer>",
			144,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			writeTestFile(t, filepath.Join(classes, "ProbeProvider.cls"), `public class ProbeProvider {
				public enum Hue { Red }
				public static Object value() { return Datetime.now(); }
				public static String key() { return 'Red'; }
			}`)
			writeTestFile(t, filepath.Join(classes, "ProbeCallerTest.cls"), "@IsTest private class ProbeCallerTest { @IsTest static void run() { "+tc.caller+" } }")
			run, raw, exit := runCoverageCLI(t, root, "--class", "ProbeCallerTest")
			if exit != 1 || run.Summary().CompileErrors != 1 || len(run.ExcludedClasses) != 1 ||
				run.ExcludedClasses[0].Line != 1 || run.ExcludedClasses[0].Column != tc.column ||
				!strings.Contains(run.ExcludedClasses[0].Message, tc.problem) {
				t.Fatalf("expected exit 1 and %q at 1:%d, got exit %d, output %s", tc.problem, tc.column, exit, raw)
			}
		})
	}
}
