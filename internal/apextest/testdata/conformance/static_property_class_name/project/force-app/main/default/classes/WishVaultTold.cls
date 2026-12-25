public class WishVaultTold {
    private static WishVaultTold one;
    public static WishVaultTold wishVaultTold { get { if (one == null) { one = new WishVaultTold(); } return one; } }
    public Integer count = 0;
    public String told() { count++; return 'told ' + count; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += wishVaultTold.told() + ' '; } return out; }
}
