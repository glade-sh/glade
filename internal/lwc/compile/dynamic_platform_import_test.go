package compile

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestDynamicPlatformImportPositionNativeConformance(t *testing.T) {
	replayOracleFamily(t, "lwc-dynamic-platform-import", "moduleAvailability", 19)
}

func TestDynamicPlatformImportNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	const platform = "export default class Probe { load() { return import('experience/blockBuilderApi'); } }"
	const mixed = `import { LightningElement } from 'lwc';
import api from 'experience/blockBuilderApi';
export default class Probe extends LightningElement {
    async load() { return import('experience/blockBuilderApi'); }
}`
	for _, tc := range []struct {
		name, api, source string
		capability        bool
	}{
		{"mixed-50", "50.0", mixed, false},
		{"mixed-57", "57.0", mixed, false},
		{"mixed-65", "65.0", mixed, false},
		{"platform-66", "66.0", platform, false},
		{"platform-67", "67.0", platform, false},
		{"platform-68", "68.0", platform, false},
		{"enabled", "67.0", platform, true},
		{"nonliteral", "67.0", "export default class Probe { load(name) { return import(name); } }", false},
		{"local", "67.0", "export default class Probe { load() { return import('c/child'); } }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bundle := filepath.Join(root, "force-app", "main", "default", "lwc", "probe")
			writeCompileFixtureFile(t, filepath.Join(bundle, "probe.js"), tc.source)
			writeCompileFixtureFile(t, filepath.Join(bundle, "probe.html"), "<template></template>")
			caps := ""
			if tc.capability {
				caps = "<capabilities><capability>lightning__dynamicComponent</capability></capabilities>"
			}
			writeCompileFixtureFile(t, filepath.Join(bundle, "probe.js-meta.xml"), `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+tc.api+`</apiVersion>`+caps+`</LightningComponentBundle>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Compile(p, Options{OutDir: filepath.Join(root, "dist"), Namespace: "c"})
			if tc.capability {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "LWC1503: Dynamic imports are not allowed.") {
				t.Fatalf("expected LWC1503, got %v", err)
			}
		})
	}
}
