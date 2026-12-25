public class PlfKeySet {
    public static String run() { List<String> t = new List<String>(); Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1, 'b' => 2 }; Set<String> k = m.keySet(); List<Integer> v = m.values(); m.put('c', 3); m.put('a', 9); t.add('keys=' + (k.size())); t.add('values=' + (v.size())); t.add('firstValue=' + (v[0])); t.add('same=' + (m.keySet() === m.keySet())); v.add(8); v[0] = 7; t.add('valuesChanged=' + (v.size())); t.add('map=' + (m)); m.remove('b'); t.add('keysAfterRemove=' + (k)); return String.join(t, ' '); }
}
