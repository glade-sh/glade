@IsTest
private class CstListObjectAsTextT {
    @IsTest static void run() { String came; try { came = CstListObjectAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListObjectAsText: ' + came); }
}
