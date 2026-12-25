@IsTest
private class CstListRecordAsAccountT {
    @IsTest static void run() { String came; try { came = CstListRecordAsAccount.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListRecordAsAccount: ' + came); }
}
