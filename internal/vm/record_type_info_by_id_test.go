package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Snapshot the by-ID lookups on v040-int3 (ba6e14926) across the v0.4.0 API
// range. The opaque stored suffix comes from the payload1 regression at
// d76035e2d, where rebuilding the checksum alone could lose the short lookup.
func TestExecDescribeRecordTypeInfoByIDLookupForms(t *testing.T) {
	const id15 = "012000000000Ab1"
	id18 := storage.ID18(id15)
	mixedSuffix := id18[:16] + strings.ToLower(id18[16:])
	queries := []struct {
		name string
		text string
		want bool
	}{
		{"short", id15, true},
		{"checksum", id18, true},
		{"mixedSuffix", mixedSuffix, true},
		{"opaqueSuffix", id15 + "ZZZ", true},
		{"otherBody", storage.ID18("012000000000ab1"), false},
	}
	maps := []struct {
		name    string
		keyType string
	}{
		{"byId", "Id"},
		{"byString", "String"},
	}

	var source strings.Builder
	source.WriteString("Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();\n")
	for _, m := range maps {
		fmt.Fprintf(&source, "Map<%s, Schema.RecordTypeInfo> %s = d.getRecordTypeInfosById();\n", m.keyType, m.name)
	}
	for _, query := range queries {
		fmt.Fprintf(&source, "String %sText = '%s'; Id %sId = %sText;\n", query.name, query.text, query.name, query.name)
		for _, m := range maps {
			for _, suffix := range []string{"Text", "Id"} {
				key := query.name + suffix
				fmt.Fprintf(&source, "Boolean %s_%s_contains = %s.containsKey(%s);\n", m.name, key, m.name, key)
				fmt.Fprintf(&source, "Schema.RecordTypeInfo %s_%s_get = %s.get(%s);\n", m.name, key, m.name, key)
			}
		}
	}

	for major := 62; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source.String(), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			storedIDs := []struct{ name, text string }{
				{"storedShort", id15},
				{"storedChecksum", id18},
				{"storedOpaqueSuffix", id15 + "ZZZ"},
			}
			for _, stored := range storedIDs {
				t.Run(stored.name, func(t *testing.T) {
					org := testDataOrg()
					org.APIVersion = api
					account := org.Objects["Account"]
					account.Definition.RecordTypes = []storage.RecordTypeInfo{
						{ID: storage.ID(stored.text), DeveloperName: "Business", Name: "Business Account", Active: true},
					}
					org.Objects["Account"] = account
					machine := New(nil)
					machine.SetOrg(&org)
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					for _, query := range queries {
						for _, m := range maps {
							for _, suffix := range []string{"Text", "Id"} {
								key := query.name + suffix
								prefix := m.name + "_" + key
								if got := result.Vars[prefix+"_contains"]; got.Kind != ValueBool || got.Bool != query.want {
									t.Errorf("%s.containsKey(%s) = %v, want %t", m.name, key, got, query.want)
								}
								got := result.Vars[prefix+"_get"]
								if query.want {
									if got.Type != "Schema.RecordTypeInfo" || got.Fields["developerName"].Text != "Business" {
										t.Errorf("%s.get(%s) = %v, want Business record type", m.name, key, got)
									}
								} else if got.Kind != ValueNull {
									t.Errorf("%s.get(%s) = %v, want null", m.name, key, got)
								}
							}
						}
					}
				})
			}
		})
	}
}
