public class HolIteratorLive {
    public static String run() { List<Integer> a = new List<Integer>{ 1, 2 }; Iterator<Integer> i = a.iterator(); a.add(9); Integer n = 0; while (i.hasNext()) { n += i.next(); } return a + ' ' + n; }
}
