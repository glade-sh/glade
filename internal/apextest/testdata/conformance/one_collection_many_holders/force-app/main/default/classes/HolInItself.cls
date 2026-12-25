public class HolInItself {
    public static String run() { List<Object> a = new List<Object>{ 1 }; List<Integer> b = new List<Integer>{ 2 }; a.add(b); a.addAll(new List<Object>{ b }); b.add(9); return '' + a; }
}
