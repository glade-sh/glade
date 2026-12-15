@IsTest
public class EmHelperGood {
    private static void helper() {
        Account item;
    }
    @IsTest static void verify() { helper(); }
    private static void construct() {
        Object other = new Account();
    }
}
