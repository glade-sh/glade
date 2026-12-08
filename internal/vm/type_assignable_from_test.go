package vm_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestTypeIsAssignableFromArgumentForms(t *testing.T) {
	t.Run("non-Type argument diagnostic", func(t *testing.T) {
		result := sema.AnalyzeAnonymous(typesys.Index{}, "Type target = String.class; Boolean value = target.isAssignableFrom('String');", "67.0")
		for _, diagnostic := range result.Diagnostics {
			if diagnostic.Severity == "error" && strings.Contains(strings.ToLower(diagnostic.Message), "isassignablefrom") {
				return
			}
		}
		t.Fatalf("missing invalid argument diagnostic for isAssignableFrom(String): %v", result.Diagnostics)
	})

	t.Cleanup(apextest.InvalidateRuntimeCaches)
	const api = "67.0"
	root := t.TempDir()
	path := filepath.Join(root, "ReflectionFamily.cls")
	const family = `public class ReflectionFamily {
		public interface Marker {}
		public virtual class Base implements Marker {}
		public abstract class Middle extends Base {}
		public class Child extends Middle {
			public System.Type getType() { return Child.class; }
		}
	}`
	if err := os.WriteFile(path, []byte(family), 0600); err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureStandardObject(&org, "Account")
	const source = `
System.assert(Type.forName('Object').isAssignableFrom(Type.forName('List<Date>')));

ReflectionFamily.Child obj = new ReflectionFamily.Child();
System.assert(ReflectionFamily.Marker.class.isAssignableFrom(obj.getType()));
System.assert(ReflectionFamily.Base.class.isAssignableFrom(Type.forName('ReflectionFamily.Child')));
System.assert(ReflectionFamily.Middle.class.isAssignableFrom(ReflectionFamily.Child.class));
System.assert(!ReflectionFamily.Child.class.isAssignableFrom(ReflectionFamily.Base.class));

System.assert(SObject.class.isAssignableFrom(Account.class));
System.assert(!Account.class.isAssignableFrom(SObject.class));
System.assert(List<String>.class.isAssignableFrom(Type.forName('List<String>')));
System.assert(Map<String,Object>.class.isAssignableFrom(Type.forName('Map<String,Object>')));
System.assert(!List<String>.class.isAssignableFrom(Map<String,Object>.class));
for (Type sourceType : new List<Type>{String.class, Account.class, ReflectionFamily.Marker.class,
		obj.getType(), List<String>.class, Map<String,Object>.class}) {
	System.assert(Object.class.isAssignableFrom(sourceType), sourceType.getName());
}
`
	executeVMNativeCoverageSource(t, index, &org, source, api)
}
