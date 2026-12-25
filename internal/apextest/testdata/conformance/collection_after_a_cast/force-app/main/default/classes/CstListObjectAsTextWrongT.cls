@IsTest
private class CstListObjectAsTextWrongT {
    @IsTest static void run() { String came; try { came = CstListObjectAsTextWrong.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListObjectAsTextWrong: ' + came); }
}
