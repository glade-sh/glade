@IsTest
private class CstIntegerAsLongValueT {
    @IsTest static void run() { String came; try { came = CstIntegerAsLongValue.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIntegerAsLongValue: ' + came); }
}
