@IsTest
private class CstIdAccountAsTextAccountT {
    @IsTest static void run() { String came; try { came = CstIdAccountAsTextAccount.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdAccountAsTextAccount: ' + came); }
}
