package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
)

// An enum of a class comes before its protected field of the same name behind
// the class name, and the field of a class before an inherited private one, in a
// project with a namespace too.
//
// NATIVE UqwPlain UqvOuter internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestNestedTypesBesideFieldsInNamespace(t *testing.T) {
	const client = `public virtual class NstClient {
    public enum Method { GET, POST }
    protected String method;
    protected String url;
    public NstClient() {}
    public NstClient(String url) { this.url = url; }
    public virtual NstClient setMethod(Method value) { method = value.name(); return this; }
    public virtual NstClient setMethod(String value) { method = value; return this; }
    public virtual NstClient header(String name) { return this; }
    public virtual HttpResponse send() { return null; }
}
`
	const sub = `public class NstSub extends NstClient {
    public NstSub(String url) { super(url); }
}
`
	const use = `public with sharing class NstUse {
    static NstClient make() { return new NstClient(); }
    public static void run(String url) {
        HttpResponse a = new NstSub(url).header('a').setMethod(NstClient.Method.GET).header('b').send();
        HttpResponse b = new NstClient(url).setMethod(NstClient.Method.GET).send();
        HttpResponse c = make().header('a').setMethod(NstClient.Method.POST).header('b').send();
        NstClient.Method d = NstClient.Method.GET;
        Object e = NstClient.Method.values();
        String f = NstClient.Method.GET.name();
        HttpResponse g = new NstMissing(url).header('a').setMethod(NstClient.Method.GET).header('b').send();
    }
}
`
	const base = `public virtual class NstLib {
    public virtual class Factory {
        private List<SObjectType> m_objectTypes;
        public Factory(List<SObjectType> t) { m_objectTypes = t.clone(); }
    }
}
`
	const outer = `public class NstOuter {
    public class A extends NstLib.Factory {
        private List<SObjectType> m_objectTypes;
        private NstClient M_Client;
        public A(List<SObjectType> t) { super(t); m_objectTypes = t.clone(); m_client = new NstClient(); }
    }
}
`
	for _, namespace := range []string{"", "tenletters"} {
		t.Run("namespace="+namespace, func(t *testing.T) {
			root := writePlainDeveloperProject(t, "52.0")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"`+namespace+`","sourceApiVersion":"52.0","packageDirectories":[{"path":"other"},{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "other", "README.md"), "none")
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			for name, body := range map[string]string{"NstClient": client, "NstSub": sub, "NstUse": use, "NstLib": base, "NstOuter": outer} {
				writeTestFile(t, filepath.Join(classes, name+".cls"), body)
				writeTestFile(t, filepath.Join(classes, name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>52.0</apiVersion><status>Active</status></ApexClass>`)
			}
			for row := range deployedComponentRows(t, root) {
				if row.file != "NstUse.cls" || !strings.HasPrefix(row.position, "10:") || strings.Contains(row.message, "not visible") {
					t.Errorf("%s %s %q", row.file, row.position, row.message)
				}
			}
		})
	}
}

// The class that writes the path may have the name of the project's namespace.
// The model then finds the type of the path under its qualified name.
//
// NATIVE UqvOuter internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestNestedTypeBesideFieldFromClassNamedLikeNamespace(t *testing.T) {
	for _, caller := range []string{"Acme", "Other"} {
		t.Run(caller, func(t *testing.T) {
			root := writePlainDeveloperProject(t, "54.0")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"pkg","default":true}],"namespace":"acme","sourceApiVersion":"64.0"}`)
			classes := filepath.Join(root, "pkg", "main", "default", "classes")
			for name, body := range map[string]string{
				"NstClient": "public virtual class NstClient {\n    public enum Method { GET, POST }\n    protected String method;\n}\n",
				caller: "public class " + caller + " {\n    public static Object f() { return NstClient.Method.GET; }\n" +
					"    public static Object g() { return new NstMissing(); }\n}\n",
			} {
				writeTestFile(t, filepath.Join(classes, name+".cls"), body)
				writeTestFile(t, filepath.Join(classes, name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>54.0</apiVersion><status>Active</status></ApexClass>`)
			}
			// The unknown class of g shows that the caller was checked.
			missing := false
			for row := range deployedComponentRows(t, root) {
				if row.file != caller+".cls" || !strings.HasPrefix(row.position, "3:") {
					t.Errorf("%s %s %q", row.file, row.position, row.message)
				} else {
					missing = true
				}
			}
			if !missing {
				t.Error("no error for NstMissing")
			}
		})
	}
}
