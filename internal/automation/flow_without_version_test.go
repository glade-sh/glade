package automation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A flow whose file has no apiVersion element runs at 49.0, whatever the version of
// the project. NATIVE flow_without_api_version/org.tsv, flow_api none.
func TestFlowWithoutAPIVersionRunsAt49(t *testing.T) {
	const flow = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">VERSION<label>F</label><processType>TYPE</processType><status>Active</status><start><connector><targetReference>Set</targetReference></connector></start><assignments><name>Set</name><label>Set</label><assignmentItems><assignToReference>v</assignToReference><operator>Assign</operator><value><stringValue>a</stringValue></value></assignmentItems></assignments><variables><name>v</name><dataType>String</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>true</isOutput></variables></Flow>`
	for version, want := range map[string]string{"": "49.0", "<apiVersion>50.0</apiVersion>": "50.0", "<apiVersion>62.0</apiVersion>": "62.0"} {
		source := strings.Replace(flow, "VERSION", version, 1)
		path := filepath.Join(t.TempDir(), "F.flow-meta.xml")
		if err := os.WriteFile(path, []byte(strings.Replace(source, "TYPE", "AutoLaunchedFlow", 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		loaded, _, err := loadFlowWith(os.ReadFile, path, "67.0", nil)
		if err != nil || len(loaded.Rules) != 1 || loaded.Rules[0].APIVersion != want {
			t.Errorf("%q: %v, rules %+v, want version %s", version, err, loaded.Rules, want)
		}
		screens, err := LoadFlowDeclarations([]string{path}, func(string) ([]byte, error) {
			return []byte(strings.Replace(source, "TYPE", "Flow", 1)), nil
		})
		if err != nil || len(screens) != 1 || screens[0].APIVersion != want {
			t.Errorf("%q: %v, screens %+v, want version %s", version, err, screens, want)
		}
	}
}
