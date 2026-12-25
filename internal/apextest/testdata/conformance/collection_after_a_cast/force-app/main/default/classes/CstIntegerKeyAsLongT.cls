@IsTest
private class CstIntegerKeyAsLongT {
    @IsTest static void run() { String came; try { came = CstIntegerKeyAsLong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIntegerKeyAsLong: ' + came); }
}
