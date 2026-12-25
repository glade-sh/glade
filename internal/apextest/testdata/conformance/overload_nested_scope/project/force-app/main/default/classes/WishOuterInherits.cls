public class WishOuterInherits {
    public static String go(WishArg o) { return 'outer arg'; }
    public virtual class PartBase { public String go(Object o) { return 'part base object'; } }
    public class Part extends PartBase {
        public String run(Object o) { return go(o); }
        public String runArg(WishArg o) { return go(o); }
    }
}
