public class HolTypedMapStringString {
    public static HolTypedMapStringString kept;
    public static Map<String, String> common;
    public Map<String, String> typed;
    public Object loosely;
    public static void start() { common = new Map<String, String>{ 'a' => 'a' }; kept = new HolTypedMapStringString(); kept.loosely = common; }
    public static void viaObject() { ((Map<String, String>) kept.loosely).put('b', 'b'); }
    public static void viaStatic() { common.put('b', 'b'); }
}
