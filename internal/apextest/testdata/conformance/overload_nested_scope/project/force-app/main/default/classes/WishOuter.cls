public class WishOuter {
    public static String go(Object o) { return 'outer object'; }
    public class Part {
        public String go(WishArg a) { return 'part arg'; }
        public String run(Object o) { return go(o); }
    }
}
