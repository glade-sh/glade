@IsTest
private class CrnNotesListedTest {
    private static String listedAnswer() {
        String names = '';
        for (Schema.ChildRelationship c : Case.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(c.getChildSObject()) == 'AttachedContentNote') { names += c.getField() + '=' + c.getRelationshipName() + ' '; }
        }
        return 'object ' + Schema.getGlobalDescribe().containsKey('AttachedContentNote') + ' ' + names;
    }
    @IsTest static void listed() {
        String got;
        try { got = listedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
