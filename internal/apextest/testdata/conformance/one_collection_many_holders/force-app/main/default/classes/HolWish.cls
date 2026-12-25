public class HolWish {
    public static HolWish kept;
    public static List<String> common;
    public static List<String> second;
    public Object loosely;
    public List<String> typed;
    public List<String> prop { get; set; }
    public HolWish nextOne;
    public List<Object> all = new List<Object>();
    public static void start() { common = new List<String>{ 'a' }; kept = new HolWish(); kept.loosely = common; }
    public static void viaObject() { ((List<String>) kept.loosely).add('b'); }
    public static void viaStatic() { common.add('b'); }
    public static void below() { viaObject(); }
}
