package apextest

import (
	"path/filepath"
	"testing"
)

// Native chunk-01 rows 395–399 cover the same Standard User reading both
// custom settings on either side of the API 54 describe change.
func TestRunAsCustomSettingDescribeAccessByVersion(t *testing.T) {
	const project = "testdata/conformance/list_setting_runas_standard_user/project"
	const class = "RunAsSettingDescribeTest"
	const source = `@IsTest private class RunAsSettingDescribeTest {
	@IsTest static void probe() {
		Map<String, Object> observation = ListRunAsProbe.observe();
		for (String actor : new List<String>{'standard', 'standardHier'}) {
			Map<String, Object> setting = (Map<String, Object>) observation.get(actor);
			System.debug(actor + '=' + setting.get('describeAccessible'));
		}
	}
}`
	for _, tc := range []struct{ api, readable string }{
		{"50.0", "true"}, {"51.0", "true"}, {"52.0", "true"}, {"53.0", "true"}, {"54.0", "false"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			root := copyNativeBehaviorProject(t, project, tc.api)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.api+"</apiVersion><status>Active</status></ApexClass>")
			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("expected a passing probe: %s", firstRunProblem(run))
			}
			if len(debug) != 2 || debug[0] != "standard="+tc.readable || debug[1] != "standardHier="+tc.readable {
				t.Fatalf("runAs list and hierarchy describe access = %v, want both %s", debug, tc.readable)
			}
		})
	}
}
