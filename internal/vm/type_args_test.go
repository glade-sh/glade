package vm

import (
	"slices"
	"strings"
	"testing"
)

// typeArgsByList is how the arguments were read before: all of them into a
// list, for every question.
func typeArgsByList(typeName string) ([]string, bool) {
	open := strings.IndexByte(typeName, '<')
	if open < 0 || !strings.HasSuffix(typeName, ">") {
		return nil, false
	}
	inner := typeName[open+1 : len(typeName)-1]
	var args []string
	depth, start := 0, 0
	for i, r := range inner {
		switch r {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		}
	}
	args = append(args, strings.TrimSpace(inner[start:]))
	if slices.Contains(args, "") {
		return nil, false
	}
	return args, true
}

func TestTypeArgumentsMatchTheList(t *testing.T) {
	for _, name := range []string{
		"", "Integer", "List", "List<Integer>", "list< Integer >", "List<>", "List< >", "List<Integer", "<Integer>", "<", ">", "<>",
		"Map<String,Integer>", "Map<String , List<Map<Id,Account>>>", "Map<Map<Id,Id>,Set<Id>>", "Map<String,>", "Map<,Integer>", "Map<,>",
		"Map<A,B,C>", "Map<A,B,>", "Pair<A>B,C>", "List<A,B>", "List<\u00E9,\u00FC>", "List<\xff,B>", "List<Integer>[]", "Map<String,Integer> ",
	} {
		want, wantOK := typeArgsByList(name)
		if got, ok := genericTypeArgs(name); ok != wantOK || !slices.Equal(got, want) {
			t.Errorf("%q has arguments %q %v, want %q %v", name, got, ok, want, wantOK)
		}
		key, value, ok := mapTypeArgs(name)
		if isMap := wantOK && len(want) == 2; ok != isMap || ok && (key != want[0] || value != want[1]) {
			t.Errorf("%q is a map of %q and %q %v, want %q", name, key, value, ok, want)
		}
		trimmed, trimmedOK := typeArgsByList(strings.TrimSpace(name))
		if element, ok := collectionElementType(name); !strings.HasSuffix(name, "[]") && (ok != (trimmedOK && len(trimmed) == 1) || ok && element != trimmed[0]) {
			t.Errorf("%q has element %q %v, want %q", name, element, ok, trimmed)
		}
	}
}

func TestCanonicalPlatformTypeSpelling(t *testing.T) {
	for name, want := range map[string]string{
		"List<Integer>": "List<Integer>", "list<Integer>": "List<Integer>", "List< Integer >": "List<Integer>", "Integer[]": "List<Integer>",
		"System.List<System.Type>": "List<Type>", "Map<String,Integer>": "Map<String,Integer>", "map<String, System.Object>": "Map<String,Object>",
		"Map<String,List<Integer[]>>": "Map<String,List<List<Integer>>>", "System.Callable": "Callable", "SYSTEM.callable": "callable", "System.Other": "System.Other", "": "",
	} {
		if got := canonicalRuntimePlatformType(name); got != want {
			t.Errorf("%q is %q, want %q", name, got, want)
		}
	}
}

func TestTypeNamesAreTakenApartWithoutAllocation(t *testing.T) {
	for name, ask := range map[string]func(){
		"element":         func() { collectionElementType("List<Map<Id,Account>>") },
		"key and value":   func() { mapTypeArgs("Map<String,List<Integer>>") },
		"canonical name":  func() { canonicalRuntimePlatformType("Map<String,List<Integer>>") },
		"platform prefix": func() { canonicalRuntimePlatformType("System.Callable") },
	} {
		if n := testing.AllocsPerRun(100, ask); n != 0 {
			t.Errorf("%s: %v allocations", name, n)
		}
	}
}
