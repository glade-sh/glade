@IsTest
private class CstSetAsSameT {
    @IsTest static void run() { String came; try { came = CstSetAsSame.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstSetAsSame: ' + came); }
}
