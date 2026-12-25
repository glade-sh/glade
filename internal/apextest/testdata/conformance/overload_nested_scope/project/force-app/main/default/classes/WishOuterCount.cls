public class WishOuterCount {
    public static String go(String o, String p) { return 'outer two'; }
    public class Part {
        public String go(Object a) { return 'part one'; }
        public String run() { return go('x', 'y'); }
    }
}
