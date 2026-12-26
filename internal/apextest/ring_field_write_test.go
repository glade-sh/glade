package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An object that names itself, directly or through another one. A write through
// the ring reaches the field that the path went through, and it stays written.
// The answers are Salesforce's, API 67.0, in a test and in anonymous Apex.
func TestWriteThroughAnObjectThatNamesItself(t *testing.T) {
	const knot = `public virtual class Knot {
	public Knot link; public String name; public Integer count = 0; public List<Knot> many = new List<Knot>();
	public Knot(String n) { name = n; }
	public void turn(Knot to) { link.link = to; }
	public void deep(Knot to) { this.link.link.link = to; }
}`
	const self = "Knot kept = new Knot('kept'); kept.link = kept; "
	const pair = "Knot a = new Knot('a'); Knot b = new Knot('b'); a.link = b; b.link = a; "
	forms := []struct{ body, says, want string }{
		{self + "Knot fresh = new Knot('fresh'); kept.link.link = fresh;", "kept.link.name", "fresh"},
		{self + "kept.link.link = new Knot('fresh');", "kept.link.name", "fresh"},
		{pair + "a.link.link.link = new Knot('c');", "a.link.name + b.link.name", "ca"},
		{self + "kept.link.link = null;", "'' + (kept.link == null)", "true"},
		{self + "kept.link.link.count = 5; kept.link.count++;", "'' + kept.count + kept.link.count", "66"},
		{self + "kept.turn(new Knot('fresh'));", "kept.link.name", "fresh"},
		{self + "kept.deep(new Knot('fresh'));", "kept.link.name", "fresh"},
		{pair + "a.many.add(a); a.many[0].link.link = new Knot('c');", "a.link.name + b.link.name", "bc"},
	}
	var test strings.Builder
	test.WriteString("@IsTest private class KnotTest {\n")
	for i, form := range forms {
		fmt.Fprintf(&test, "\tstatic String ask%d() { %s return %s; }\n\t@IsTest static void form%d() { for (Integer i = 0; i < 3; i++) { System.debug(ask%d()); } }\n", i, form.body, form.says, i, i)
	}
	test.WriteString("}\n")
	for _, api := range []string{"50.0", "67.0"} {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		for name, source := range map[string]string{"Knot": knot, "KnotTest": test.String()} {
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				said := runProgram(t, root, bound, bound)
				for i, form := range forms {
					if got, want := said[fmt.Sprintf("KnotTest.form%d", i)], []string{form.want, form.want, form.want, "ends pass"}; !slices.Equal(got, want) {
						t.Errorf("%s %s\ngot  %q\nwant %q", form.body, form.says, got, want)
					}
				}
			})
		}
	}
}
