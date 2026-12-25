@IsTest
private class CstListValueAsObjectT {
    @IsTest static void run() { String came; try { came = CstListValueAsObject.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListValueAsObject: ' + came); }
}
