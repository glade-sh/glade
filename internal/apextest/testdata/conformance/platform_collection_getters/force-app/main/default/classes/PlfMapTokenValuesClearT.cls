@IsTest
private class PlfMapTokenValuesClearT {
    @IsTest static void run() { String came; try { came = PlfMapTokenValuesClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapTokenValuesClear: ' + came); }
}
