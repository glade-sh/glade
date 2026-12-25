@IsTest
private class PlfFieldsRemoveT {
    @IsTest static void run() { String came; try { came = PlfFieldsRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFieldsRemove: ' + came); }
}
