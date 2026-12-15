public class G2PHelper {
    public static String observed;
    public static String fieldsProbe() {
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
            return 'rows|' + rows.size();
        } catch (Exception e) {
            return e.getTypeName() + '|' + e.getMessage();
        }
    }
    public static String optionsProbe(Id seed) {
        try {
            Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(true).build();
            List<SObject> rows = Database.queryWithBinds('SELECT Id FROM Account LIMIT 1 SET OPTIONS :opts',
                new Map<String,Object>{'opts' => opts}, AccessLevel.SYSTEM_MODE);
            return 'rows|' + rows.size() + '|seed|' + (rows.size() == 1 && rows[0].Id == seed);
        } catch (Exception e) {
            return e.getTypeName() + '|' + e.getMessage();
        }
    }
}
