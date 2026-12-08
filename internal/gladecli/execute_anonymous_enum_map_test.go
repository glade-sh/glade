package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecAnonymousEnumMapNativeDiagnostics(t *testing.T) {
	// R5G3-51 observed the same compile responses at API 62.0–68.0.
	const platformMap = "Map<Schema.DisplayType,Integer> m=new Map<Schema.DisplayType,Integer>(); "
	tests := []struct {
		name, source, message string
		line, column          int
	}{
		{
			name:    "platform_contains",
			source:  platformMap + "m.containsKey('Juniper');",
			message: "Method does not exist or incorrect signature: void containsKey(String) from the type Map<Schema.DisplayType,Integer>",
			line:    1,
			column:  76,
		},
		{
			name:    "platform_put_all",
			source:  platformMap + "m.putAll(new Map<String,Integer>{'Juniper'=>1});",
			message: "Method does not exist or incorrect signature: void putAll(Map<String,Integer>) from the type Map<Schema.DisplayType,Integer>",
			line:    1,
			column:  76,
		},
		{
			name: "project_contains",
			source: `Map<G3TailPalette.Color, Decimal> samples = new Map<G3TailPalette.Color, Decimal>();
samples.put(G3TailPalette.Color.Quince, 3.5);
Boolean found = samples.containsKey('Quince');
Decimal removed = samples.remove('Saffron');`,
			message: "Method does not exist or incorrect signature: void containsKey(String) from the type Map<G3TailPalette.Color,Decimal>",
			line:    3,
			column:  25,
		},
		{
			name:   "transitive_valid",
			source: "JuniperEnumFacade.run();",
		},
	}
	for api := 62; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, version))
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeTestFile(t, filepath.Join(classes, "G3TailPalette.cls"), `public class G3TailPalette {
	public enum Color { Saffron, Quince }
}`)
			writeTestFile(t, filepath.Join(classes, "JuniperEnumFacade.cls"), `public class JuniperEnumFacade {
	public static void run() {
		JuniperEnumWorker.run();
	}
}`)
			writeTestFile(t, filepath.Join(classes, "JuniperEnumWorker.cls"), `public class JuniperEnumWorker {
	public static void run() {
		Map<Schema.DisplayType, Integer> values = new Map<Schema.DisplayType, Integer>();
		values.put(Schema.DisplayType.String, 1);
	}
}`)
			const classMeta = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>62.0</apiVersion>
    <status>Active</status>
</ApexClass>`
			for _, class := range []struct{ name, source string }{
				{"G3TailParcel", `public class G3TailParcel {
    public static Integer count() { return G3TailScale.estimate(); }
}`},
				{"G3TailScale", `public class G3TailScale {
    public static Integer estimate() { return G3TailSeed.quantity(); }
}`},
				{"G3TailSeed", `public class G3TailSeed {
    public static Integer quantity(Decimal weight, String color) { return weight.intValue(); }
}`},
			} {
				writeTestFile(t, filepath.Join(classes, class.name+".cls"), class.source)
				writeTestFile(t, filepath.Join(classes, class.name+".cls-meta.xml"), classMeta)
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					var stdout, stderr bytes.Buffer
					code := Run(context.Background(), []string{"exec", "--project", root, "--json", tc.source}, &stdout, &stderr)
					if tc.message == "" {
						if code != 0 {
							t.Fatalf("exec exit=%d stderr=%q stdout=%q, want success", code, stderr.String(), stdout.String())
						}
						return
					}
					assertNeighborAnonymousDiagnostic(t, neighborCompilerRow{
						line: tc.line, column: tc.column, message: tc.message,
					}, code, stderr.String())
				})
			}
			t.Run("transitive_changed_signature", func(t *testing.T) {
				const source = `System.debug('G3TAIL|parcel');
Integer estimate = 1 + G3TailParcel.count();
System.debug(estimate);`
				const want = `2:58 Dependent class is invalid and needs recompilation:
 Class G3TailParcel : Dependent class is invalid and needs recompilation:
 Class G3TailScale : Method does not exist or incorrect signature: void quantity() from the type G3TailSeed`
				var stdout, stderr bytes.Buffer
				code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr)
				if code == 0 || !strings.Contains(stderr.String(), want) {
					t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr.String(), want)
				}
			})
		})
	}
}
