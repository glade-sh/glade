package sema

import "testing"

func TestOmittedOverrideVisibilitySavedSource(t *testing.T) {
	files := map[string]string{
		"Base.cls":  `public virtual class Base { public virtual void run() {} }`,
		"Child.cls": `public class Child extends Base { override void run() {} }`,
	}
	const visibility = "Cannot reduce the visibility of method: void Child.run()"
	const access = "override methods require at least one of the following global, public, protected"
	for _, api := range []string{"50.0", "60.0", "61.0", "64.0", "65.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			if len(result.Diagnostics) == 0 || result.Diagnostics[0].Code != "GLADESEMA016" || result.Diagnostics[0].NativeMessage != visibility {
				t.Fatalf("expected leading visibility diagnostic %q, got %v", visibility, result.Diagnostics)
			}
			if api == "65.0" {
				if len(result.Diagnostics) != 2 || result.Diagnostics[1].Code != "GLADESEMA032" || result.Diagnostics[1].Message != access {
					t.Fatalf("expected trailing override access diagnostic %q, got %v", access, result.Diagnostics)
				}
			} else if len(result.Diagnostics) != 1 {
				t.Fatalf("expected only the visibility diagnostic, got %v", result.Diagnostics)
			}
		})
	}
}

func TestSiblingPrivateMethodRedeclarationSavedTest(t *testing.T) {
	const source = `@IsTest private class PrivateOverride {
    public virtual class Parent { private String who() { return 'base'; } }
    public class Child extends Parent { public String who() { return 'leaf'; } }
}`
	const message = "Non-virtual, non-abstract methods cannot be overridden: String PrivateOverride.Child.who()"
	for _, api := range []string{"60.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"PrivateOverride.cls": source}, api)
			if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA016" || result.Diagnostics[0].NativeMessage != message {
				t.Fatalf("expected sibling redeclaration diagnostic %q, got %v", message, result.Diagnostics)
			}
		})
	}
}

func TestOmittedOverrideVisibilityWithParameters(t *testing.T) {
	files := map[string]string{
		"Base.cls":  `public virtual class Base { public virtual Integer echo(Integer value) { return value; } }`,
		"Child.cls": `public class Child extends Base { override Integer echo(Integer value) { return value; } }`,
	}
	result := analyzeDeclarationProjectWithAPIVersion(t, files, "64.0")
	const want = "Cannot reduce the visibility of method: Integer Child.echo(Integer)"
	if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want {
		t.Fatalf("expected %q, got %v", want, result.Diagnostics)
	}
}
