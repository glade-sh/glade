public class HolTypedSetString {
    public static HolTypedSetString kept;
    public static Set<String> common;
    public Set<String> typed;
    public Object loosely;
    public static void start() { common = new Set<String>{ 'a' }; kept = new HolTypedSetString(); kept.loosely = common; }
    public static void viaObject() { ((Set<String>) kept.loosely).add('b'); }
    public static void viaStatic() { common.add('b'); }
}
