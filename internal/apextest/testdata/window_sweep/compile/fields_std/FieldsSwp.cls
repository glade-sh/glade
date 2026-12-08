public class FieldsSwp {
    public void run() {
        List<Account> rows = [SELECT FIELDS(STANDARD) FROM Account LIMIT 5];
        System.debug(rows.size());
    }
}
