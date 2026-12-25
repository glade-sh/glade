@IsTest
private class CstIdRecordAsIdAccountT {
    @IsTest static void run() { String came; try { came = CstIdRecordAsIdAccount.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdRecordAsIdAccount: ' + came); }
}
