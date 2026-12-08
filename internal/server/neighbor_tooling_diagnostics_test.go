package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborToolingAnonymousDiagnostics(t *testing.T) {
	// R5G3-51 ran both standalone and project probes at APIs 62.0–68.0.
	const mapDeclaration = "Map<Schema.DisplayType,Integer> m=new Map<Schema.DisplayType,Integer>(); "
	const projectEnum = `Map<G3TailPalette.Color, Decimal> samples = new Map<G3TailPalette.Color, Decimal>();
samples.put(G3TailPalette.Color.Quince, 3.5);
Boolean found = samples.containsKey('Quince');
Decimal removed = samples.remove('Saffron');`
	const dependency = `System.debug('G3TAIL|parcel');
Integer estimate = 1 + G3TailParcel.count();
System.debug(estimate);`
	const dependencyMessage = "Dependent class is invalid and needs recompilation:\n Class G3TailParcel : Dependent class is invalid and needs recompilation:\n Class G3TailScale : Method does not exist or incorrect signature: void quantity() from the type G3TailSeed"

	const enumDependencyMessage = "Dependent class is invalid and needs recompilation:\n Class JuniperDependencyTop : Dependent class is invalid and needs recompilation:\n Class JuniperDependencyMiddle : Method does not exist or incorrect signature: void score(Schema.DisplayType) from the type JuniperDependencyRoot"

	root := t.TempDir()
	var files []string
	for name, source := range map[string]string{
		"G3TailPalette": `public class G3TailPalette { public enum Color { Saffron, Quince } }`,
		"G3TailParcel": `public class G3TailParcel {
    public static Integer count() { return G3TailScale.estimate(); }
}`,
		"G3TailScale": `public class G3TailScale {
    public static Integer estimate() { return G3TailSeed.quantity(); }
}`,
		"G3TailSeed": `public class G3TailSeed {
    public static Integer quantity(Decimal weight, String color) { return weight.intValue(); }
}`,
		"JuniperDependencyTop": `public class JuniperDependencyTop {
    public static Integer score() {
        return JuniperDependencyMiddle.score();
    }
}`,
		"JuniperDependencyMiddle": `public class JuniperDependencyMiddle {
    public static Integer score() {
        return JuniperDependencyRoot.score(Schema.DisplayType.String);
    }
}`,
		"JuniperDependencyRoot": `public class JuniperDependencyRoot {
    public static Integer score(String kind) {
        return 1;
    }
}`,
		"ValidFacade": `public class ValidFacade { public static Integer run() { return ValidWorker.value(); } }`,
		"ValidWorker": `public class ValidWorker { public static Integer value() { return 7; } }`,
	} {
		file := filepath.Join(root, name+".cls")
		writeServerTestFile(t, file, source)
		files = append(files, file)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: files}, schema.Schema{})
	if index.HasErrors() {
		t.Fatalf("index project: %v", index.Diagnostics)
	}
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(index)

	for version := 62; version <= 68; version++ {
		for _, tc := range []struct {
			name, source, problem string
			line, column          int
		}{
			{"containsKey", mapDeclaration + "m.containsKey('Juniper');",
				"Method does not exist or incorrect signature: void containsKey(String) from the type Map<Schema.DisplayType,Integer>", 1, 76},
			{"putAll", mapDeclaration + "m.putAll(new Map<String,Integer>{'Juniper'=>1});",
				"Method does not exist or incorrect signature: void putAll(Map<String,Integer>) from the type Map<Schema.DisplayType,Integer>", 1, 76},
			{"project enum", projectEnum,
				"Method does not exist or incorrect signature: void containsKey(String) from the type Map<G3TailPalette.Color,Decimal>", 3, 25},
			{"invalid dependency", dependency, dependencyMessage, 2, 58},
			{"invalid enum dependency", "Integer value = JuniperDependencyTop.score();", enumDependencyMessage, 3, 38},
			{"valid dependency", "System.assertEquals(7, ValidFacade.run());", "", -1, -1},
		} {
			t.Run(fmt.Sprintf("%d.0/%s", version, tc.name), func(t *testing.T) {
				path := fmt.Sprintf("/services/data/v%d.0/tooling/executeAnonymous", version)
				query := url.Values{"anonymousBody": {tc.source}}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"?"+query.Encode(), nil))
				var got toolingExecuteAnonymousSOAPResult
				err := json.Unmarshal(rec.Body.Bytes(), &got)
				wantSuccess := tc.problem == ""
				if err != nil || rec.Code != http.StatusOK || got.Compiled != wantSuccess || got.Success != wantSuccess ||
					stringValue(got.CompileProblem) != tc.problem || got.Line != tc.line || got.Column != tc.column {
					t.Fatalf("Tooling = %d %s, want problem %q at %d:%d", rec.Code, rec.Body.String(), tc.problem, tc.line, tc.column)
				}
			})
		}
	}
}
