@IsTest
private class PlfFieldsKeysRemoveT {
    @IsTest static void run() { String came; try { came = PlfFieldsKeysRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFieldsKeysRemove: ' + came); }
}
