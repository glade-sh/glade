@IsTest
private class CrnAnswersNewTouchedTest {
    private static String freshAnswer() {
        Type child = Type.forName('AssessmentQue' + 'stionResponse');
        Object o = child == null ? null : child.newInstance();
        SObject fresh = new Contact();
        try { List<SObject> r = fresh.getSObjects('AssessmentQuestionResponses'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void fresh() {
        String got;
        try { got = freshAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
