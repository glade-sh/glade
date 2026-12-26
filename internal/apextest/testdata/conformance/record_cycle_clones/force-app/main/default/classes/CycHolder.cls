public class CycHolder {
    public static Account kept;
    public Account held;
    public static Account handed(Account a) {
        return a.clone(false, true);
    }
}
