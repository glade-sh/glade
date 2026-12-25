public class WishOuterText {
    public static String go(String o) { return 'outer text'; }
    public class Part {
        public String go(Object a) { return 'part object'; }
        public String run() { return go('x'); }
    }
}
