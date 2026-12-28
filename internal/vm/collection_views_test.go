package vm

import "testing"

// NATIVE collection_after_a_cast/org.tsv:30-41 istest 50,62,67,68
// NATIVE collator_uuid_versions/org.tsv:2-3 istest 58,59
// NATIVE collection_views/org.tsv:2-553 istest 50,62,67,68
// NATIVE collection_edits/org.tsv:106-117 istest and anonymous 50,62,67,68
func TestAnonymousCollectionViews(t *testing.T) {
	for _, api := range []string{"58.0", "59.0", "62.0", "68.0"} {
		for name, body := range map[string]string{
			"copiedIdKeys": `
                String text = '001' + '000000000001';
                Id other = '001' + '000000000002';
                List<Id> ids = new List<Id>();
                ids.addAll(new List<String>{null,text,text});
                Map<Id,Integer> m = new Map<Id,Integer>{ids[1]=>1,other=>2};
                System.assert(m.keySet().retainAll(ids));
                System.assertEquals(1,m.size());
                System.assertEquals(1,m.get(ids[1]));
                System.assertEquals(1,ids.indexOf(ids[2]));
                System.assert(ids.contains(null));
                System.assert(!ids.contains(other));
                System.assert(!new List<String>{text}.contains(ids[1]));
            `,
			"setKeyLookup": `
                Id k = '001' + '000000000001';
                Set<Object> a = new Set<Object>{k};
                Set<Object> b = new Set<Object>{String.valueOf(k)};
                Map<Object,Integer> m = new Map<Object,Integer>{a=>1};
                System.assertEquals(null,m.get(b));
                System.assert(!m.containsKey(b));
                System.assertEquals(1,m.get(new Set<Object>{k}));
                System.assert(a == b);
            `,
			"ids": `
                List<Id> ids = new List<Id>{null,null};
                List<Object> values = ids;
                String text = 'wrong';
                try { values[1] = text; System.assert(false); }
                catch (StringException e) { System.assertEquals('Invalid id: wrong', e.getMessage()); }
                try { values.add(1, text); System.assert(false); }
                catch (StringException e) { System.assertEquals('Invalid id: wrong', e.getMessage()); }
                System.assertEquals('[null,null]', JSON.serialize(ids));
                Map<Integer,Id> source = new Map<Integer,Id>();
                Map<Integer,String> view = source;
                view.putAll(new Map<Integer,String>{4=>text});
                try { view.put(4, 'other'); System.assert(false); }
                catch (StringException e) { System.assertEquals('Invalid id: other', e.getMessage()); }
                System.assertEquals('wrong', view.get(4));
                System.assertEquals(1, source.size());
            `,
			"idAssignment": `
                Map<Integer,String> words = new Map<Integer,String>{1=>'wrong'};
                try { Map<Integer,ID> ids = words; System.assert(false); }
                catch(StringException e) { System.assertEquals('Invalid id: wrong',e.getMessage()); }
                System.assertEquals('wrong',words.get(1));
            `,
			"untyped": `
                try { List<Boolean> flags = (List<Boolean>)JSON.deserializeUntyped('[true]'); System.assert(false); }
                catch (TypeException e) { System.assertEquals('Invalid conversion from runtime type List<ANY> to List<Boolean>',e.getMessage()); }
                Object values = new List<Object>();
                System.assertEquals(0,((List<Date>)values).size());
                System.assertEquals(0,((List<Time>)values).size());
                System.assertEquals(0,((List<Datetime>)values).size());
                System.assertEquals(0,((List<Blob>)values).size());
                System.assertEquals(0,((List<Id>)values).size());
            `,
			"wideLong": `
                List<Long> src = new List<Long>{9007199254740993L};
                List<Decimal> d = src;
                System.assertEquals('9007199254740993',d[0].toPlainString());
                System.assertEquals(9007199254740993L,d.get(0).longValue());
            `,
			"mixedCase": `
                List<Integer> a = new List<Integer>{3};
                List<long> b = a;
                Object n = a[0];
                System.assert(n instanceof Integer);
                List<deCimal> d = a;
                System.assertEquals(1.5,d[0]/2);
                System.assertEquals(1,a[0]/2);
                List<integer> src = new List<integer>{3};
                List<Double> wide = src;
                System.assertEquals(1.5,wide.get(0)/2);
                System.assert((Object)src.get(0) instanceof Integer);
            `,
			"numbers": `
                List<Long> source = new List<Long>{5L,7L};
                List<Decimal> wide = source;
                Object box = wide;
                try { List<Integer> narrow = (List<Integer>)box; System.assert(false); }
                catch (TypeException e) {
                    System.assertEquals('Invalid conversion from runtime type List<Long> to List<Integer>', e.getMessage());
                }
                System.assertEquals(3.5, wide[1]/2);
                System.assertEquals(3, source[1]/2);
                System.assert((Object)source === (Object)(List<Long>)box);
                List<Double> floats = new List<Double>{Double.valueOf('5'),Double.valueOf('0.25')};
                List<Decimal> decimals = (List<Decimal>)floats;
                System.assertEquals('5.0', String.valueOf(decimals[0]));
                System.assertEquals('0.25', String.valueOf(decimals.get(1)));
            `,
			"sort": `
                List<String> names = new List<String>{'b','a'};
                names.sort(Collator.getInstance());
                System.assertEquals('a,b', String.join(names, ','));
            `,
			"map": `
                Object o = new Map<String,Integer>();
                Map<String,Object> m = (Map<String,Object>)o;
                String msg;
                m.put('x',true);
                System.assertEquals(true,m.get('x'));
                System.assertEquals(1,m.size());
                try { m.putAll(new Map<String,Object>{'x'=>false}); System.assert(false); }
                catch (TypeException e) { System.assertEquals('Collection store exception putting all Map<String,ANY> into Map<String,Integer>',e.getMessage()); }
                System.assertEquals(true,m.get('x'));
                m.put('x',false);
                System.assertEquals(false,m.get('x'));
                try { m.put('x','bad'); } catch (TypeException e) { msg = e.getMessage(); }
                System.assertEquals('Collection store exception putting String into Map<String,Integer>',msg);
                System.assertEquals(false,m.get('x'));
                m.put('x',1);
                try { m.putAll(new Map<String,Object>{'x'=>2, 'y'=>2L}); } catch (TypeException e) { msg = e.getMessage(); }
                System.assertEquals('Collection store exception putting all Map<String,ANY> into Map<String,Integer>', msg);
                System.assertEquals(1,m.size());
                System.assertEquals(1,m.get('x'));
            `,
			"key": `
                Object o = new Map<Set<Id>,String>();
                Map<Set<Object>,String> view = (Map<Set<Object>,String>)o;
                System.assertEquals(0,view.size());
                Object other = new Map<List<Integer>,String>();
                System.assertEquals(0,((Map<List<Long>,String>)other).size());
            `,
		} {
			t.Run(api+"/"+name, func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := New(nil).Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// Local compatibility contract: an assignment diagnostic alone cannot add
// a store exception. The ordinary member conversion still runs on false.
func TestCollectionStoreTypes(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	for _, cls := range []Class{
		{Name: "ItemView", IsInterface: true},
		{Name: "ItemImpl", Interfaces: []string{"ItemView"}},
		{Name: "OtherItem"},
		{Name: "FirstShade", EnumValues: []string{"BLUE"}},
		{Name: "SecondShade", EnumValues: []string{"BLUE"}},
	} {
		if err := machine.RegisterClass(cls); err != nil {
			t.Fatal(err)
		}
	}
	nested := Map()
	nested.Type = "Map<String,Set<Id>>"
	nested = seenAs("Map<String,Object>", nested)
	for _, tc := range []struct {
		made     string
		value    Value
		conflict bool
	}{
		{"Object", Bool(true), false},
		{"Integer", Null, false},
		{"Integer", Value{Kind: ValueNull, Type: "Long"}, false},
		{"Integer", Int(1), false},
		{"Integer", longIntValue(1), true},
		{"Integer", Decimal(1), true},
		{"Integer", Bool(true), false},
		{"Integer", String("1"), true},
		{"Long", Int(1), false},
		{"Long", Decimal(1), false},
		{"Decimal", longIntValue(1), false},
		{"Decimal", decimalAsDouble(Decimal(1)), false},
		{"Double", Decimal(1), false},
		{"String", Int(1), true},
		{"String", platformScalar("Id", ""), false},
		{"Id", String("not an id"), false},
		{"Boolean", String("true"), false},
		{"Boolean", Int(1), false},
		{"Date", Object("Datetime"), false},
		{"Datetime", Object("Date"), false},
		{"Account", Object("Account"), false},
		{"Account", Object("Contact"), true},
		{"Account", String("text"), true},
		{"SObject", Object("Contact"), false},
		{"Map<String,Set<Id>>", nested, false},
		{"Map<String,Set<String>>", nested, false},
		{"Map<String,Set<Object>>", nested, false},
		{"Map<String,Object>", nested, false},
		{"ItemView", Object("ItemImpl"), false},
		{"ItemView", Object("OtherItem"), false},
		{"FirstShade", Object("FirstShade"), false},
		{"FirstShade", Object("SecondShade"), false},
		{"UnknownPayload", Object("UnknownSource"), false},
		{"Time", String("text"), false},
	} {
		if got := machine.storeConflict(tc.made, "Object", tc.value); got != tc.conflict {
			t.Errorf("%s receiving %s: conflict %t, want %t", tc.made, runtimeValueTypeName(tc.value), got, tc.conflict)
		}
	}
}

// The property uses the same list construction as the method.
func TestMapValuesPropertyRetainsAllocation(t *testing.T) {
	program, err := CompileAnonymous(`
        Map<String,Integer> original = new Map<String,Integer>{'i'=>1};
        Map<String,Object> wider = original;
        List<Object> members = wider.values;
        String message;
        try { members.add(true); } catch (TypeException e) { message = e.getMessage(); }
        System.assertEquals('Collection store exception adding Boolean to List<Integer>',message);
        System.assertEquals(1,members.size());
        members.add(2);
        System.assertEquals(2,members.size());
        System.assertEquals(1,original.size());
    `)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

// NATIVE collection_views_more/org.tsv:1226-1249 StoreQueryIndex istest 50,62,67,68
func TestAnonymousSingletonQueryStore(t *testing.T) {
	program, err := CompileAnonymous(`
        List<Account> rows = new List<Account>{null};
        try { rows[0] = [SELECT Id FROM Account WHERE Id=null]; System.assert(false); }
        catch(QueryException e) { System.assertEquals('List has no rows for assignment to SObject',e.getMessage()); }
        System.assertEquals(null,rows[0]);
    `)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// NATIVE collection_views_last/org.tsv:258-337,346-545,578-585,594-601 istest 50,62,67,68
func TestAnonymousDecimalListWrites(t *testing.T) {
	program, err := CompileAnonymous(`
        List<Decimal> d = new List<Decimal>{7};
        Object assigned = d[0] = 3;
        System.assert(assigned instanceof Integer);
        Object stored = d[0];
        System.assert(!(stored instanceof Integer));
        List<List<Decimal>> matrix = new List<List<Decimal>>{d};
        Object nested = matrix[0][0] = 4;
        System.assert(nested instanceof Integer);
        System.assertEquals(4, d[0]);

        Double x = Double.valueOf('1e400');
        String msg;
        try { d = new List<Decimal>{x}; }
        catch (MathException e) { msg = e.getMessage(); }
        System.assertEquals('Cannot represent Double \'Infinity\' as a Decimal', msg);
        try { d.add(x); System.assert(false); }
        catch (MathException e) { System.assertEquals(msg, e.getMessage()); }
        try { d[0] = x; System.assert(false); }
        catch (MathException e) { System.assertEquals(msg, e.getMessage()); }
        Map<String,Decimal> m = new Map<String,Decimal>();
        try { m.put('x', x); System.assert(false); }
        catch (MathException e) { System.assertEquals(msg, e.getMessage()); }
        System.assertEquals(0, m.size());
        System.assertEquals(1, d.size());
        System.assertEquals(4, d[0]);
        d.addAll(new List<Double>{x});
        System.assertEquals(2, d.size());
        Double n = Double.valueOf('NaN');
        try { d = new List<Decimal>{n}; System.assert(false); }
        catch (MathException e) {
            System.assertEquals('Cannot represent Double \'NaN\' as a Decimal', e.getMessage());
        }
        d[0] = n;
        System.assertEquals('NaN', '' + d[0]);
    `)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}
