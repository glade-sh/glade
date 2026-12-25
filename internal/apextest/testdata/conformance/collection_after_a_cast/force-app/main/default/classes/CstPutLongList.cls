public class CstPutLongList {
    public static String run() { List<Integer> a = new List<Integer>{ 1 }; List<Long> b = a; b.add(2L); return a.size() + ' ' + b.size(); }
}
