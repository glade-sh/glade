public class OtvRowHelper {
    public static String describe(List<SObject> rows) {
        SObject first = rows[0];
        return rows.size() + '|' + (first.get('Id') != null);
    }
    public static List<SObject> read() {
        return Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1');
    }
}
