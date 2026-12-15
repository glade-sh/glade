package apextest

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const plainGlobalEventMembershipBody = `
Map<String,Schema.SObjectType> inventory = Schema.getGlobalDescribe();
Schema.SObjectType token = inventory.get('AgentHealthAlertEvent');
Integer iterationErrors = 0;
for (Schema.SObjectType entry : inventory.values()) {
    try {
        entry.getDescribe().getName();
    } catch (Exception e) {
        iterationErrors++;
    }
}
Map<String,Object> out = new Map<String,Object>{
    'present' => inventory.containsKey('AgentHealthAlertEvent'), 'iterationErrors' => iterationErrors
};
if (token != null) {
    Schema.DescribeSObjectResult d = token.getDescribe();
    out.putAll(new Map<String,Object>{
        'name' => d.getName(), 'keyPrefix' => d.getKeyPrefix(), 'label' => d.getLabel(),
        'labelPlural' => d.getLabelPlural(), 'fields' => new List<String>(d.fields.getMap().keySet()),
        'accessible' => d.isAccessible(), 'createable' => d.isCreateable(), 'updateable' => d.isUpdateable(),
        'deletable' => d.isDeletable(), 'queryable' => d.isQueryable(), 'searchable' => d.isSearchable()
    });
}
`

func TestPlainGlobalDescribeInventoryTokenNativeConformance(t *testing.T) {
	for _, row := range readObservationTable(t, filepath.Join("testdata", "conformance", "global_describe_inventory_token", "org.tsv")) {
		api, route, native := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			index := plainGlobalDescribeProject(t, api, `{"edition":"Developer"}`)
			var observation string
			switch route {
			case "istest", "istest-inventory":
				method := "PlainKeysTest.eventMembership"
				if route == "istest-inventory" {
					method = "PlainKeysTest.describeInventory"
				}
				c := runReportedExceptionMethod(t, index, method)
				if c.Problem == nil {
					t.Fatal("missing saved-test observation")
				}
				_, observation, _ = strings.Cut(c.Problem.Message, "OBS|")
				if observation == "" {
					t.Fatalf("missing saved-test observation: %s", c.Problem.Message)
				}
			case "anonymous":
				org := capturedFixtureOrg(t, index, api)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
				program, err := vm.CompileAnonymousWithOptions(plainGlobalEventMembershipBody+`System.debug('OBS|' + JSON.serialize(out));`, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if _, payload, ok := strings.Cut(line, "OBS|"); ok {
						observation = payload
						break
					}
				}
			default:
				t.Fatalf("unknown describe route %q", route)
			}
			var got, want map[string]any
			if err := json.Unmarshal([]byte(observation), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(native), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s, native %s", observation, native)
			}
		})
	}
}

func TestSavedInventoryDescribeTypeRoundTrip(t *testing.T) {
	const class = "InventoryTypeRoundTrip"
	const source = `
@IsTest private class InventoryTypeRoundTrip {
    @IsTest static void verify() {
        Schema.SObjectType token = Schema.getGlobalDescribe().get('AsyncOperationEvent');
        System.assertNotEquals(null, token);
        Schema.DescribeSObjectResult result = token.getDescribe();
        System.assertEquals('AsyncOperationEvent', result.getName());
        System.assertEquals('AsyncOperationEvent', result.getSObjectType().getDescribe().getName());
    }
}`
	_, problem := runTier2SavedProbe(t, "59.0", map[string]string{class: source}, class, "verify")
	if problem != nil {
		t.Fatalf("%s: %s", problem.Type, problem.Message)
	}
}
