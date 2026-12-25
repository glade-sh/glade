@IsTest
private class CstTypesT {
    @IsTest static void run() { String came; try { came = CstTypes.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstTypes: ' + came); }
}
