@IsTest
private class CstListRecordAsAccountWrongT {
    @IsTest static void run() { String came; try { came = CstListRecordAsAccountWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListRecordAsAccountWrong: ' + came); }
}
