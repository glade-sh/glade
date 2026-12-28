package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Local route control for the resource scripts replayed by dwgo. Both the
// generated class and the dynamic handle must use the same Go engine.
func TestDataWeaveStandardResourceRoutes(t *testing.T) {
	useNativeDataWeaveToolchain(t)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			dir := filepath.Join(root, "force-app/main/default")
			for _, name := range []string{"dates", "numerals", "yaml2", "dw1", "ndjson1", "baddigit", "coercions"} {
				data, err := os.ReadFile("../dataweave/dwgo/testdata/standard/" + name + ".dwl")
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dir, "dw", "samples"+name+".dwl")
				writeFile(t, path, string(data))
				writeFile(t, path+"-meta.xml", `<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><isGlobal>false</isGlobal></DataWeaveResource>`)
			}
			for name, source := range map[string]string{
				"projectCodec": "fun fromString(x) = x",
				"firstImport": `import * from projectCodec
import * from dw::module::Mime
output application/json
---
fromString("text/plain") is String`,
				"pairedRoots": `import * from dw::util::Math
output application/json indent=false
---
[sqrt(2),dw::Core::sqrt(2)]`,
				"signedPeriods": `import * from dw::core::Periods
output application/json indent=false
---
[days(-1) as Period,minutes(-90) as Period]`,
				"literalValues": `output application/dw
---
"\$(1 + 2)"`,
				"multilineValue": `output application/yaml
---
"  first\n  second"`,
				"legacyBreaks": "%dw 2.0\routput application/x-ndjson\r---\r[]\r",
			} {
				writeFile(t, filepath.Join(dir, "dw", name+".dwl"), source)
			}
			const body = `
Map<String,Object> inputs = new Map<String,Object>();
System.assertEquals('true', new DataWeaveScriptResource.firstImport().execute(inputs).getValueAsString());
System.assertEquals('true', DataWeave.Script.createScript('firstImport').execute(inputs).getValueAsString());
String roots = DataWeave.Script.createScript('pairedRoots').execute(inputs).getValueAsString();
System.assertEquals('[1.4142135623730951,1.4142135623730951]', roots);
System.assertEquals(roots, new DataWeaveScriptResource.pairedRoots().execute(inputs).getValueAsString());
String periods = new DataWeaveScriptResource.signedPeriods().execute(inputs).getValueAsString();
System.assertEquals('["P-1D","PT-1H-30M"]', periods);
System.assertEquals(periods, DataWeave.Script.createScript('signedPeriods').execute(inputs).getValueAsString());
System.assert(new DataWeaveScriptResource.samplescoercions().execute(inputs).getValueAsString().contains('["ok",1E+3]'));
System.assertEquals('"\\$(1 + 2)"', DataWeave.Script.createScript('literalValues').execute(inputs).getValueAsString());
System.assertEquals('%YAML 1.2\n---\n"  first\\n  second"',new DataWeaveScriptResource.multilineValue().execute(inputs).getValueAsString());
try {
 DataWeave.Script.createScript('legacyBreaks').execute(inputs);
 System.assert(false,'NDJSON unexpectedly accepted');
} catch (System.DataWeaveScriptException e) {
 System.assert(e.getMessage().endsWith('(line: 1, column: 16)'));
}
String dates = DataWeave.Script.createScript('samplesdates').execute(inputs).getValueAsString();
System.assert(dates.contains('2024-02-29'));
System.assertEquals(dates,new DataWeaveScriptResource.samplesdates().execute(inputs).getValueAsString());
String numbers = new DataWeaveScriptResource.samplesnumerals().execute(inputs).getValueAsString();
System.assert(numbers.contains('80000000'));
System.assertEquals('[]',DataWeave.Script.createScript('samplesdw1').execute(inputs).getValueAsString());
System.assert(new DataWeaveScriptResource.samplesyaml2().execute(inputs).getValueAsString().startsWith('%YAML 1.2'));
try {
 DataWeave.Script.createScript('samplesbaddigit').execute(inputs);
 System.assert(false,'invalid binary accepted');
} catch (System.TypeException e) {
 System.assertEquals('For input string: "12" under radix 2',e.getMessage());
}
try {
 DataWeave.Script.createScript('samplesndjson1').execute(inputs);
 System.assert(false,'NDJSON unexpectedly accepted');
} catch (Exception e) {
 System.assert(e.getMessage().contains('Unknown content type'));
}
`
			writeFile(t, filepath.Join(dir, "classes/StandardScriptTest.cls"), "@IsTest private class StandardScriptTest { @IsTest static void runScripts(){"+body+"} }")
			writeFile(t, filepath.Join(dir, "classes/StandardScriptTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runAnonymousObservation(t, runner, index, body, api); err != nil {
				t.Error(err)
			}
			for _, bound := range []bool{false, true} {
				t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
					defer vm.SetBoundTier(bound)()
					run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
					if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
						t.Fatalf("%+v %v", summary, firstRunProblem(run))
					}
				})
			}
		})
	}
}
