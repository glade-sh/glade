@IsTest
private class PlfMapDescribeKeysClearT {
    @IsTest static void run() { String came; try { came = PlfMapDescribeKeysClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribeKeysClear: ' + came); }
}
