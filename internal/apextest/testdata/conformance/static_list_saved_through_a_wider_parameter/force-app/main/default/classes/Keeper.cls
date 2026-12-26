public class Keeper {
    public static List<Account> rows;
    public static List<Database.SaveResult> save(List<SObject> given) {
        return Database.insert(given);
    }
    public static void saveStatement(List<SObject> given) {
        insert given;
    }
    public static String pick(List<SObject> given) {
        return 'wide';
    }
    public static String pick(List<Account> given) {
        return 'narrow';
    }
}
