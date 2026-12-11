public class G2FieldsHelper__API__ {
    public static String query(String q) {
        String observed;
        try {
            List<SObject> rows = Database.query(q);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        return observed;
    }
}
