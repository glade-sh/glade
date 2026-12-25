public class HolCopies {
    public static String run() { List<Integer> a = new List<Integer>{ 1, 2 }; List<Integer> b = new List<Integer>(a), c = a.clone(); List<List<Integer>> d = new List<List<Integer>>{ a }; List<List<Integer>> e = d.clone(); a.add(9); return a + ' ' + b + ' ' + c + ' ' + d + ' ' + e; }
}
