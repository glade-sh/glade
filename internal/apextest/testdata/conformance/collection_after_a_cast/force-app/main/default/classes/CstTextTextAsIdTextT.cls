@IsTest
private class CstTextTextAsIdTextT {
    @IsTest static void run() { String came; try { came = CstTextTextAsIdText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstTextTextAsIdText: ' + came); }
}
