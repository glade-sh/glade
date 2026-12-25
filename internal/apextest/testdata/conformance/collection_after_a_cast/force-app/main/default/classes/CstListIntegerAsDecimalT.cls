@IsTest
private class CstListIntegerAsDecimalT {
    @IsTest static void run() { String came; try { came = CstListIntegerAsDecimal.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListIntegerAsDecimal: ' + came); }
}
