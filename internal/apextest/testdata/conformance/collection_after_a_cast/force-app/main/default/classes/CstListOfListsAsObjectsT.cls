@IsTest
private class CstListOfListsAsObjectsT {
    @IsTest static void run() { String came; try { came = CstListOfListsAsObjects.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListOfListsAsObjects: ' + came); }
}
