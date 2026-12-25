public class CnvTake {
    public static Set<String> kept;
    public static Map<String, String> keptMap;
    public Set<String> held;
    public Map<String, String> heldMap;
    public Set<String> prop { get; set; }
    public Map<String, String> propMap { get; set; }
    public CnvTake() { }
    public CnvTake(Set<String> given) { }
    public CnvTake(Map<String, String> given) { }
    public static String one(Set<String> given) { return 'one'; }
    public static String oneMap(Map<String, String> given) { return 'one'; }
    public static String two(Set<String> given) { return 'texts'; }
    public static String two(Object given) { return 'object'; }
    public static String twoMap(Map<String, String> given) { return 'texts'; }
    public static String twoMap(Object given) { return 'object'; }
    public static String wide(Iterable<String> given) { return 'texts'; }
    public static String wide(Object given) { return 'object'; }
    public static String longs(Set<Long> given) { return 'longs'; }
    public static String longs(Object given) { return 'object'; }
    public static String bases(Set<CnvBase> given) { return 'bases'; }
    public static String bases(Object given) { return 'object'; }
    public static String longList(List<Long> given) { return 'longs'; }
    public static String longList(Object given) { return 'object'; }
    public static String longKeys(Map<Long, String> given) { return 'longs'; }
    public static String longKeys(Object given) { return 'object'; }
    public static String longValues(Map<String, Long> given) { return 'longs'; }
    public static String longValues(Object given) { return 'object'; }
}
