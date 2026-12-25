@IsTest
private class PlfRecordTypesByNameT {
    @IsTest static void run() { String came; try { came = PlfRecordTypesByName.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRecordTypesByName: ' + came); }
}
