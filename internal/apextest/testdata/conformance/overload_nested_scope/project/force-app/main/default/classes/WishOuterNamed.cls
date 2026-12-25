public class WishOuterNamed {
    public static String go(String o) { return 'outer text'; }
    public class Part {
        public String go(Object a) { return 'part object'; }
        public String run() { return WishOuterNamed.go('x'); }
        public String own() { return this.go('x'); }
    }
}
