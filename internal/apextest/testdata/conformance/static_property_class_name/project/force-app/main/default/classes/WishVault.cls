public class WishVault {
    private static WishVault one;
    public static WishVault wishVault { get { if (one == null) { one = new WishVault(); } return one; } }
    public Integer count = 0;
    public String get() { count++; return 'got ' + count; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += wishVault.get() + ' '; } return out; }
}
