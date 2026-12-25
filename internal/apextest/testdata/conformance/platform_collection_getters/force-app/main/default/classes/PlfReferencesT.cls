@IsTest
private class PlfReferencesT {
    @IsTest static void run() { String came; try { came = PlfReferences.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfReferences: ' + came); }
}
