public inherited sharing class WxInheritedCounter {
    public static String run(Id lid) {
        String q, a;
        try { q = String.valueOf(Database.countQuery('SELECT count() FROM Lead WHERE Id = \'' + lid + '\'')); } catch (Exception e) { q = 'E'; }
        try { a = String.valueOf(Database.countQuery('SELECT count() FROM Lead')); } catch (Exception e) { a = 'E'; }
        return 'q=' + q + '|all=' + a;
    }
}
