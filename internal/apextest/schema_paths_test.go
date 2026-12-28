package apextest

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE schema_paths/org.tsv, anonymous and saved tests in a plain Developer org.
func TestSchemaPathsNative(t *testing.T) {
	compareSchemaPaths(t, "testdata/conformance/schema_paths", 60)
}

// NATIVE catalog_paths/org.tsv, history attributes and bound handles in saved code.
func TestCatalogPathsNative(t *testing.T) {
	compareSchemaPaths(t, "testdata/conformance/catalog_paths", 12)
}

func compareSchemaPaths(t *testing.T, dir string, count int) {
	t.Helper()
	rows := readRouteRows(t, dir)
	if len(rows) != count {
		t.Fatalf("got %d observations, want %d", len(rows), count)
	}
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	inBothTiers(t, func(t *testing.T) {
		fixtures := map[string]*routeRowsFixture{}
		checked := 0
		for _, c := range cases {
			id := c["id"]
			for _, api := range strings.Fields(c["api"]) {
				row := routeRowFor(t, rows, id, api)
				checked++
				if fixtures[api] == nil {
					fixtures[api] = newRouteRowsFixture(t, dir, api)
				}
				f := fixtures[api]
				t.Run(api+"/"+id, func(t *testing.T) {
					want := row.fields["outcome"]
					if row.fields["route"] == "istest" {
						expected, got := nativeTestMethods(want), f.istest(id)
						if len(expected) == 0 || !maps.Equal(got, expected) {
							t.Errorf("%s\ngot %q, want %q", row.cite(id, dir), got, expected)
						}
						return
					}
					if got := declaredTypeAnonymous(f, id+".apex"); got != want || want == "" {
						t.Errorf("%s\ngot %q, want %q", row.cite(id, dir), got, want)
					}
				})
			}
		}
		if checked != count {
			t.Fatalf("checked %d observations, want %d", checked, count)
		}
	})
}

// Keep accepted paths working through helpers, bind maps and child queries.
// NATIVE schema_paths/org.tsv and qualified_receivers/org.tsv.
func TestSchemaPathControls(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			checkApexStatements(t, api, map[string]string{
				"PathBase":  "public virtual class PathBase { public static Account account = new Account(Name='row'); }",
				"PathRelay": "public class PathRelay extends PathBase { public static String read(Account account) { return account.Name; } }",
			}, nil, `
				System.assertEquals('row', PathRelay.read(PathBase.account));
				System.assertEquals('Name', Account.Fields.Name.getDescribe().getName());
				Database.queryWithBinds('SELECT Id, What.Name FROM Task WHERE Subject = :s',
					new Map<String,Object>{'s' => 'control'}, AccessLevel.USER_MODE);
				Database.query('SELECT Id,(SELECT What.Name FROM Tasks) FROM Account');
				Database.query('SELECT Id,(SELECT LastName FROM Contacts) FROM Account');
				Database.query('SELECT TYPEOF What WHEN Account THEN Industry END FROM Task');
			`)
		})
	}
}
