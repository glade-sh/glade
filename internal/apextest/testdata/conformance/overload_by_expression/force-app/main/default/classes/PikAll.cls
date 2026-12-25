public class PikAll {
    public static String f(Object o) {
        return 'Object';
    }
    public static String f(SObject o) {
        return 'SObject';
    }
    public static String f(Account o) {
        return 'Account';
    }
    public static String f(List<SObject> o) {
        return 'List<SObject>';
    }
    public static String f(List<Account> o) {
        return 'List<Account>';
    }
    public static String f(Map<Id, SObject> o) {
        return 'Map<Id, SObject>';
    }
    public static String f(Map<Id, Account> o) {
        return 'Map<Id, Account>';
    }
    public static String f(Integer o) {
        return 'Integer';
    }
    public static String f(Long o) {
        return 'Long';
    }
    public static String f(String o) {
        return 'String';
    }
}
