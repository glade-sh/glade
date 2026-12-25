@IsTest
private class CrnAnswersListedTest {
    private static String listedAnswer() {
        String names = '';
        for (Schema.ChildRelationship c : Contact.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(c.getChildSObject()) == 'AssessmentQuestionResponse') { names += c.getField() + '=' + c.getRelationshipName() + ' '; }
        }
        return 'object ' + Schema.getGlobalDescribe().containsKey('AssessmentQuestionResponse') + ' ' + names;
    }
    @IsTest static void listed() {
        String got;
        try { got = listedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
