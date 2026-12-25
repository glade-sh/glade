@IsTest
private class CstIntegerKeyAsObjectT {
    @IsTest static void run() { String came; try { came = CstIntegerKeyAsObject.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIntegerKeyAsObject: ' + came); }
}
