public class HolMap {
    public static Map<String, Integer> kept;
    public static Object keptObject;
    public Map<String, Integer> typed;
    public Object loosely;
    public Map<String, Integer> property { get; set; }
    public Map<String, Map<String, Integer>> byName;
    public Map<String, Object> anyByName;
    public List<Map<String, Integer>> nested;
    public List<Object> anyList;
    public HolMap nextBox;
    public HolMap(Map<String, Integer> one) { typed = one; loosely = one; property = one; byName = new Map<String, Map<String, Integer>>{ 'k' => one }; anyByName = new Map<String, Object>{ 'k' => one }; nested = new List<Map<String, Integer>>{ one }; anyList = new List<Object>{ one }; }
    static void note(Map<String, List<String>> seen, String holder, Object value) { String text = String.valueOf(value); if (!seen.containsKey(text)) { seen.put(text, new List<String>()); } seen.get(text).add(holder); }
    // Which holders show which contents.
    public String shown(Map<String, Integer> local, Object localObject) {
        Map<String, List<String>> seen = new Map<String, List<String>>();
        note(seen, 'local', local); note(seen, 'localObject', localObject); note(seen, 'static', kept); note(seen, 'staticObject', keptObject); 
        note(seen, 'field', typed); note(seen, 'fieldObject', loosely); note(seen, 'property', property); note(seen, 'mapValue', byName.get('k')); note(seen, 'mapObject', anyByName.get('k')); note(seen, 'nested', nested[0]); note(seen, 'listObject', anyList[0]); note(seen, 'innerField', nextBox.typed); note(seen, 'innerObject', nextBox.loosely);
        List<String> parts = new List<String>(); List<String> texts = new List<String>(seen.keySet()); texts.sort();
        for (String text : texts) { parts.add(text + (seen.size() == 1 ? ' all' : ' ' + String.join(seen.get(text), ' '))); }
        return String.join(parts, ' | ');
    }
    static void change(Map<String, Integer> given, String op) {
        if (op == 'put') { given.put('z', 9); }
        if (op == 'overwrite') { given.put('c', 9); }
        if (op == 'remove') { given.remove('c'); }
        if (op == 'clear') { given.clear(); }
        if (op == 'putAll') { given.putAll(new Map<String, Integer>{ 'y' => 8 }); }
        if (op == 'newOne') { given = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; given.clear(); }
    }
    static void changeObject(Object given, String op) { change((Map<String, Integer>) given, op); if (op == 'newOne') { given = null; } }
    static void changeStatic(String op) {
        if (op == 'put') { kept.put('z', 9); }
        if (op == 'overwrite') { kept.put('c', 9); }
        if (op == 'remove') { kept.remove('c'); }
        if (op == 'clear') { kept.clear(); }
        if (op == 'putAll') { kept.putAll(new Map<String, Integer>{ 'y' => 8 }); }
        if (op == 'newOne') { kept = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; kept.clear(); }
    }
    void changeField(String op) {
        if (op == 'put') { typed.put('z', 9); }
        if (op == 'overwrite') { typed.put('c', 9); }
        if (op == 'remove') { typed.remove('c'); }
        if (op == 'clear') { typed.clear(); }
        if (op == 'putAll') { typed.putAll(new Map<String, Integer>{ 'y' => 8 }); }
        if (op == 'newOne') { typed = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; typed.clear(); }
    }
    void changeProperty(String op) {
        if (op == 'put') { this.property.put('z', 9); }
        if (op == 'overwrite') { this.property.put('c', 9); }
        if (op == 'remove') { this.property.remove('c'); }
        if (op == 'clear') { this.property.clear(); }
        if (op == 'putAll') { this.property.putAll(new Map<String, Integer>{ 'y' => 8 }); }
        if (op == 'newOne') { property = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; property.clear(); }
    }
    void changeCast(String op) {
        if (op == 'put') { ((Map<String, Integer>) loosely).put('z', 9); }
        if (op == 'overwrite') { ((Map<String, Integer>) loosely).put('c', 9); }
        if (op == 'remove') { ((Map<String, Integer>) loosely).remove('c'); }
        if (op == 'clear') { ((Map<String, Integer>) loosely).clear(); }
        if (op == 'putAll') { ((Map<String, Integer>) loosely).putAll(new Map<String, Integer>{ 'y' => 8 }); }
        if (op == 'newOne') { loosely = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; }
    }
    public static String run(String path, String op) {
        Map<String, Integer> local = new Map<String, Integer>{ 'c' => 3, 'a' => 1 }; Object localObject = local; kept = local; keptObject = local; 
        HolMap box = new HolMap(local); box.nextBox = new HolMap(local);
        if (path == 'parameter') { change(local, op); }
        if (path == 'object') { changeObject(localObject, op); }
        if (path == 'static') { changeStatic(op); }
        if (path == 'staticObject') { change((Map<String, Integer>) keptObject, op); }
        if (path == 'field') { box.changeField(op); }
        if (path == 'fieldObject') { box.changeCast(op); }
        if (path == 'property') { box.changeProperty(op); }
        if (path == 'mapValue') { change(box.byName.get('k'), op); }
        if (path == 'mapObject') { change((Map<String, Integer>) box.anyByName.get('k'), op); }
        if (path == 'nested') { change(box.nested[0], op); }
        if (path == 'innerField') { box.nextBox.changeField(op); }
        return box.shown(local, localObject);
    }
}
