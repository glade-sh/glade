@IsTest
private class PlfPicklistOneDescribeT {
    @IsTest static void run() { String came; try { came = PlfPicklistOneDescribe.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfPicklistOneDescribe: ' + came); }
}
