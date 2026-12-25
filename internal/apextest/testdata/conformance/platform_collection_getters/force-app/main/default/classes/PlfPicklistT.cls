@IsTest
private class PlfPicklistT {
    @IsTest static void run() { String came; try { came = PlfPicklist.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfPicklist: ' + came); }
}
