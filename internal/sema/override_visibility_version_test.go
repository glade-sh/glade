package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestOmittedOverrideVisibilityCapturedVersions(t *testing.T) {
	// NATIVE override_visibility_window/org.tsv:2-22: the omitted-access
	// override of a public virtual method is rejected at 49 through 68.
	files := map[string]string{
		"Base.cls":  `public virtual class Base { public virtual void run() {} }`,
		"Child.cls": `public class Child extends Base { override void run() {} }`,
	}
	for _, api := range []string{"24.0", "40.0", "48.0", "49.0", "50.0", "63.0", "64.0", "65.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			for _, diag := range result.Diagnostics {
				if strings.Contains(diag.NativeMessage, "Cannot reduce the visibility of method") {
					return
				}
			}
			t.Fatalf("API %s lacks native visibility diagnostic: %v", api, result.Diagnostics)
		})
	}
}

// NATIVE apex_access_modifier_boundary/org.tsv: the protected virtual
// parent also requires the overriding method to retain its visibility.
func TestOmittedOverrideVisibilityProtectedBase(t *testing.T) {
	files := map[string]string{
		"Base.cls":  `public virtual class Base { protected virtual void run() {} }`,
		"Child.cls": `public class Child extends Base { override void run() {} }`,
	}
	for _, api := range []string{"50.0", "64.0", "65.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			for _, diag := range result.Diagnostics {
				if strings.Contains(diag.NativeMessage, "Cannot reduce the visibility of method") {
					return
				}
			}
			t.Fatalf("API %s lacks native visibility diagnostic: %v", api, result.Diagnostics)
		})
	}
}

// The anonymous local-class shape was captured at these request versions.
func TestOmittedOverrideVisibilityAnonymousNativeConformance(t *testing.T) {
	files := map[string]string{
		"Base.cls":  `class Base { public virtual void run() {} }`,
		"Child.cls": `class Child extends Base { override void run() {} }`,
	}
	for _, api := range []string{"40.0", "48.0", "50.0", "64.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeCapturedAnonymousDeclarations(t, api, typesys.Index{}, files)
			for _, diag := range result.Diagnostics {
				if strings.Contains(diag.NativeMessage, "Cannot reduce the visibility of method") {
					return
				}
			}
			t.Fatalf("missing native visibility diagnostic: %v", result.Diagnostics)
		})
	}
}

// Older @IsTest owners have no native capture; keep the base behavior when
// scratch-org capacity prevents probing this declaration context.
func TestOmittedOverrideOldTestOwnerKeepsBaseBehavior(t *testing.T) {
	files := map[string]string{
		"Base.cls":  `public virtual class Base { public virtual void run() {} }`,
		"Child.cls": `@IsTest private class Child extends Base { override void run() {} @IsTest static void probe() {} }`,
	}
	for _, tc := range []struct {
		api  string
		want bool
	}{{"24.0", false}, {"40.0", false}, {"48.0", false}, {"49.0", true}} {
		t.Run(tc.api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, files, tc.api)
			found := false
			for _, diag := range result.Diagnostics {
				if strings.Contains(diag.NativeMessage, "Cannot reduce the visibility of method") {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("visibility diagnostic = %v, want %v: %v", found, tc.want, result.Diagnostics)
			}
		})
	}
}
