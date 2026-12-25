public class WishOuterOther {
    public static String go(Integer o) { return 'outer integer'; }
    public class Part {
        public String go(WishArg a) { return 'part arg'; }
        public String run() { return go(1); }
    }
}
