@IsTest
private class PlfRecordTypesOneDescribeT {
    @IsTest static void run() { String came; try { came = PlfRecordTypesOneDescribe.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRecordTypesOneDescribe: ' + came); }
}
