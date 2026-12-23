@IsTest
public without sharing class TemplateReadProbe {
    public static Integer rowCount(String statement) {
        Integer seen = 0;
        for (SObject item : Database.query(statement)) {
            seen++;
        }
        return seen;
    }

    public static String assignList(String statement) {
        try {
            List<SObject> items = Database.query(statement);
            return 'rows ' + items.size();
        } catch (Exception ex) {
            return ex.getTypeName();
        }
    }

    public static String aggregateCount(String statement) {
        List<AggregateResult> totals = Database.query(statement);
        return totals.size() + ',' + totals[0].get('tally');
    }
}
