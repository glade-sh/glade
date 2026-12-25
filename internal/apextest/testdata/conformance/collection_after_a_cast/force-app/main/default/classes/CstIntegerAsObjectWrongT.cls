@IsTest
private class CstIntegerAsObjectWrongT {
    @IsTest static void run() { String came; try { came = CstIntegerAsObjectWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIntegerAsObjectWrong: ' + came); }
}
