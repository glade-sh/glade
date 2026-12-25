@IsTest
private class CstObjectAsIntegerT {
    @IsTest static void run() { String came; try { came = CstObjectAsInteger.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstObjectAsInteger: ' + came); }
}
