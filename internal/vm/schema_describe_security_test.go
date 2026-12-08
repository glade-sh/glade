package vm

import "testing"

func TestSchemaAppModuleDescribeSecurity(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, call := range []string{"Schema.getAppDescribe('Sales')", "Schema.getModuleDescribe()", "Schema.getModuleDescribe('Sales')"} {
			t.Run(api+"/"+call, func(t *testing.T) {
				source := "try { " + call + "; return 'allowed'; } catch (Exception e) { return e.getTypeName(); }"
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				org := availabilityRouteOrg("plain")
				machine.SetOrg(&org)
				machine.EnableTestContext()
				got, err := machine.callMethod(Method{
					Name: "DescribeProbe.read", ClassName: "DescribeProbe", IsStatic: true,
					APIVersion: api, SourceContextBound: true, Program: program,
				}, nil, &Result{})
				if err != nil || got.Text != "System.SecurityException" {
					t.Fatalf("got %q, error %v", got.Text, err)
				}
			})
		}
	}
}
