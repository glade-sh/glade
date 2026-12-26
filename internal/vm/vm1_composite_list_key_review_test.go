package vm

import (
	"strconv"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/ir"
)

func TestVM1CompositeListKeyInsertionWorkBudget(t *testing.T) {
	const entries = 6000
	const budget = 750 * time.Millisecond
	machine := New(nil)
	receiver := Map()
	key := List()
	hashes := make([]string, entries)
	for i := range hashes {
		hash := "object:CustomKey:hash:" + strconv.Itoa(i)
		hashes[i] = customListHashPrefix + strconv.Itoa(len(hash)) + ":" + hash
	}

	// Hash callbacks are outside the timing budget. Measure only the
	// storage-slot selection and insertion work for distinct hashes.
	started := time.Now()
	for i, hash := range hashes {
		raw, err := machine.mapEntryKeyWithHash(receiver, key, hash)
		if err != nil || raw != hash {
			t.Fatalf("distinct hash %q resolved to %q, %v", hash, raw, err)
		}
		receiver.Coll.GetMap()[raw] = Int(int64(i))
		receiver.Coll.GetMapKeys()[raw] = key
		receiver.SetMapOrder(append(receiver.Coll.GetMapOrder(), raw))
	}
	if elapsed := time.Since(started); elapsed > budget {
		t.Fatalf("inserting %d distinct list hashes took %v, budget %v", entries, elapsed, budget)
	}
}

func TestVM1CompositeListKeyCollisionAfterRemoval(t *testing.T) {
	machine := New(nil)
	receiver := Map()
	key := func(i int64) Value { return List(Int(i)) }
	// Include a collision separator inside an element to confirm bucket
	// compaction respects the length-prefix boundary.
	element := "string:separator\x00collision:2"
	base := customListHashPrefix + strconv.Itoa(len(element)) + ":" + element
	for i := int64(0); i < 3; i++ {
		raw, err := machine.mapEntryKeyWithHash(receiver, key(i), base)
		if err != nil {
			t.Fatal(err)
		}
		receiver.Coll.GetMap()[raw] = Int(i)
		receiver.Coll.GetMapKeys()[raw] = key(i)
		receiver.SetMapOrder(append(receiver.Coll.GetMapOrder(), raw))
	}
	keys := Set(key(2))
	machine.bindMapKeySet(receiver, &keys)
	if err := machine.writeMapKeySetRemovals(keys); err != nil {
		t.Fatal(err)
	}
	receiver = keys.mapKeySetSource.value
	raw, err := machine.mapEntryKeyWithHash(receiver, key(2), base)
	if err != nil || receiver.Coll.GetMap()[raw].Kind != ValueInt || receiver.Coll.GetMap()[raw].Int != 2 || len(receiver.Coll.GetMap()) != 1 {
		t.Fatalf("remaining colliding key resolved to %q, %v; map %v", raw, err, receiver)
	}
}

func TestVM1CompositeListKeyCollisionAfterStringAliasRemoval(t *testing.T) {
	machine, compile := aliasCollisionMachine(t, "")
	result, err := machine.Execute(compile(`
List<AliasCollisionKey> first = new List<AliasCollisionKey>{ new AliasCollisionKey('first') };
List<AliasCollisionKey> second = new List<AliasCollisionKey>{ new AliasCollisionKey('second') };
Map<Object, String> values = new Map<Object, String>();
values.put(first, 'first');
values.put(second, 'second');
System.assertEquals(2, values.size());
`))
	if err != nil {
		t.Fatal(err)
	}

	// The pre-existing removal alias uses the stored key's VM text.
	machine.Globals["firstAlias"] = String(result.Vars["first"].String())
	machine.VarTypes["firstAlias"] = "String"
	if _, err := machine.Execute(compile(`
System.assertEquals('first', values.remove(firstAlias));
System.assertEquals('second', values.get(second));
System.assertEquals('second', values.put(second, 'updated'));
System.assertEquals(1, values.size());
System.assertEquals('updated', values.get(second));
`)); err != nil {
		t.Fatal(err)
	}
}

