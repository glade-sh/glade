@IsTest
private class PlfFieldsClearT {
    @IsTest static void run() { String came; try { came = PlfFieldsClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFieldsClear: ' + came); }
}
