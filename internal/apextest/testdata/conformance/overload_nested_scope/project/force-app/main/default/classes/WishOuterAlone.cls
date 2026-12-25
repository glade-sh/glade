public class WishOuterAlone {
    public static String go(Object o) { return 'outer object'; }
    public static String go(WishArg o) { return 'outer arg'; }
    public class Part {
        public String run(Object o) { return go(o); }
        public String runArg(WishArg o) { return go(o); }
    }
}
