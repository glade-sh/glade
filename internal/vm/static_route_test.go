package vm

import (
	"io"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// Every platform static is asked with up to three arguments. Where the name
// says that no early family answers, none may.
func TestEarlyPlatformStaticKnowsWhatFamiliesDecideBy(t *testing.T) {
	typesys.SetPlatformGateDisabled(true) // Slack and ConnectApi are in the catalog too.
	defer typesys.SetPlatformGateDisabled(false)
	callees := map[string]bool{"Test.Database.hasRecords": true, "QuickAction.somethingElse": true, "System.process": true, "System.resetPassword": true, "Crypto.signXml": true}
	for _, canonical := range canonicalBuiltinStaticCalls {
		callees[canonical] = true
	}
	types := generatedPlatformTypeIndexCache.Get(buildGeneratedPlatformTypeIndex)
	for key, slot := range types.slots {
		name := generatedPlatformRuntimeName(types.view[slot.position])
		for _, methods := range lookupGeneratedPlatformMethods(key) {
			for _, method := range methods {
				if method.IsStatic {
					callees[normalizeStaticCallCasing(name+"."+apexMethodMemberName(method.Name))] = true
					callees[normalizeStaticCallCasing("System."+name+"."+apexMethodMemberName(method.Name))] = true
				}
			}
		}
	}
	machine := New(io.Discard)
	ask := func(callee string, count int) (decided bool) {
		defer func() {
			if recover() != nil {
				decided = true // A handler that fails on the null arguments was reached.
			}
		}()
		_, decided, err := machine.callEarlyPlatformStatic(callee, []Value{Null, Null, Null}[:count])
		return decided || err != nil
	}
	direct, answered := 0, map[string]bool{}
	for callee := range callees {
		early := earlyPlatformStatic(callee)
		if !early {
			direct++
		}
		for count := 0; count <= 3; count++ {
			if !ask(callee, count) {
				continue
			}
			if !early {
				t.Errorf("an early family decides about %s with %d arguments, the name says none does", callee, count)
			}
			family, _, _ := strings.Cut(strings.ToLower(callee), ".")
			answered[family] = true
		}
	}
	if direct < 300 {
		t.Errorf("only %d of %d platform statics are reached directly", direct, len(callees))
	}
	// The test would not notice a class that is wrongly called direct if its
	// family never answered here.
	for _, family := range []string{"connectapi", "applauncher", "approval", "auth", "quickaction", "system", "crypto"} {
		if !answered[family] {
			t.Errorf("no early family was seen to answer for %s", family)
		}
	}
}

func TestPlatformStaticIsReachedDirectly(t *testing.T) {
	defer SetMemberRouteVerification(false)()
	for _, callee := range []string{"String.isBlank", "Test.isRunningTest", "Limits.getQueries", "Math.max"} {
		if earlyPlatformStatic(callee) {
			t.Errorf("%s asks the families of other classes", callee)
		}
		typeName, _, _ := strings.Cut(callee, ".")
		if !earlyPlatformStatic("ConnectApi." + typeName + ".get") {
			t.Errorf("a class of ConnectApi named %s passes for the plain one", typeName)
		}
	}
}
