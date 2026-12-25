@IsTest
private class CrnAnswersReadTouchedTest {
    private static String queriedAnswer() {
        Type child = Type.forName('AssessmentQue' + 'stionResponse');
        Object o = child == null ? null : child.newInstance();
        insert new Contact(LastName = 'c');
        SObject row = Database.query('SELECT Id FROM Contact LIMIT 1')[0];
        try { List<SObject> r = row.getSObjects('AssessmentQuestionResponses'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void queried() {
        String got;
        try { got = queriedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
