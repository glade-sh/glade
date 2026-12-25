public class WishVaultPlain {
    private static WishVaultPlain one;
    public static WishVaultPlain single { get { if (one == null) { one = new WishVaultPlain(); } return one; } }
    public Integer count = 0;
    public String get() { count++; return 'got ' + count; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += single.get() + ' '; } return out; }
}
