package vm

import "testing"

func TestAuraHandledExceptionMessageUsesRuntimeIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, expression, message  string
		testContext, platformClass bool
	}{
		{"sourceAnonymous", "new AuraHandledException('owned source message')", "owned source message", false, false},
		{"sourceIsTest", "new AuraHandledException('owned source message')", "owned source message", true, false},
		{"platformIsTest", "new System.AuraHandledException('owned platform payload')", "Script-thrown exception", true, false},
		{"registeredPlatformIsTest", "new AuraHandledException('owned platform payload')", "Script-thrown exception", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := New(nil)
			if err := machine.RegisterClass(Class{Name: "AuraHandledException", SuperClass: "Exception", APIVersion: "67.0", PlatformType: tc.platformClass}); err != nil {
				t.Fatal(err)
			}
			if tc.testContext {
				machine.EnableTestContext()
			}
			program, err := CompileAnonymousWithOptions(
				"Exception e = "+tc.expression+";\nString expected = '"+tc.message+"';\n"+`
System.assertEquals(expected, e.getMessage());
System.assert(e.toString().endsWith(': ' + expected), e.toString());
System.assert(String.valueOf(e).endsWith(': ' + expected), String.valueOf(e));
try {
	throw e;
} catch (Exception caught) {
	System.assertEquals(expected, caught.getMessage());
	System.assert(caught.toString().endsWith(': ' + expected), caught.toString());
	System.assert(String.valueOf(caught).endsWith(': ' + expected), String.valueOf(caught));
}
`, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
