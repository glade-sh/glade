package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// The describe maps of Profile and PermissionSet hold these permission fields
// in each captured org shape and source API version. The administrator has all
// of them but the ones in administrator.tsv.
func TestPermissionFieldsByShapeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_fields_by_shape"
	const source = `List<String> found = new List<String>();
for (String name : Profile.SObjectType.getDescribe().fields.getMap().keySet()) if (name.startsWithIgnoreCase('permissions')) found.add('Profile.' + name.toLowerCase());
for (String name : PermissionSet.SObjectType.getDescribe().fields.getMap().keySet()) if (name.startsWithIgnoreCase('permissions')) found.add('PermissionSet.' + name.toLowerCase());
System.debug(String.join(found, ','));`
	const administrator = `List<String> held = new List<String>();
for (String objectName : new List<String>{'Profile', 'PermissionSet'}) {
	List<String> names = new List<String>();
	for (String name : Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap().keySet()) if (name.startsWithIgnoreCase('permissions') && !name.equalsIgnoreCase('PermissionSetGroupId')) names.add(name.toLowerCase());
	SObject row = Database.query('SELECT ' + String.join(names, ',') + ' FROM ' + objectName + ' WHERE ' + (objectName == 'Profile' ? '' : 'Profile.') + 'Name = \'System Administrator\'')[0];
	for (String name : names) if (row.get(name) != true) held.add(objectName + '.' + name.substring(11));
}
System.debug(String.join(held, ','));`
	load := func(name string) map[[2]string][]string {
		cells := map[[2]string][]string{}
		for _, row := range tier2NativeRows(t, filepath.Join(dir, name)) {
			for _, shape := range strings.Split(row[1], ",") {
				for _, api := range strings.Split(row[2], ",") {
					cells[[2]string{shape, api}] = append(cells[[2]string{shape, api}], row[0])
				}
			}
		}
		return cells
	}
	native, withheld := load("org.tsv"), load("administrator.tsv")
	if len(native) != 187 {
		t.Fatalf("captured shape and API pairs = %d", len(native))
	}
	for cell, names := range native {
		shape, api := cell[0], cell[1]+".0"
		runConformanceSubtestParallel(t, shape+"/"+api, func(t *testing.T) {
			want := []string{"PermissionSet.permissionsetgroupid", "PermissionSet.permissionsinstallpackaging"}
			for _, name := range names {
				want = append(want, "Profile.permissions"+name)
				if name != "installmultiforce" {
					want = append(want, "PermissionSet.permissions"+name)
				}
			}
			definition, err := os.ReadFile(filepath.Join(dir, "shapes", shape+".json"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if err != nil {
				t.Fatal(err)
			}
			compare := func(kind string, want []string, debug []string) {
				got := strings.Split(strings.Join(debug, "\n"), ",")
				var missing, extra []string
				for _, name := range want {
					if !slices.Contains(got, name) {
						missing = append(missing, name)
					}
				}
				for _, name := range got {
					if !slices.Contains(want, name) {
						extra = append(extra, name)
					}
				}
				if len(missing) != 0 || len(extra) != 0 {
					t.Errorf("%s: missing %v, not native %v", kind, missing, extra)
				}
			}
			compare("fields", want, result.Debug)
			if len(withheld[cell]) == 0 {
				return
			}
			want = nil
			for _, name := range withheld[cell] {
				want = append(want, "Profile."+name, "PermissionSet."+name)
			}
			if program, err = vm.CompileAnonymousWithOptions(administrator, vm.CompileOptions{APIVersion: api}); err != nil {
				t.Fatal(err)
			}
			if result, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) }); err != nil {
				t.Fatal(err)
			}
			compare("administrator", want, result.Debug)
		})
	}
}

