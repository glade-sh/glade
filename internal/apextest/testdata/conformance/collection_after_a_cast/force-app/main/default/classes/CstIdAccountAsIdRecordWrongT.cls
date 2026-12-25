@IsTest
private class CstIdAccountAsIdRecordWrongT {
    @IsTest static void run() { String came; try { came = CstIdAccountAsIdRecordWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdAccountAsIdRecordWrong: ' + came); }
}
