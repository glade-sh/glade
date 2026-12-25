@IsTest
private class CstListOfListsAsListsT {
    @IsTest static void run() { String came; try { came = CstListOfListsAsLists.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstListOfListsAsLists: ' + came); }
}
