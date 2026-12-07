public class FieldsCustomSwp {
    public void run() {
        List<Account> rows = [SELECT FIELDS(CUSTOM) FROM Account LIMIT 5];
        System.debug(rows.size());
    }
}
