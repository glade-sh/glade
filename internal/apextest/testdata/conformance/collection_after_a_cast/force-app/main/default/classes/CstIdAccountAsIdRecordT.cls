@IsTest
private class CstIdAccountAsIdRecordT {
    @IsTest static void run() { String came; try { came = CstIdAccountAsIdRecord.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdAccountAsIdRecord: ' + came); }
}
