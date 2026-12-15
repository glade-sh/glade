package vm

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDataWeaveUnavailableReportsUnsupported(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	program, err := CompileAnonymous(`DataWeave.Script.createScript('greeting').execute();`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.Metadata.DataWeaveResources = []storage.DataWeaveResourceMetadata{{
		Name: "greeting", Content: "%dw 2.0\noutput application/json\n---\n'hello'",
		APIVersion: "62.0", ContentPath: "force-app/main/default/dw/greeting.dwl",
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" || !strings.Contains(err.Error(), "glade toolchain install dataweave --engine-from") {
		t.Fatalf("error = %v, want unsupported feature with DataWeave installation guidance", err)
	}
	if !errors.Is(err, gladehome.ErrDataWeaveToolchainMissing) {
		t.Fatalf("error = %v, want missing toolchain cause", err)
	}
}

func TestDataWeaveExecutionErrorGuidance(t *testing.T) {
	const privateDetail = "/private/fixture/glade-dataweave"
	for kind, want := range map[string]string{
		"toolchain": "could not be verified",
		"process":   "engine process failed",
		"protocol":  "engine returned an invalid response",
	} {
		t.Run(kind, func(t *testing.T) {
			hostErr := &dataweave.HostError{Kind: kind, Detail: privateDetail}
			err := dataWeaveExecutionError(hostErr)
			var runtimeErr *RuntimeError
			if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" || !errors.Is(err, hostErr) {
				t.Fatalf("error = %#v, want unsupported feature with original cause", err)
			}
			if message := err.Error(); !strings.Contains(message, want) ||
				!strings.Contains(message, "glade toolchain status dataweave") ||
				!strings.Contains(message, "glade toolchain install dataweave") ||
				strings.Contains(message, privateDetail) {
				t.Fatalf("unexpected public message %q", message)
			}
		})
	}

	for kind, cause := range map[string]error{"cancelled": context.Canceled, "timeout": context.DeadlineExceeded, "output-limit": nil} {
		err := &dataweave.HostError{Kind: kind, Detail: "fixture failure", Cause: cause}
		if got := dataWeaveExecutionError(err); got != err {
			t.Errorf("%s error = %v, want unchanged host error", kind, got)
		}
	}

	t.Run("Core feature", func(t *testing.T) {
		err := dataWeaveExecutionError(&dataweave.EngineError{
			Phase: "execute", Type: "UnsupportedFeature", Message: "logDebug is unavailable in Glade",
		})
		var runtimeErr *RuntimeError
		if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" ||
			runtimeErr.Message != "logDebug is unavailable in Glade" {
			t.Fatalf("error = %v, want UnsupportedFeature from the engine", err)
		}
	})

	err := dataWeaveExecutionError(&dataweave.EngineError{Phase: "compile", Message: "invalid script"})
	var thrown *apexThrowError
	if !errors.As(err, &thrown) || thrown.value.Type != "DataWeaveScriptException" ||
		thrown.value.Fields["message"].Text != "invalid script" {
		t.Fatalf("compile error = %v, want catchable DataWeaveScriptException", err)
	}
}

func TestDataWeaveInfixErrorType(t *testing.T) {
	hostErr := &dataweave.HostError{Kind: "unsupported-infix", Detail: "DataWeave update case blocks are unavailable"}
	err := dataWeaveExecutionError(hostErr)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" ||
		runtimeErr.Message != hostErr.Detail || !errors.Is(err, hostErr) {
		t.Fatalf("error = %#v, want unsupported feature with original cause", err)
	}
}

func TestDataWeaveEngineGapIsUncatchableUnsupportedFeature(t *testing.T) {
	err := dataWeaveExecutionError(&dataweave.EngineError{Phase: "execute", Message: "unknown name pluck", Unsupported: true})
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" || !strings.Contains(err.Error(), "unknown name pluck") {
		t.Fatalf("engine gap = %v, want UnsupportedFeature", err)
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		t.Fatalf("engine gap must not be catchable: %v", err)
	}
}

func TestDataWeaveRejectedOverloadIsUncatchable(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
try {
	DataWeave.Script.createScript('overloadedScore').execute();
} catch (Exception ex) {
	System.assert(false, 'overload rejection reached Apex catch: ' + ex.getTypeName());
}
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := legacyDataWeaveMachine(t, "68.0")
	org := storage.NewOrgState()
	org.Metadata.DataWeaveResources = []storage.DataWeaveResourceMetadata{{
		Name: "overloadedScore", APIVersion: "68.0",
		ContentPath: "force-app/main/default/dw/overloadedScore.dwl",
		Content: `%dw 2.0
output application/json
var score = 0
fun score(n: String) = n ++ "!"
fun score(n: Number) = n + 1
---
score(7)`,
	}}
	machine.SetOrg(&org)
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" ||
		!strings.Contains(runtimeErr.Message, "overloaded or redeclared function score") {
		t.Fatalf("overload rejection = %v, want uncatchable UnsupportedFeature for score", err)
	}
}
