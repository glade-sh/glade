public class LeadCountQuery {
    public static String q() {
        try { return String.valueOf(Database.countQuery('SELECT COUNT() FROM Lead')); }
        catch (Exception e) { return e.getTypeName() + ':' + e.getMessage(); }
    }
}
