package vm

import "testing"

// The p67_expl* and p68_expl* rows of managed_set_options_standard/org.tsv
// exercise an Account with two fields of the same unqualified name. Use the
// same VM across calls so the explicit namespace choice must end with its query.
func TestManagedCountQueryExplicitNamespaceNative(t *testing.T) {
	org := testDataOrg()
	addSOQLNamespaceCollision(&org, "pkg")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()

	const body = `
Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(explicit).build();
try {
    return 'ROWS=' + Database.countQueryWithBinds(queryText,
        new Map<String, Object>{'val' => val, 'opts' => opts}, AccessLevel.SYSTEM_MODE);
} catch (QueryException e) {
    return 'EXC|' + e.getTypeName() + '|' + e.getMessage();
}`
	for _, version := range []string{"67", "68"} {
		api := version + ".0"
		class := "AccountNamespaceProbe" + version
		program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterClass(Class{
			Name: class, Namespace: "pkg", Access: "global",
			Methods: map[string]Method{"countRows": {
				Name: class + ".countRows", ClassName: class, APIVersion: api,
				Access: "global", IsStatic: true, ReturnType: "String", Program: program,
				Params: []Param{{Name: "queryText", Type: "String"}, {Name: "val", Type: "String"}, {Name: "explicit", Type: "Boolean"}},
			}},
		}); err != nil {
			t.Fatal(err)
		}
	}

	const unqualified = "SELECT COUNT() FROM Account WHERE ReleaseFlag__c = :val SET OPTIONS :opts"
	const qualified = "SELECT COUNT() FROM Account WHERE pkg__ReleaseFlag__c = :val SET OPTIONS :opts"
	const gate = "EXC|System.QueryException|SET OPTIONS key EXPLICITNAMESPACE requires version [intV=264.0,extV=68.0,Winter '27]"
	for _, tc := range []struct {
		row, version, query, value string
		explicit                   bool
		want                       string
	}{
		{"p67_explFalsePkg", "67", unqualified, "packaged", false, gate},
		{"p67_explTrueSub", "67", unqualified, "local", true, gate},
		{"p68_explTrueSub", "68", unqualified, "local", true, "ROWS=1"},
		{"p68_explFalseSub", "68", unqualified, "local", false, "ROWS=0"},
		{"p68_explTruePkg", "68", unqualified, "packaged", true, "ROWS=0"},
		{"p68_explFalsePkg", "68", unqualified, "packaged", false, "ROWS=1"},
		{"p68_explTrueQualPkg", "68", qualified, "packaged", true, "ROWS=1"},
		{"p68_explTrueQualSub", "68", qualified, "local", true, "ROWS=0"},
	} {
		t.Run(tc.row, func(t *testing.T) {
			got, err := machine.CallStatic("pkg.AccountNamespaceProbe"+tc.version+".countRows",
				[]Value{String(tc.query), String(tc.value), Bool(tc.explicit)})
			if err != nil || got.Kind != ValueString || got.Text != tc.want {
				t.Fatalf("native %q, got %v (error %v)", tc.want, got, err)
			}
		})
	}
}
