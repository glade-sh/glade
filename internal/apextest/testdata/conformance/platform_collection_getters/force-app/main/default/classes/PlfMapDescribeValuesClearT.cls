@IsTest
private class PlfMapDescribeValuesClearT {
    @IsTest static void run() { String came; try { came = PlfMapDescribeValuesClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribeValuesClear: ' + came); }
}
