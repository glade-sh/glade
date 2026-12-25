public class WishVaultUser {
    public static String outside() { String out = ''; for (Integer i = 0; i < 3; i++) { out += WishVault.wishVault.get() + ' '; } return out; }
    public static String written() { return WishVault.wishVault.get() + ' ' + WishVault.wishVault.get() + ' ' + WishVault.wishVault.get(); }
    public static String local() { String out = ''; WishVault wishVault = new WishVault(); for (Integer i = 0; i < 3; i++) { out += wishVault.get() + ' '; } return out; }
    public WishVaultPlain wishVaultPlain = new WishVaultPlain();
    public String field() { String out = ''; for (Integer i = 0; i < 3; i++) { out += wishVaultPlain.get() + ' '; } return out; }
}
