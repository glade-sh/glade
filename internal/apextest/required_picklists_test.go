package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var requiredPicklistLine = regexp.MustCompile(`(?m)^(?:.*BND\|)?(\w+)=(\S+)$`)

// TestRequiredPicklistFlagsNative describes the createable, not nillable
// picklists of the standard objects in a plain Developer org. A row holds the
// API versions with that field and whether Salesforce defaults it (d) or needs
// an input (r). gaps.tsv lists the fields that Glade describes differently.
//
// NATIVE required_picklists/org.tsv
func TestRequiredPicklistFlagsNative(t *testing.T) {
	const dir = "testdata/conformance/required_picklists"
	rows := readScopeRunnerTSV(t, filepath.Join(dir, "org.tsv"), []string{"object", "field", "from", "to", "kind"})
	gaps := map[string]bool{}
	for _, row := range readScopeRunnerTSV(t, filepath.Join(dir, "gaps.tsv"), []string{"api", "field", "difference"}) {
		gaps[strings.Join(row, "\t")] = true
	}
	var objects []string
	for _, row := range rows {
		if len(objects) == 0 || objects[len(objects)-1] != row[0] {
			objects = append(objects, row[0])
		}
	}
	// One method for each object: a field that cannot be described ends its method.
	var methods strings.Builder
	for _, object := range objects {
		fmt.Fprintf(&methods, "\t@IsTest static void p%s() { probe('%s'); }\n", object, object)
	}
	describeListed := `@IsTest private class PicklistInputs {
	static void probe(String name) {
		Schema.SObjectType type = Schema.getGlobalDescribe().get(name);
		if (type == null) return;
		List<String> cells = new List<String>();
		for (Schema.SObjectField token : type.getDescribe().fields.getMap().values()) {
			Schema.DescribeFieldResult f = token.getDescribe();
			if (f.getType() == Schema.DisplayType.PICKLIST && f.isCreateable() && !f.isNillable()) cells.add(f.getName() + ':' + (f.isDefaultedOnCreate() ? 'd' : 'r'));
		}
		if (!cells.isEmpty()) Assert.fail('BND|' + name + '=' + String.join(cells, ','));
	}
` + methods.String() + "}"
	projects := newConformanceProjectCache(t)
	for _, version := range []int{50, 51, 52, 55, 62, 68} {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			const classes = "force-app/main/default/classes/"
			index := projects.index(t, api, map[string]string{
				"config/project-scratch-def.json":       `{"edition":"Developer"}`,
				classes + "PicklistInputs.cls":          describeListed,
				classes + "PicklistInputs.cls-meta.xml": gapClassMeta(api),
			})
			got := map[string]string{}
			for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil {
						continue
					}
					if !strings.Contains(result.Problem.Message, "BND|") {
						got[strings.TrimPrefix(result.MethodName, "p")+".*"] = "error"
						continue
					}
					for _, line := range requiredPicklistLine.FindAllStringSubmatch(result.Problem.Message, -1) {
						for _, cell := range strings.Split(line[2], ",") {
							field, kind, _ := strings.Cut(cell, ":")
							got[line[1]+"."+field] = kind
						}
					}
				}
			}
			want := map[string]string{}
			for _, row := range rows {
				from, _ := strconv.Atoi(row[2])
				to, _ := strconv.Atoi(row[3])
				if from <= version && version <= to {
					want[row[0]+"."+row[1]] = row[4]
				}
			}
			var differences []string
			for field, kind := range want {
				if got[field] != kind {
					differences = append(differences, fmt.Sprintf("%s\t%s\t%s want %s", api, field, got[field], kind))
				}
			}
			for field, kind := range got {
				if want[field] == "" {
					differences = append(differences, fmt.Sprintf("%s\t%s\t%s want none", api, field, kind))
				}
			}
			slices.Sort(differences)
			for _, difference := range differences {
				if !gaps[difference] {
					t.Errorf("GAP\t%s", difference)
				}
			}
			for gap := range gaps {
				if strings.HasPrefix(gap, api) && !slices.Contains(differences, gap) {
					t.Errorf("GAPCLOSED\t%s", gap)
				}
			}
		})
	}
}
