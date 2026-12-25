public class HolSet {
    public static Set<Integer> kept;
    public static Object keptObject;
    public Set<Integer> typed;
    public Object loosely;
    public Set<Integer> property { get; set; }
    public Map<String, Set<Integer>> byName;
    public Map<String, Object> anyByName;
    public List<Set<Integer>> nested;
    public List<Object> anyList;
    public HolSet nextBox;
    public HolSet(Set<Integer> one) { typed = one; loosely = one; property = one; byName = new Map<String, Set<Integer>>{ 'k' => one }; anyByName = new Map<String, Object>{ 'k' => one }; nested = new List<Set<Integer>>{ one }; anyList = new List<Object>{ one }; }
    static void note(Map<String, List<String>> seen, String holder, Object value) { String text = String.valueOf(value); if (!seen.containsKey(text)) { seen.put(text, new List<String>()); } seen.get(text).add(holder); }
    // Which holders show which contents.
    public String shown(Set<Integer> local, Object localObject) {
        Map<String, List<String>> seen = new Map<String, List<String>>();
        note(seen, 'local', local); note(seen, 'localObject', localObject); note(seen, 'static', kept); note(seen, 'staticObject', keptObject); 
        note(seen, 'field', typed); note(seen, 'fieldObject', loosely); note(seen, 'property', property); note(seen, 'mapValue', byName.get('k')); note(seen, 'mapObject', anyByName.get('k')); note(seen, 'nested', nested[0]); note(seen, 'listObject', anyList[0]); note(seen, 'innerField', nextBox.typed); note(seen, 'innerObject', nextBox.loosely);
        List<String> parts = new List<String>(); List<String> texts = new List<String>(seen.keySet()); texts.sort();
        for (String text : texts) { parts.add(text + (seen.size() == 1 ? ' all' : ' ' + String.join(seen.get(text), ' '))); }
        return String.join(parts, ' | ');
    }
    static void change(Set<Integer> given, String op) {
        if (op == 'add') { given.add(9); }
        if (op == 'remove') { given.remove(3); }
        if (op == 'clear') { given.clear(); }
        if (op == 'addAll') { given.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'retainAll') { given.retainAll(new Set<Integer>{ 3 }); }
        if (op == 'newOne') { given = new Set<Integer>{ 3, 1, 2 }; given.clear(); }
    }
    static void changeObject(Object given, String op) { change((Set<Integer>) given, op); if (op == 'newOne') { given = null; } }
    static void changeStatic(String op) {
        if (op == 'add') { kept.add(9); }
        if (op == 'remove') { kept.remove(3); }
        if (op == 'clear') { kept.clear(); }
        if (op == 'addAll') { kept.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'retainAll') { kept.retainAll(new Set<Integer>{ 3 }); }
        if (op == 'newOne') { kept = new Set<Integer>{ 3, 1, 2 }; kept.clear(); }
    }
    void changeField(String op) {
        if (op == 'add') { typed.add(9); }
        if (op == 'remove') { typed.remove(3); }
        if (op == 'clear') { typed.clear(); }
        if (op == 'addAll') { typed.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'retainAll') { typed.retainAll(new Set<Integer>{ 3 }); }
        if (op == 'newOne') { typed = new Set<Integer>{ 3, 1, 2 }; typed.clear(); }
    }
    void changeProperty(String op) {
        if (op == 'add') { this.property.add(9); }
        if (op == 'remove') { this.property.remove(3); }
        if (op == 'clear') { this.property.clear(); }
        if (op == 'addAll') { this.property.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'retainAll') { this.property.retainAll(new Set<Integer>{ 3 }); }
        if (op == 'newOne') { property = new Set<Integer>{ 3, 1, 2 }; property.clear(); }
    }
    void changeCast(String op) {
        if (op == 'add') { ((Set<Integer>) loosely).add(9); }
        if (op == 'remove') { ((Set<Integer>) loosely).remove(3); }
        if (op == 'clear') { ((Set<Integer>) loosely).clear(); }
        if (op == 'addAll') { ((Set<Integer>) loosely).addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'retainAll') { ((Set<Integer>) loosely).retainAll(new Set<Integer>{ 3 }); }
        if (op == 'newOne') { loosely = new Set<Integer>{ 3, 1, 2 }; }
    }
    public static String run(String path, String op) {
        Set<Integer> local = new Set<Integer>{ 3, 1, 2 }; Object localObject = local; kept = local; keptObject = local; 
        HolSet box = new HolSet(local); box.nextBox = new HolSet(local);
        if (path == 'parameter') { change(local, op); }
        if (path == 'object') { changeObject(localObject, op); }
        if (path == 'static') { changeStatic(op); }
        if (path == 'staticObject') { change((Set<Integer>) keptObject, op); }
        if (path == 'field') { box.changeField(op); }
        if (path == 'fieldObject') { box.changeCast(op); }
        if (path == 'property') { box.changeProperty(op); }
        if (path == 'mapValue') { change(box.byName.get('k'), op); }
        if (path == 'mapObject') { change((Set<Integer>) box.anyByName.get('k'), op); }
        if (path == 'nested') { change(box.nested[0], op); }
        if (path == 'innerField') { box.nextBox.changeField(op); }
        return box.shown(local, localObject);
    }
}
