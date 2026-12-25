public class WishStaticSub extends WishStaticBase {
    public static String go(WishArg a) { return 'sub arg'; }
    public static String unqualified(Object o) { return go(o); }
}