// From API 56 a class can name and query exactly the permission fields of the
// describe map of its org shape.
func TestPermissionTokensByShapeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_fields_by_shape"
	native := map[[2]string]map[string]bool{}
	names := map[string]bool{}
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		names[row[0]] = true
		for _, shape := range strings.Split(row[1], ",") {
			for _, api := range strings.Split(row[2], ",") {
				cell := [2]string{shape, api}
				if native[cell] == nil {
					native[cell] = map[string]bool{}
				}
				native[cell][row[0]] = true
			}
		}
	}
	for cell, fields := range native {
		if cell[1] != "62" && cell[1] != "68" {
			continue
		}
		runConformanceSubtestParallel(t, cell[0]+"/"+cell[1], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+cell[1]+`.0"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "shapes", cell[0]+".json")))
			for name := range names {
				for form, expression := range map[string]string{"Token": "Profile.Permissions" + name, "Query": "[SELECT Id, Permissions" + name + " FROM Profile LIMIT 1]"} {
					path := filepath.Join(root, "force-app/main/default/classes", form+name+".cls")
					writeFile(t, path, "@IsTest private class "+form+name+" { @IsTest static void run() { Object o = "+expression+"; } }")
					writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+cell[1]+`.0</apiVersion><status>Active</status></ApexClass>`)
				}
			}
			failed := map[string]bool{}
			for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
				if item.Severity == diagnostic.Error {
					failed[strings.TrimSuffix(filepath.Base(item.File), ".cls")] = true
				}
			}
			for name := range names {
				for _, form := range []string{"Token", "Query"} {
					if failed[form+name] == fields[name] {
						t.Errorf("%s %s compiles = %t, native %t", form, name, !failed[form+name], fields[name])
					}
				}
			}
		})
	}
}

// The describe result of each field that API 68 added late.
func TestPermissionFieldFacetsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_fields_by_shape"
	definition, err := os.ReadFile(filepath.Join(dir, "shapes/P0.json"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = "68.0"
	runtime := CompileProjectRuntimeForRequest(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	checked := 0
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "facets.tsv")) {
		native, inMap := strings.CutPrefix(row[3], "map/")
		if row[2] != "68.0" || !inMap {
			continue
		}
		checked++
		program, err := vm.CompileAnonymousWithOptions(`Schema.DescribeFieldResult d = `+row[0]+`.SObjectType.getDescribe().fields.getMap().get('`+row[1]+`').getDescribe();
System.debug(d.getType() + '/' + d.getLabel() + '/n' + d.isNillable() + '/a' + d.isAccessible() + '/c' + d.isCreateable() + '/u' + d.isUpdateable() + '/f' + d.isFilterable() + '/s' + d.isSortable() + '/g' + d.isGroupable() + '/d' + d.getDefaultValue() + '/q' + Database.query('SELECT `+row[1]+` FROM `+row[0]+` WHERE `+map[string]string{"Profile": "Name", "PermissionSet": "Profile.Name"}[row[0]]+` = \'System Administrator\'')[0].get('`+row[1]+`'));`, vm.CompileOptions{APIVersion: "68.0"})
		if err != nil {
			t.Fatal(err)
		}
		result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
		if got := strings.Join(result.Debug, "\n"); err != nil || got != native {
			t.Errorf("%s.%s = %q %v, native %q", row[0], row[1], got, err, native)
		}
	}
	if checked != 14 {
		t.Errorf("captured facets checked = %d", checked)
	}
}

// Every permission field of a shape has the same describe flags.
func TestPermissionFieldFlagsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_fields_by_shape"
	rows := tier2NativeRows(t, filepath.Join(dir, "describe_flags", "org.tsv"))
	if len(rows) != 2*19*2*9 {
		t.Fatalf("captured flags = %d", len(rows))
	}
	cells := map[[2]string][][]string{}
	for _, row := range rows {
		cells[[2]string{row[0], row[1]}] = append(cells[[2]string{row[0], row[1]}], row)
	}
	for cell, rows := range cells {
		runConformanceSubtestParallel(t, cell[0]+"/"+cell[1], func(t *testing.T) {
			definition, err := os.ReadFile(filepath.Join(dir, "shapes", cell[0]+".json"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+cell[1]+`"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = cell[1]
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			for _, row := range rows {
				program, err := vm.CompileAnonymousWithOptions(`Integer yes = 0; Integer no = 0;
Map<String, Schema.SObjectField> m = `+row[2]+`.SObjectType.getDescribe().fields.getMap();
for (String k : m.keySet()) if (k.startsWithIgnoreCase('permissions') && k.toLowerCase() != 'permissionsetgroupid') { if (m.get(k).getDescribe().`+row[3]+`()) yes++; else no++; }
System.debug(yes + '/' + no);`, vm.CompileOptions{APIVersion: cell[1]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				if got, native := strings.Join(result.Debug, "\n"), row[4]+"/"+row[5]; err != nil || got != native {
					t.Errorf("%s %s = %q %v, native %q", row[2], row[3], got, err, native)
				}
			}
		})
	}
}

