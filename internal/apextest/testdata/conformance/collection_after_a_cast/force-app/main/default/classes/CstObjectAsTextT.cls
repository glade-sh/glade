@IsTest
private class CstObjectAsTextT {
    @IsTest static void run() { String came; try { came = CstObjectAsText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstObjectAsText: ' + came); }
}
