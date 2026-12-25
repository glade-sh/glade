public class WishVaultField {
    private static WishVaultField one;
    public static WishVaultField wishVaultField = new WishVaultField();
    public Integer count = 0;
    public String get() { count++; return 'got ' + count; }
    public static String run() { String out = ''; for (Integer i = 0; i < 3; i++) { out += wishVaultField.get() + ' '; } return out; }
}
