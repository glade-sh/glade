package compile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// An object shorthand in a template expression makes the compiler write
// JavaScript that does not parse, and Salesforce refuses a bundle that imports
// such a template. The rows are testdata/conformance/template_module_errors and,
// for dbl67 to pair68, the deploys described in
// template_expression_errors/RUN-FACTS.txt and the dObjPair rows beside it.
// helper68 and lazy68 are local controls.
func TestTemplateShorthandNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	type bundle struct {
		name, api string
		files     map[string]string
		meta      string
		want      string
	}
	body, err := os.ReadFile(filepath.Join("testdata", "conformance", "template_module_errors", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	if lines[0] != "bundle\tapi\tfiles\tstatus\tproblem" || len(lines) != 15 {
		t.Fatalf("invalid native table: %d rows", len(lines))
	}
	var cases []bundle
	for _, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			t.Fatalf("invalid native row %q", line)
		}
		row := bundle{name: fields[0], api: fields[1]}
		if err := json.Unmarshal([]byte(fields[2]), &row.files); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(fields[4]), &row.want); err != nil {
			t.Fatal(err)
		}
		if (fields[3] == "Succeeded") != (row.want == "") {
			t.Fatalf("invalid native status %q", line)
		}
		cases = append(cases, row)
	}
	component := func(name, api, expression, want string) bundle {
		class := strings.ToUpper(name[:1]) + name[1:]
		return bundle{name: name, api: api, want: want, files: map[string]string{
			name + ".js":   "import { LightningElement } from 'lwc';\nexport default class " + class + " extends LightningElement {\n    a = 'a';\n}\n",
			name + ".html": "<template><p>" + expression + "</p></template>\n",
		}}
	}
	refused := func(name string) string {
		return "[Line: 8, Col: 8] LWC1002: Error in module resolution: " + name + ".html (8:8): Error when using sourcemap for reporting an error: Can't resolve original location of error."
	}
	for _, api := range []string{"67", "68"} {
		cases = append(cases,
			component("dbl"+api, api+".0", "{{a}}", refused("dbl"+api)),
			component("paren"+api, api+".0", "{({a})}", refused("paren"+api)),
			component("pair"+api, api+".0", "{{a: a}}", ""))
	}
	// The module has only a named export, so the compiler imports no template.
	helper := component("helper68", "68.0", "{{a}}", "")
	helper.files["helper68.js"] = "export const value = 1;\n"
	// Not captured: a template loaded with import() is accepted.
	lazy := component("lazy68", "68.0", "{a}", "")
	lazy.files["other.html"] = "<template><p>{({a})}</p></template>\n"
	lazy.files["lazy68.js"] = strings.Replace(lazy.files["lazy68.js"], "a = 'a';\n", "a = 'a';\n    load() { return import('./other.html'); }\n", 1)
	lazy.meta = "<capabilities><capability>lightning__dynamicComponent</capability></capabilities>"
	cases = append(cases, helper, lazy)

	root := t.TempDir()
	for _, c := range cases {
		target := filepath.Join(root, "force-app", "main", "default", "lwc", c.name)
		for file, text := range c.files {
			writeCompileFixtureFile(t, filepath.Join(target, file), text)
		}
		writeCompileFixtureFile(t, filepath.Join(target, c.name+".js-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+c.api+`</apiVersion><isExposed>false</isExposed>`+c.meta+`</LightningComponentBundle>`)
	}
	writeCompileFixtureFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := CompileBatch(p, Options{OutDir: filepath.Join(root, "batch")})
	if err != nil {
		t.Fatal(err)
	}
	// Salesforce names the directory of its own compiler in a CSS error.
	compilerHome := regexp.MustCompile(`Cause: \S*/`)
	// Known difference: Salesforce reports the end of this script one line
	// earlier (8:1), as if the file had no final newline.
	differs := map[string]string{"badJs68": `[Line: 9, Col: 0] LWC1503: Parsing error: Unexpected token, expected "," (9:0)`}
	for _, c := range cases {
		if got, known := differs[c.name]; known {
			c.want = got
		}
		key := "force-app/main/default/lwc/" + c.name
		one := compileCaseProject(p, filepath.Join(root, filepath.FromSlash(key)))
		// Alone, a bundle answers as it does among its neighbors.
		alone, err := CompileBatch(one, Options{OutDir: filepath.Join(root, "alone", c.name)})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Compile(one, Options{OutDir: filepath.Join(root, "single", c.name)}); (err != nil) != (c.want != "") {
			t.Errorf("%s single: want %q; got %v", c.name, c.want, err)
		}
		for route, result := range map[string]BundleResult{"batch": batch[key], "alone": alone[key]} {
			got := ""
			if len(result.DeploymentDiagnostics) > 0 {
				got = result.DeploymentDiagnostics[0]
			}
			if (result.Err != nil) != (c.want != "") || compilerHome.ReplaceAllString(got, "Cause: ") != compilerHome.ReplaceAllString(c.want, "Cause: ") {
				t.Errorf("%s %s: want %q; got %q (%v)", c.name, route, c.want, result.DeploymentDiagnostics, result.Err)
			}
		}
	}
}
