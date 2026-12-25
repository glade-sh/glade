@IsTest
private class CstIdAccountAsTextRecordT {
    @IsTest static void run() { String came; try { came = CstIdAccountAsTextRecord.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdAccountAsTextRecord: ' + came); }
}
