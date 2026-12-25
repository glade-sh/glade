@IsTest
private class CstListValueAsObjectListT {
    @IsTest static void run() { String came; try { came = CstListValueAsObjectList.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListValueAsObjectList: ' + came); }
}
