@IsTest
private class CstSetIdAsTextT {
    @IsTest static void run() { String came; try { came = CstSetIdAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstSetIdAsText: ' + came); }
}
