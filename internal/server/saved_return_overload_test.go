package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSavedReturnOverloadValidity(t *testing.T) {
	const api = "67.0"
	p := project.Project{Root: t.TempDir(), SourceAPIVersion: api}
	add := func(name, body string) string {
		path := filepath.Join(p.Root, name+".cls")
		writeServerTestFile(t, path, body)
		writeServerTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		p.ApexFiles = append(p.ApexFiles, path)
		return path
	}
	const provider = `public class ReviewProvider {
		public enum Hue { Red }
		public static Datetime moment(Hue h) { return Datetime.now(); }
		public static Datetime moment(Integer i) { return Datetime.now(); }
	}`
	path := add("ReviewProvider", provider)
	for name, arg := range map[string]string{"EnumCaller": "ReviewProvider.Hue.Red", "IntegerCaller": "7"} {
		add(name, "public class "+name+" { public static void run() { Long n = ReviewProvider.moment("+arg+").addDays(2).getTime(); } }")
	}
	org := storage.NewOrgState()
	srv := New(&org)
	defer srv.Close()
	changed := strings.Replace(provider, "Datetime moment(Hue", "Object moment(Hue", 1)
	for _, source := range []string{provider, changed, strings.Replace(changed, "Object moment(", "Object MOMENT(", 1)} {
		writeServerTestFile(t, path, source)
		meta, err := NewSourceMetadataFromProject(p)
		if err != nil {
			t.Fatal(err)
		}
		srv.ReloadProjectState(meta, typesys.Build(p, schema.Schema{}), nil, nil)
		for _, name := range []string{"EnumCaller", "IntegerCaller"} {
			valid := source == provider || name == "IntegerCaller"
			query := "SELECT Name, IsValid FROM ApexClass WHERE Name = '" + name + "'"
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/query?q="+url.QueryEscape(query), nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Name":"`+name+`"`) || !strings.Contains(rec.Body.String(), fmt.Sprintf(`"IsValid":%t`, valid)) {
				t.Errorf("%s IsValid want %t, got %d %s", name, valid, rec.Code, rec.Body)
			}
			got := toolingDeclarationResponse(t, srv, "tooling-rest", api, []byte("Type ref = "+name+".class;"))
			if got["compiled"] != fmt.Sprint(valid) || got["success"] != fmt.Sprint(valid) || (!valid && !strings.Contains(got["compileProblem"], "Class "+name+" : Method does not exist or incorrect signature: void addDays(Integer) from the type Object")) {
				t.Errorf("%s class literal: %v", name, got)
			}
		}
	}
}
