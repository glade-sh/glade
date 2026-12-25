@IsTest
private class CrnFilesListedTest {
    private static String listedAnswer() {
        String names = '';
        for (Schema.ChildRelationship c : Account.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(c.getChildSObject()) == 'CombinedAttachment') { names += c.getField() + '=' + c.getRelationshipName() + ' '; }
        }
        return 'object ' + Schema.getGlobalDescribe().containsKey('CombinedAttachment') + ' ' + names;
    }
    @IsTest static void listed() {
        String got;
        try { got = listedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
