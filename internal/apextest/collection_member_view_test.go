package apextest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Existing reads and unobserved conversions keep their earlier behavior.
// NATIVE collection_after_a_cast/org.tsv:54-61 istest 50,62,67,68
// NATIVE widened_collection_copies/org.tsv:6-13 istest 50,62,67,68
// NATIVE one_collection_many_holders/org.tsv:37-41 istest 45,50,62,67,68
// NATIVE collection_views/org.tsv:450-553 istest 50,62,67,68
// NATIVE collection_edits/org.tsv:106-117 istest and anonymous 50,62,67,68
func TestCollectionMemberViews(t *testing.T) {
	cases := map[string]string{
		"mixedCase": `
 List<iNteger> a = new List<iNteger>{3,5};
 list<long> b = a;
 System.assert((Object)a[0] instanceof Integer);
 System.assert(!((Object)b[0] instanceof Integer));
 List<dEcImAl> d = a;
 System.assertEquals(1.5,d.get(0)/2);
 System.assertEquals(1,a[0]/2);
 Map<String,iNteger> m = new Map<String,iNteger>{'x'=>3};
 Map<String,deCimal> n = m;
 System.assertEquals(1.5,n.get('x')/2);
 System.assert((Object)m.get('x') instanceof Integer);
 List<dOuble> f = a;
 System.assertEquals(2.5,f[1]/2);
 System.assert((Object)a[1] instanceof Integer);`,
		"readList": `
 List<Integer> a = new List<Integer>{3,1};
 List<Decimal> d = a;
 Decimal tiny = Decimal.valueOf('0.000000000000000001');
 System.assertEquals('3.000000000000000001',(d[0]+tiny).toPlainString());
 List<Decimal> copy = new List<Decimal>();
 copy.addAll(d);
 System.assertEquals('3.000000000000000001',(copy.get(0)+tiny).toPlainString());
 System.assertEquals(3.00,d.get(0).setScale(2));
 System.assertEquals(1.5,d[0]/2);
 System.assertEquals(1,a.get(0)/2);
 d.sort();
 System.assertEquals(1.5,d[1]/2);
 System.assertEquals(1,a[1]/2);
 System.assertEquals(3.00,d.remove(1).setScale(2));
 System.assertEquals(1,a.size());`,
		"readMap": `
 Map<String,Integer> a = new Map<String,Integer>{'x'=>3};
 Map<String,Decimal> d = a;
 System.assertEquals(1.5,d.get('x')/2);
 System.assertEquals(3.00,d.values()[0].setScale(2));
 System.assertEquals(1,a.get('x')/2);
 System.assertEquals(3.00,d.remove('x').setScale(2));`,
		"loops": `
 List<Integer> a = new List<Integer>{3};
 List<Decimal> d = a;
 for (Decimal n : d) System.assertEquals(3.00,n.setScale(2));
 for (Object n : d) System.assert(n instanceof Decimal);
 Iterator<Decimal> it = d.iterator();
 System.assertEquals(1.5,it.next()/2);
 System.assertEquals(1,a[0]/2);`,
		"indexed": `
 List<Object> v = new List<Id>{null};
 Integer caught=0;
 try { v[0]='bad'; } catch(StringException e) { System.assertEquals('Invalid id: bad',e.getMessage()); caught++; }
 try { v.set(0,'bad'); } catch(StringException e) { System.assertEquals('Invalid id: bad',e.getMessage()); caught++; }
 try { v.add('bad'); } catch(StringException e) { System.assertEquals('Invalid id: bad',e.getMessage()); caught++; }
 System.assertEquals(3,caught);
 System.assertEquals(1,v.size());
 System.assertEquals(null,v[0]);`,
		"textMap": `
 Map<String,Id> ids = new Map<String,Id>();
 Map<String,String> text = ids;
 try { text.put('x','bad'); System.assert(false); }
 catch(StringException e) { System.assertEquals('Invalid id: bad',e.getMessage()); }
 System.assertEquals(0,ids.size());
 System.assertEquals(0,text.size());
 text.put('x',null);
 System.assert(text.containsKey('x'));
 System.assertEquals(1,ids.size());`,
		"compatibleStores": `
 Map<String,Object> ints = new Map<String,Integer>();
 ints.put('a',true);
 ints.put('b',Double.valueOf('2'));
 System.assertEquals(true,ints.get('a'));
 System.assertEquals(2,ints.size());
 Map<String,Object> words = new Map<String,String>();
 try { words.putAll(new Map<String,Object>{'a'=>true,'b'=>2L}); System.assert(false); }
 catch (TypeException e) { System.assertEquals('Collection store exception putting all Map<String,ANY> into Map<String,String>',e.getMessage()); }
 System.assertEquals(0,words.size());
 words.put('a',true);
 words.put('b',2L);
 System.assertEquals(true,words.get('a'));
 System.assertEquals(2L,words.get('b'));
 Map<String,Object> flags = new Map<String,Boolean>();
 flags.put('a',1);
 System.assertEquals(1,flags.get('a'));
 Map<String,Object> longs = new Map<String,Long>();
 longs.put('a',2.5);
 System.assertEquals(2.5,longs.get('a'));
 List<Object> dates = new List<Date>();
 dates.add(Datetime.now());
 System.assertEquals(1,dates.size());`,
		"nestedMap": `
 Map<String,Map<String,String>> w =
 new Map<String,Map<String,Id>>{'x'=>new Map<String,Id>()};
 w.get('x').putAll(new Map<String,String>{'a'=>null,'b'=>'bad'});
 try { w.get('x').put('a','wrong'); System.assert(false); }
 catch(StringException e) { System.assertEquals('Invalid id: wrong',e.getMessage()); }
 System.assertEquals(null,w.get('x').get('a'));
 System.assertEquals(2,w.get('x').size());
 System.assertEquals('bad',w.get('x').get('b'));`,
		"nestedBulk": `
 List<Map<String,Long>> maps = new List<Map<String,Integer>>{new Map<String,Integer>{'a'=>1}};
 try { maps[0].putAll(new Map<String,Long>{'a'=>null,'b'=>2L}); System.assert(false); } catch(TypeException e) {}
 System.assertEquals(1,maps[0].get('a'));
 System.assertEquals(1,maps[0].size());
 List<List<String>> lists = new List<List<Id>>{new List<Id>()};
 try { lists[0].addAll(new List<String>{null,'bad'}); System.assert(false); } catch(StringException e) {}
 System.assertEquals(0,lists[0].size());`,
		"nestedList": `
 Map<String,List<Long>> w = new Map<String,List<Integer>>{'x'=>new List<Integer>{1}};
 Integer caught=0;
 try { w.get('x').add(2L); } catch(TypeException e) { caught++; }
 try { w.get('x').add(0,2L); } catch(TypeException e) { caught++; }
 try { w.get('x').set(0,2L); } catch(TypeException e) { caught++; }
 try { w.get('x')[0]=2L; } catch(TypeException e) { caught++; }
 try { w.get('x').addAll(new List<Long>{null,2L}); } catch(TypeException e) { caught++; }
 System.assertEquals(5,caught);
 System.assertEquals(1,w.get('x').size());
 System.assertEquals(1,w.get('x')[0]);`,
		"splitParts": `
 List<Object> parts = 'a,b'.split(',');
 try { parts.add(1); System.assert(false); } catch(TypeException e) {}
 System.assertEquals(2,parts.size());
 'b,a'.split(',').sort(Collator.getInstance());`,
		"otherParts": `
 List<Object> words = Pattern.compile(',').split('a,b');
 List<Object> codes = 'abc'.getChars();
 Integer caught = 0;
 try { words.add(1); } catch (TypeException e) { caught++; }
 try { codes.add(1L); } catch (TypeException e) { caught++; }
 System.assertEquals(2,caught);
 System.assertEquals(2,words.size());
 System.assertEquals(3,codes.size());`,
		"writeLoop": `
 Map<String,Object> m = new Map<String,List<Integer>>();
 List<Object> l = new List<List<Integer>>();
 List<Integer> a = new List<Integer>();
 for (Integer i=0; i<32; i++) { m.put('x',a); l.add(a); }
 a.add(1);
 System.assertEquals(1,((List<Integer>)m.get('x')).size());
 System.assertEquals(1,((List<Integer>)l[31]).size());`,
		"typedBulk": `
 Map<String,Id> target = new Map<String,Id>();
 Map<String,Id> alias = target;
 try { target.putAll(new Map<String,String>{'a'=>null,'b'=>'bad'}); System.assert(false); } catch(StringException e) {}
 System.assertEquals(0,alias.size());
 System.assertEquals(0,target.size());`,
		"aliases": `
 Map<String,List<Integer>> a = new Map<String,List<Integer>>{'x'=>new List<Integer>{3}};
 Map<String,List<Decimal>> d = a;
 System.assertEquals(1.5,d.get('x')[0]/2);
 System.assertEquals(1,a.get('x')[0]/2);
 List<Decimal> copy = new List<Decimal>(d.get('x'));
 copy.add(4.5);
 System.assertEquals(1,a.get('x').size());
 System.assertEquals(1.5,copy[0]/2);`,
		"otherCasts": `
 Object keys = new Set<List<Integer>>();
 System.assertEquals(0,((Set<List<Object>>)keys).size());
 Object dates = new List<Datetime>();
 System.assertEquals(0,((List<Date>)dates).size());
 Object dateSet = new Set<Datetime>();
 System.assertEquals(0,((Set<Date>)dateSet).size());
 Object bits = new List<Boolean>();
 System.assertEquals(0,((List<Integer>)bits).size());
 Object nums = new List<Integer>();
 System.assertEquals(0,((List<Boolean>)nums).size());
 Object words = new List<String>();
 System.assertEquals(0,((List<Boolean>)words).size());
 Object longs = new List<Long>();
 System.assertEquals(0,((List<String>)longs).size());`,
		"decimalCast": `
 List<Double> a = new List<Double>();
 List<Decimal> b = (List<Decimal>)a;
 System.assertEquals(0,b.size());
 a.add(Double.valueOf('12'));
 System.assertEquals('12.0',String.valueOf(b[0]));
 System.assertEquals('12.0',String.valueOf(b.iterator().next()));
 for (Decimal d : b) System.assertEquals('12.0',String.valueOf(d));
 System.assertEquals('12.0',String.valueOf(a[0]));`,
	}
	var source strings.Builder
	source.WriteString("@IsTest private class MemberViewTest {")
	for name, body := range cases {
		fmt.Fprintf(&source, "@IsTest static void %s() { %s }\n", name, body)
	}
	source.WriteString("}")
	root := writeApexProject(t, "67.0", map[string]string{"MemberViewTest": source.String()})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for name := range cases {
				t.Run(name, func(t *testing.T) {
					if got := said["MemberViewTest."+name]; !slices.Equal(got, []string{"ends pass"}) {
						t.Errorf("got %q", got)
					}
				})
			}
		})
	}
}