// A class can name and query a permission field that a later API version
// introduced before API 56, and from the version that introduced it. In
// between it does not compile.
func TestPermissionTokenVersionsNativeConformance(t *testing.T) {
	rows := tier2NativeRows(t, "testdata/conformance/permission_fields_by_shape/tokens.tsv")
	if len(rows) != 1706 {
		t.Fatalf("captured tokens = %d", len(rows))
	}
	groups := map[[2]string][][]string{}
	for _, row := range rows {
		groups[[2]string{row[2], row[3]}] = append(groups[[2]string{row[2], row[3]}], row)
	}
	for group, rows := range groups {
		runConformanceSubtestParallel(t, group[1]+"/"+group[0], func(t *testing.T) {
			api := group[0]
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			definition, err := os.ReadFile("testdata/conformance/permission_fields_by_shape/shapes/P0.json")
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			if group[1] == "istest" {
				failed := map[string]string{}
				for i, row := range rows {
					path := filepath.Join(root, fmt.Sprintf("force-app/main/default/classes/Token%d.cls", i))
					writeFile(t, path, fmt.Sprintf("@IsTest private class Token%d {\n    @IsTest static void observe() {\n        List<%s> r = [SELECT Id, %s FROM %[2]s LIMIT 1];\n        System.debug(%[2]s.%[3]s.getDescribe().getName());\n    }\n}\n", i, row[0], row[1]))
					writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				}
				for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if item.Severity == diagnostic.Error {
						failed[strings.TrimSuffix(filepath.Base(item.File), ".cls")] = item.Message
					}
				}
				for i, row := range rows {
					if message := failed[fmt.Sprintf("Token%d", i)]; (message != "") != (row[4] == "unknown") {
						t.Errorf("%s.%s in a class: error = %q, native %s", row[0], row[1], message, row[4])
					}
				}
				return
			}
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			run := func(source string) (string, error) {
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					return "", err
				}
				for _, item := range sema.AnalyzeAnonymous(index, source, api).Diagnostics {
					if item.Severity == diagnostic.Error {
						return "", errors.New(item.Message)
					}
				}
				result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				return strings.Join(result.Debug, "\n"), err
			}
			for _, row := range rows {
				token, err := run("Schema.DescribeFieldResult d = Schema.SObjectType." + row[0] + ".fields." + row[1] + "; System.debug(d.isAccessible() + '|' + d.isCreateable() + '|' + d.isUpdateable());")
				accessible := "true|true|true"
				if row[0] == "Profile" && api <= "52.0" {
					accessible = "true|false|true" // describe_flags/org.tsv: not createable
				}
				got := map[string]string{accessible: "accessible", "false|false|false": "inaccessible"}[token]
				if err != nil {
					got = "unknown"
					if want := "Variable does not exist: " + row[1]; !strings.Contains(err.Error(), want) {
						t.Errorf("%s.%s token error = %v", row[0], row[1], err)
					}
				}
				if got != row[4] {
					t.Errorf("%s.%s token = %q %v, native %s", row[0], row[1], token, err, row[4])
				}
				_, err = run("List<" + row[0] + "> r = [SELECT Id, " + row[1] + " FROM " + row[0] + " LIMIT 1];")
				got = "queried"
				if err != nil {
					got = "unknown"
					if want := "No such column '" + row[1] + "' on entity '" + row[0] + "'"; !strings.Contains(err.Error(), want) {
						t.Errorf("%s.%s query error = %v", row[0], row[1], err)
					}
				}
				if got != row[5] {
					t.Errorf("%s.%s query = %v, native %s", row[0], row[1], err, row[5])
				}
			}
		})
	}
}

// An ordinary class sees the same tokens as a test class and anonymous Apex.
func TestPermissionTokenOrdinaryClassNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_fields_by_shape"
	rows := tier2NativeRows(t, filepath.Join(dir, "ordinary-class.tsv"))
	if len(rows) != 5*2*2*6 {
		t.Fatalf("captured outcomes = %d", len(rows))
	}
	for _, row := range rows {
		if row[1] != "anonymous" {
			continue
		}
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+row[2]+`"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "shapes/P0.json")))
			path := filepath.Join(root, "force-app/main/default/classes/N1Ord.cls")
			writeFile(t, path, readTestFile(t, filepath.Join(dir, "N1Ord.cls")))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+row[2]+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			for _, item := range sema.Analyze(index).Diagnostics {
				if item.Severity == diagnostic.Error {
					t.Fatal(item.Message)
				}
			}
			org := orgFromIndex(index)
			org.APIVersion = row[2]
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			program, err := vm.CompileAnonymousWithOptions("System.debug(N1Ord."+row[0]+"());", vm.CompileOptions{APIVersion: row[2]})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if got := strings.Join(result.Debug, "\n"); err != nil || got != row[3] {
				t.Errorf("glade = %q %v, native %q", got, err, row[3])
			}
		})
	}
}
