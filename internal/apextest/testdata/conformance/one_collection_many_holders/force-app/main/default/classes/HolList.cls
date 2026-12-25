public class HolList {
    public static List<Integer> kept;
    public static Object keptObject;
    public static Iterable<Integer> keptIterable;
    public List<Integer> typed;
    public Object loosely;
    public Iterable<Integer> loose;
    public List<Integer> property { get; set; }
    public Map<String, List<Integer>> byName;
    public Map<String, Object> anyByName;
    public List<List<Integer>> nested;
    public List<Object> anyList;
    public HolList nextBox;
    public HolList(List<Integer> one) { typed = one; loosely = one; loose = one; property = one; byName = new Map<String, List<Integer>>{ 'k' => one }; anyByName = new Map<String, Object>{ 'k' => one }; nested = new List<List<Integer>>{ one }; anyList = new List<Object>{ one }; }
    static void note(Map<String, List<String>> seen, String holder, Object value) { String text = String.valueOf(value); if (!seen.containsKey(text)) { seen.put(text, new List<String>()); } seen.get(text).add(holder); }
    // Which holders show which contents.
    public String shown(List<Integer> local, Object localObject, Iterable<Integer> localIterable) {
        Map<String, List<String>> seen = new Map<String, List<String>>();
        note(seen, 'local', local); note(seen, 'localObject', localObject); note(seen, 'localIterable', localIterable); note(seen, 'static', kept); note(seen, 'staticObject', keptObject); note(seen, 'staticIterable', keptIterable); 
        note(seen, 'field', typed); note(seen, 'fieldObject', loosely); note(seen, 'fieldIterable', loose); note(seen, 'property', property); note(seen, 'mapValue', byName.get('k')); note(seen, 'mapObject', anyByName.get('k')); note(seen, 'nested', nested[0]); note(seen, 'listObject', anyList[0]); note(seen, 'innerField', nextBox.typed); note(seen, 'innerObject', nextBox.loosely);
        List<String> parts = new List<String>(); List<String> texts = new List<String>(seen.keySet()); texts.sort();
        for (String text : texts) { parts.add(text + (seen.size() == 1 ? ' all' : ' ' + String.join(seen.get(text), ' '))); }
        return String.join(parts, ' | ');
    }
    static void change(List<Integer> given, String op) {
        if (op == 'add') { given.add(9); }
        if (op == 'remove') { given.remove(0); }
        if (op == 'clear') { given.clear(); }
        if (op == 'addAll') { given.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'sort') { given.sort(); }
        if (op == 'index') { given[0] = 9; }
        if (op == 'set') { given.set(0, 9); }
        if (op == 'insert') { given.add(0, 9); }
        if (op == 'newOne') { given = new List<Integer>{ 3, 1, 2 }; given.clear(); }
    }
    static void changeObject(Object given, String op) { change((List<Integer>) given, op); if (op == 'newOne') { given = null; } }
    static void changeStatic(String op) {
        if (op == 'add') { kept.add(9); }
        if (op == 'remove') { kept.remove(0); }
        if (op == 'clear') { kept.clear(); }
        if (op == 'addAll') { kept.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'sort') { kept.sort(); }
        if (op == 'index') { kept[0] = 9; }
        if (op == 'set') { kept.set(0, 9); }
        if (op == 'insert') { kept.add(0, 9); }
        if (op == 'newOne') { kept = new List<Integer>{ 3, 1, 2 }; kept.clear(); }
    }
    void changeField(String op) {
        if (op == 'add') { typed.add(9); }
        if (op == 'remove') { typed.remove(0); }
        if (op == 'clear') { typed.clear(); }
        if (op == 'addAll') { typed.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'sort') { typed.sort(); }
        if (op == 'index') { typed[0] = 9; }
        if (op == 'set') { typed.set(0, 9); }
        if (op == 'insert') { typed.add(0, 9); }
        if (op == 'newOne') { typed = new List<Integer>{ 3, 1, 2 }; typed.clear(); }
    }
    void changeProperty(String op) {
        if (op == 'add') { this.property.add(9); }
        if (op == 'remove') { this.property.remove(0); }
        if (op == 'clear') { this.property.clear(); }
        if (op == 'addAll') { this.property.addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'sort') { this.property.sort(); }
        if (op == 'index') { this.property[0] = 9; }
        if (op == 'set') { this.property.set(0, 9); }
        if (op == 'insert') { this.property.add(0, 9); }
        if (op == 'newOne') { property = new List<Integer>{ 3, 1, 2 }; property.clear(); }
    }
    void changeCast(String op) {
        if (op == 'add') { ((List<Integer>) loosely).add(9); }
        if (op == 'remove') { ((List<Integer>) loosely).remove(0); }
        if (op == 'clear') { ((List<Integer>) loosely).clear(); }
        if (op == 'addAll') { ((List<Integer>) loosely).addAll(new List<Integer>{ 8, 9 }); }
        if (op == 'sort') { ((List<Integer>) loosely).sort(); }
        if (op == 'index') { ((List<Integer>) loosely)[0] = 9; }
        if (op == 'set') { ((List<Integer>) loosely).set(0, 9); }
        if (op == 'insert') { ((List<Integer>) loosely).add(0, 9); }
        if (op == 'newOne') { loosely = new List<Integer>{ 3, 1, 2 }; }
    }
    public static String run(String path, String op) {
        List<Integer> local = new List<Integer>{ 3, 1, 2 }; Object localObject = local; Iterable<Integer> localIterable = local; kept = local; keptObject = local; keptIterable = local; 
        HolList box = new HolList(local); box.nextBox = new HolList(local);
        if (path == 'parameter') { change(local, op); }
        if (path == 'object') { changeObject(localObject, op); }
        if (path == 'iterable') { change((List<Integer>) localIterable, op); }
        if (path == 'static') { changeStatic(op); }
        if (path == 'staticObject') { change((List<Integer>) keptObject, op); }
        if (path == 'field') { box.changeField(op); }
        if (path == 'fieldObject') { box.changeCast(op); }
        if (path == 'property') { box.changeProperty(op); }
        if (path == 'mapValue') { change(box.byName.get('k'), op); }
        if (path == 'mapObject') { change((List<Integer>) box.anyByName.get('k'), op); }
        if (path == 'nested') { change(box.nested[0], op); }
        if (path == 'innerField') { box.nextBox.changeField(op); }
        return box.shown(local, localObject, localIterable);
    }
}
