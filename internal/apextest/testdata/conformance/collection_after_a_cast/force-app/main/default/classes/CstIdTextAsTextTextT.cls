@IsTest
private class CstIdTextAsTextTextT {
    @IsTest static void run() { String came; try { came = CstIdTextAsTextText.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIdTextAsTextText: ' + came); }
}
