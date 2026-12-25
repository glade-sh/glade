@IsTest
private class PlfMapDescribeClearT {
    @IsTest static void run() { String came; try { came = PlfMapDescribeClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribeClear: ' + came); }
}
