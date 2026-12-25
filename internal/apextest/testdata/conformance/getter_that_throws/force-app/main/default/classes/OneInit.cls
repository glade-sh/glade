public class OneInit {
    public static OneInit kept = make();
    public static OneInit make() { OneSource.shyly(); return new OneInit(); }
    public String told() { return 'told'; }
}