// Empty numeric collections exercised by the compatibility check. The key
// and Set exception is in collection_after_a_cast/org.tsv:42-45,150-153.
// NATIVE collection_views/org.tsv:2-385 istest 50,62,67,68
func TestNumericCollectionCastViews(t *testing.T) {
	types := []string{"Integer", "Long", "Decimal", "Double"}
	narrow := map[string]bool{
		"fromLongToInteger":    true,
		"fromDecimalToInteger": true, "fromDecimalToLong": true,
		"fromDoubleToInteger": true, "fromDoubleToLong": true,
	}
	var source strings.Builder
	source.WriteString("@IsTest private class NumberViews {")
	var methods []string
	for _, from := range types {
		for _, to := range types {
			name := "from" + from + "To" + to
			methods = append(methods, name)
			fmt.Fprintf(&source, "@IsTest static void %s() {\n", name)
			for i, shape := range []string{"List<%s>", "Map<String,%s>", "Set<%s>", "Map<%s,String>"} {
				a, b := fmt.Sprintf(shape, from), fmt.Sprintf(shape, to)
				fmt.Fprintf(&source, "Object box%d = new %s();\n", i, a)
				if i == 0 && narrow[name] {
					fmt.Fprintf(&source, "%s a0 = new %s();\n", a, a)
					for _, operand := range []string{"box0", "a0"} {
						fmt.Fprintf(&source, "try { %s bad = (%s)%s; System.assert(false); } catch(TypeException e) { System.assertEquals('Invalid conversion from runtime type %s to %s',e.getMessage()); }\n", b, b, operand, a, b)
					}
					continue
				}
				if i >= 2 && from == "Integer" && to == "Long" {
					fmt.Fprintf(&source, "try { %s bad%d = (%s)box%d; System.assert(false); } catch(TypeException e) {}\n", b, i, b, i)
					continue
				}
				fmt.Fprintf(&source, "%s b%d = (%s)box%d; System.assertEquals(0,b%d.size());\n", b, i, b, i, i)
				fmt.Fprintf(&source, "%s a%d = new %s(); %s direct%d = (%s)a%d; System.assertEquals(0,direct%d.size());\n", a, i, a, b, i, b, i, i)
			}
			source.WriteString("}\n")
		}
	}
	source.WriteString("}")
	root := writeApexProject(t, "67.0", map[string]string{"NumberViews": source.String()})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, bound)
			for _, name := range methods {
				if got := said["NumberViews."+name]; !slices.Equal(got, []string{"ends pass"}) {
					t.Errorf("%s got %q", name, got)
				}
			}
		})
	}
}
