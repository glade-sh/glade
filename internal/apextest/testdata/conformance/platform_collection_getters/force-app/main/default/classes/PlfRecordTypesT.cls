@IsTest
private class PlfRecordTypesT {
    @IsTest static void run() { String came; try { came = PlfRecordTypes.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRecordTypes: ' + came); }
}
