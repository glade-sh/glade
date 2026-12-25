@IsTest
private class PlfMapDescribeRemoveT {
    @IsTest static void run() { String came; try { came = PlfMapDescribeRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribeRemove: ' + came); }
}
