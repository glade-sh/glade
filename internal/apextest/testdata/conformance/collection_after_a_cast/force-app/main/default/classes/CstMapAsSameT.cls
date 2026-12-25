@IsTest
private class CstMapAsSameT {
    @IsTest static void run() { String came; try { came = CstMapAsSame.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstMapAsSame: ' + came); }
}
