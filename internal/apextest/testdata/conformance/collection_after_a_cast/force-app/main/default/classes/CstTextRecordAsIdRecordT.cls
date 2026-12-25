@IsTest
private class CstTextRecordAsIdRecordT {
    @IsTest static void run() { String came; try { came = CstTextRecordAsIdRecord.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstTextRecordAsIdRecord: ' + came); }
}
