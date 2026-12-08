package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Native grid fixture-6923e22b70d2ef1808a6 (chunk 09) and
// fixture-c86ea5a922d076583698 (chunk 04) both report present=false at
// APIs 50–58 and present=true at API 59 for the default Developer shape.
func TestGridInt6PrivacyRequestGlobalDescribeNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{
		project.StandardFieldEditionDeveloper,
		project.PlainDeveloperObjectShape,
	})
	storage.EnsureStandardObject(&org, "PrivacyRTBFRequest")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()

	const source = `
Map<String, Schema.SObjectType> schemaTypes = Schema.getGlobalDescribe();
System.assertEquals(%t, schemaTypes.containsKey('PrivacyRTBFRequest'));
`
	for i, major := range []int{59, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59} {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			body, err := CompileAnonymousWithOptions(fmt.Sprintf(source, major >= 59), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			class := fmt.Sprintf("PrivacyRequestProbe%d", i)
			name := class + ".probe"
			if err := machine.RegisterMethod(Method{
				ClassName: class, Name: name, APIVersion: api, IsStatic: true,
				Access: "public", ReturnType: "void", Program: body,
			}); err != nil {
				t.Fatal(err)
			}
			invoke, err := CompileAnonymous(name + "();")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(invoke, class); err != nil {
				t.Fatal(err)
			}
		})
	}
}
