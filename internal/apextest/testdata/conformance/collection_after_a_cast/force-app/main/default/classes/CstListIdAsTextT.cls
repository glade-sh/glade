@IsTest
private class CstListIdAsTextT {
    @IsTest static void run() { String came; try { came = CstListIdAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListIdAsText: ' + came); }
}
