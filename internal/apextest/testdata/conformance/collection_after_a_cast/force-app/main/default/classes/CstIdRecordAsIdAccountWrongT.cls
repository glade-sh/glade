@IsTest
private class CstIdRecordAsIdAccountWrongT {
    @IsTest static void run() { String came; try { came = CstIdRecordAsIdAccountWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdRecordAsIdAccountWrong: ' + came); }
}
