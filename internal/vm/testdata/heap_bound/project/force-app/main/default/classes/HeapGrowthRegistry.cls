public class HeapGrowthRegistry {
    public static Set<String> names = new Set<String>{ 'n0', 'n1', 'n2' };
    public static Map<String, HeapGrowthShapes.Row> byName = new Map<String, HeapGrowthShapes.Row>();
    public static HeapGrowthShapes.Level level = HeapGrowthShapes.Level.HIGH;
}
