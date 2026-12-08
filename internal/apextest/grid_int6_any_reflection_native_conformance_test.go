package apextest

import (
	"fmt"
	"testing"
)

func TestGridInt6AnyReflectionNativeConformance(t *testing.T) {
	// Grid int6 chunks 01, 03 and 05 capture the exact ANY token as Object
	// in saved tests at API 50–61. The latter two cast observations share
	// the same runtime ANY spelling as the direct Type.forName observation.
	// Native rows: json-c78af1cf12d27d73eb9bb3ba,
	// json-1ef77c88d8d933b2581204ed, json-3a9f4c90233b2d649af4ccfd.
	const class = "GridAnyReflectionTest"
	const source = `
@IsTest private class GridAnyReflectionTest {
    @IsTest static void directToken() {
        Type reflected = Type.forName('ANY');
        System.assertNotEquals(null, reflected);
        System.assertEquals('Object', reflected.getName());
    }
    @IsTest static void listElementToken() {
        try {
            Account ignored = (Account)(Object)new List<Object>{1};
            System.assert(false, 'list cast unexpectedly succeeded');
        } catch (TypeException error) {
            String element = error.getMessage().substringBetween('List<', '>');
            System.assertEquals('ANY', element);
            Type reflected = Type.forName(element);
            System.assertNotEquals(null, reflected);
            System.assertEquals('Object', reflected.getName());
        }
    }
}`
	for version := 50; version <= 61; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := listSObjectCastIndex(t, api, map[string]string{class: source})
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
				t.Fatalf("expected two tests, got %+v", run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				if result.Problem != nil {
					t.Errorf("expected Object reflection token, got %+v", result)
				}
			}
		})
	}
}