func aliasCollisionMachine(t *testing.T, equalsBody string) (*VM, func(string) ir.Program) {
	t.Helper()
	machine := New(nil)
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "68.0"})
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	if err := machine.RegisterClass(Class{
		Name: "AliasCollisionKey",
		StaticFields: map[string]Field{
			"target": {Name: "target", Type: "Map<Object,String>", Static: true, Access: "public"},
			"alias":  {Name: "alias", Type: "String", Static: true, Access: "public"},
		},
		Fields: map[string]Field{
			"code": {Name: "code", Type: "String"},
		},
		Constructors: []Method{{
			Name: "AliasCollisionKey.<init>", ClassName: "AliasCollisionKey",
			Params: []Param{{Name: "initial", Type: "String"}}, Program: compile("code = initial;"),
		}},
		Methods: map[string]Method{
			"hashCode": {Name: "AliasCollisionKey.hashCode", ClassName: "AliasCollisionKey", Access: "public", ReturnType: "Integer", Program: compile("return 7;")},
			"equals": {
				Name: "AliasCollisionKey.equals", ClassName: "AliasCollisionKey", Access: "public", ReturnType: "Boolean",
				Params:  []Param{{Name: "other", Type: "Object"}},
				Program: compile(equalsBody + " return other instanceof AliasCollisionKey && code == ((AliasCollisionKey)other).code;"),
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	return machine, compile
}

func TestCompositePutSurvivesRemovalInsideEquals(t *testing.T) {
	machine, compile := aliasCollisionMachine(t, `
        if (code == 'second' && AliasCollisionKey.alias != null) {
            String removeKey = AliasCollisionKey.alias;
            AliasCollisionKey.alias = null;
            AliasCollisionKey.target.remove(removeKey);
        }
    `)
	result, err := machine.Execute(compile(`
        List<AliasCollisionKey> first = new List<AliasCollisionKey>{new AliasCollisionKey('first')};
        List<AliasCollisionKey> second = new List<AliasCollisionKey>{new AliasCollisionKey('second')};
        List<AliasCollisionKey> third = new List<AliasCollisionKey>{new AliasCollisionKey('third')};
        AliasCollisionKey.target = new Map<Object,String>();
        AliasCollisionKey.target.put(first, 'first');
        AliasCollisionKey.target.put(second, 'second');
        AliasCollisionKey.target.put(third, 'third');
    `))
	if err != nil {
		t.Fatal(err)
	}
	machine.Globals["firstAlias"] = String(result.Vars["first"].String())
	machine.VarTypes["firstAlias"] = "String"
	_, err = machine.Execute(compile(`
        AliasCollisionKey.alias = firstAlias;
        List<AliasCollisionKey> probe = new List<AliasCollisionKey>{new AliasCollisionKey('second')};
        System.assertEquals('second', AliasCollisionKey.target.put(probe, 'updated'));
        System.assertEquals(null, AliasCollisionKey.alias);
        System.assertEquals('third', AliasCollisionKey.target.get(third));
        System.assertEquals('updated', AliasCollisionKey.target.get(second));
        System.assertEquals(2, AliasCollisionKey.target.size());
    `))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCompositeAliasRemovalWorkBudget(t *testing.T) {
	const entries = 6000
	const budget = 2 * time.Second
	receiver := Map()
	hashes := make([]string, entries)
	for i := range hashes {
		element := "object:CustomKey:hash:" + strconv.Itoa(i)
		raw := customListHashPrefix + strconv.Itoa(len(element)) + ":" + element
		hashes[i] = raw
		receiver.Coll.GetMap()[raw] = Int(int64(i))
		receiver.Coll.GetMapKeys()[raw] = List(Int(int64(i)))
		receiver.SetMapOrder(append(receiver.Coll.GetMapOrder(), raw))
	}
	// Measure the deletion after string-alias resolution. This isolates
	// bucket maintenance from the existing linear alias search.
	started := time.Now()
	for i, raw := range hashes {
		removeMapEntry(&receiver, raw)
		if elapsed := time.Since(started); elapsed > budget {
			t.Fatalf("removed %d of %d single-entry buckets in %v, budget %v", i+1, entries, elapsed, budget)
		}
	}
	if len(receiver.Coll.GetMap()) != 0 || len(receiver.Coll.GetMapOrder()) != 0 || len(receiver.Coll.GetMapKeys()) != 0 {
		t.Fatal("composite entries survived removal")
	}
}
