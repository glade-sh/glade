public class PikNarrow {
    public static String f(Object o) {
        return 'Object';
    }
    public static String f(Account o) {
        return 'Account';
    }
    public static String f(List<Account> o) {
        return 'List<Account>';
    }
    public static String f(Map<Id, Account> o) {
        return 'Map<Id, Account>';
    }
    public static String f(String o) {
        return 'String';
    }
    public static String f(Integer o) {
        return 'Integer';
    }
}
