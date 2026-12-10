public class EmCtorGood {
    public EmCtorGood() {
        Account item;
    }
    private static void construct() {
        Object other = new Account();
    }
}
