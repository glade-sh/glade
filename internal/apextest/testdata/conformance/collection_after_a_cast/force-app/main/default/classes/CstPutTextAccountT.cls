@IsTest
private class CstPutTextAccountT {
    @IsTest static void run() { String came; try { came = CstPutTextAccount.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutTextAccount: ' + came); }
}
