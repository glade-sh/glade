public class WishVaultQual {
    private static WishVaultQual one;
    public static WishVaultQual wishVaultQual { get { if (one == null) { one = new WishVaultQual(); } return one; } }
    public Integer count = 0;
    public String get() { count++; return 'got ' + count; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += WishVaultQual.wishVaultQual.get() + ' '; } return out; }
}
