@IsTest
private class CstListIntegerAsLongT {
    @IsTest static void run() { String came; try { came = CstListIntegerAsLong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListIntegerAsLong: ' + came); }
}
