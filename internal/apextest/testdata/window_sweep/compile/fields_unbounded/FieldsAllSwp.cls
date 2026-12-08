public class FieldsAllSwp {
    public void run() {
        List<Account> rows = [SELECT FIELDS(ALL) FROM Account LIMIT 200];
        System.debug(rows.size());
    }
}
