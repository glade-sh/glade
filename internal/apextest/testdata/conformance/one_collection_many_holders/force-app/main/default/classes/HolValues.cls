public class HolValues {
    public static String run() { Map<String, List<Integer>> a = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1 } }; a.values()[0].add(9); Set<String> keys = a.keySet(); a.put('b', null); return a + ' ' + keys; }
}
