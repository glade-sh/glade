package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestPlatformCollectionResults(t *testing.T) {
	for _, tc := range []struct {
		method, want string
		args         []Value
	}{
		{"split", "List<String>", []Value{String(",")}},
		{"split", "List<String>", []Value{String(","), Int(2)}},
		{"splitByCharacterType", "List<String>", nil},
		{"splitByCharacterTypeCamelCase", "List<String>", nil},
		{"getChars", "List<Integer>", nil},
		{"toCharArray", "List<Integer>", nil},
	} {
		v, handled, err := callStringMember(String("ab,C"), tc.method, tc.args)
		if err != nil || !handled || madeCollectionType(v) != tc.want {
			t.Errorf("%s made %q, want %s, error %v", tc.method, madeCollectionType(v), tc.want, err)
		}
	}
	v, err := stringStaticStripAll([]Value{List(String("  a"))})
	if err != nil || madeCollectionType(v) != "List<String>" {
		t.Errorf("stripAll made %q, error %v", madeCollectionType(v), err)
	}
}

func TestPlatformCollectionFactories(t *testing.T) {
	vm := New(nil)
	batch, err := vm.connectAPICommerceCartAddItemsToCart([]Value{Null, Null, Null})
	if err != nil || madeCollectionType(batch) != "List<ConnectApi.BatchResult>" {
		t.Errorf("addItemsToCart made %q, error %v", madeCollectionType(batch), err)
	}
	for _, tc := range []struct{ callee, want string }{
		{"LoggingLevel.values", "List<LoggingLevel>"},
		{"ApexPages.Severity.values", "List<ApexPages.Severity>"},
		{"RoundingMode.values", "List<RoundingMode>"},
		{"OrgLimits.getAll", "List<OrgLimit>"},
		{"OrgLimits.getMap", "Map<String,OrgLimit>"},
		{"ApexPages.getMessages", "List<ApexPages.Message>"},
	} {
		v, err := vm.call(tc.callee, nil, nil, &Result{})
		if err != nil || madeCollectionType(v) != tc.want {
			t.Errorf("%s got %q, want %q, error %v", tc.callee, madeCollectionType(v), tc.want, err)
		}
	}
}

func TestBulkConversionBeforePublication(t *testing.T) {
	machine := New(nil)
	target := typedMap("Map<String,Id>")
	source := typedMap("Map<String,String>")
	for i, key := range []string{"first", "last"} {
		v := []Value{Null, String("bad")}[i]
		if _, _, err := machine.callMapValueMember("", source, "put", []Value{String(key), v}, &Result{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := machine.callMapValueMember("", target, "putAll", []Value{source}, &Result{}); err == nil {
		t.Fatal("expected an Id conversion error")
	}
	if len(target.Coll.GetMap()) != 0 || len(target.Coll.GetMapOrder()) != 0 || len(target.Coll.GetMapKeys()) != 0 {
		t.Fatal("invalid entry published a prefix")
	}
}

// An empty result has no payload from which to guess a type.
func TestPlatformCollectionSignatures(t *testing.T) {
	// Slack and ConnectApi join the view once anything has named them. Check
	// them always, not only after a test that did.
	typesys.SetPlatformGateDisabled(true)
	defer typesys.SetPlatformGateDisabled(false)
	vm := New(nil)
	count := 0
	for _, typ := range typesys.StandardPlatformSymbolView() {
		owner := generatedPlatformRuntimeName(typ)
		signatures := map[string]bool{}
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod {
				continue
			}
			kind := collectionResultKind(member.Type)
			if kind == "" {
				continue
			}
			count++
			// The Slack stubs put the methods of a TestHarness class and of the
			// API class of the same name into one type (slackTestHarnessSymbolOverlays).
			// No call can tell two with the same parameters apart: the first answers.
			signature := strings.ToLower(member.Name)
			for _, param := range member.Parameters {
				signature += " " + strings.ToLower(param.Type)
			}
			if strings.HasPrefix(owner, "Slack.") && signatures[signature] {
				continue
			}
			signatures[signature] = true
			args := make([]Value, len(member.Parameters))
			for i, param := range member.Parameters {
				args[i] = Value{Kind: ValueNull, Type: param.Type, Static: param.Type}
			}
			static := methodHasModifier(member.Modifiers, "static")
			result := vm.platformCollectionResult(owner, member.Name, args, static, Value{Kind: kind})
			t.Logf("signature %s.%s/%d %s", owner, member.Name, len(args), member.Type)
			if got := madeCollectionType(result); !strings.EqualFold(got, member.Type) {
				t.Errorf("%s.%s/%d made %q, want %q", owner, member.Name, len(args), got, member.Type)
			}
		}
	}
	if count == 0 {
		t.Fatal("no collection results in platform signatures")
	}
}
