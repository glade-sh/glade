public class WishOuterInstance {
    public String go(Object o) { return 'outer instance'; }
    public class Part {
        public String go(WishArg a) { return 'part arg'; }
        public String run(Object o) { return go(o); }
    }
}
