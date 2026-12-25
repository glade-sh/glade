public class WishVaultBoth {
    private static WishVaultBoth one;
    public static WishVaultBoth wishVaultBoth { get { if (one == null) { one = new WishVaultBoth(); } return one; } }
    public Integer count = 0;
    public String get() { count++; return 'got ' + count; }
    public static String pick() { return 'static'; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += wishVaultBoth.pick() + ' '; } return out; }
}
