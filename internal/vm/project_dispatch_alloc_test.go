package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/connectapifixture"
	"github.com/glade-sh/glade/internal/slacklocal"
)

func TestUnrelatedProjectStaticDispatchAllocations(t *testing.T) {
	machine := New(nil)
	machine.SetSlackCatalog(&slacklocal.Catalog{})
	machine.SetConnectAPIProjectFixtures(func() (*connectapifixture.Catalog, error) {
		t.Fatal("unexpected fixture load")
		return nil, nil
	}, nil)
	const callee = "ExampleClass.MixedCaseMethod"
	for _, tc := range []struct {
		name string
		call func() (Value, bool, error)
	}{
		{"Slack", func() (Value, bool, error) { return machine.callSlackStatic(callee, nil) }},
		{"ConnectApi", func() (Value, bool, error) { return machine.callProjectConnectAPIFixture(callee, nil, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(50, func() {
				if _, handled, err := tc.call(); handled || err != nil {
					t.Fatalf("unrelated dispatch = %v, %v", handled, err)
				}
			})
			if allocs != 0 {
				t.Errorf("unrelated dispatch allocated %.0f times per call", allocs)
			}
		})
	}
}
