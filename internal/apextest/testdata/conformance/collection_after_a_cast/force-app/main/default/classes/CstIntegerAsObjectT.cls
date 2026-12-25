@IsTest
private class CstIntegerAsObjectT {
    @IsTest static void run() { String came; try { came = CstIntegerAsObject.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstIntegerAsObject: ' + came); }
}
