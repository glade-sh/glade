@IsTest
private class CstSetIntegerAsLongT {
    @IsTest static void run() { String came; try { came = CstSetIntegerAsLong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstSetIntegerAsLong: ' + came); }
}
