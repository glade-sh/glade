@IsTest
private class PlfMapDescribeT {
    @IsTest static void run() { String came; try { came = PlfMapDescribe.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribe: ' + came); }
}
