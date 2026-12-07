package vm

import (
	"fmt"
	"testing"
)

func TestOrgLimitsVersionedKeysDifferential(t *testing.T) {
	cases := []struct{ name, api, body string }{
		{"get-all", "51.0", `System.assertEquals(75,OrgLimits.getAll().size());`},
		{"direct-map", "51.0", `System.assertEquals(72,OrgLimits.getMap().size());`},
		{"keyset", "51.0", `Set<String> keys=OrgLimits.getMap().keySet();System.assertEquals(72,keys.size());`},
		{"anonymous-count", "51.0", `System.assertEquals(72,OrgLimits.getMap().keySet().size());`},
		{"captured-50", "50.0", `List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(72,keys.size());`},
		{"captured-53", "53.0", `List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(73,keys.size());`},
		{"captured-57", "57.0", `List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(74,keys.size());`},
		{"uncaptured-62", "62.0", `List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(75,keys.size());`},
		{"uncaptured-69", "69.0", `List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(75,keys.size());`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := CompileAnonymousWithOptions(c.body, CompileOptions{APIVersion: c.api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = New(nil).Execute(p); err != nil {
				t.Fatalf("unexpected behavior: %v", err)
			}
		})
	}
	for _, c := range []struct {
		api   string
		count int
	}{{"51.0", 72}, {"52.0", 73}, {"55.0", 73}, {"56.0", 74}, {"58.0", 74}, {"59.0", 75}, {"68.0", 75}} {
		t.Run("boundary/"+c.api, func(t *testing.T) {
			src := fmt.Sprintf(`List<String> keys=new List<String>(OrgLimits.getMap().keySet());System.assertEquals(%d,keys.size());`, c.count)
			p, err := CompileAnonymousWithOptions(src, CompileOptions{APIVersion: c.api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = New(nil).Execute(p); err != nil {
				t.Fatal(err)
			}
		})
	}
}
