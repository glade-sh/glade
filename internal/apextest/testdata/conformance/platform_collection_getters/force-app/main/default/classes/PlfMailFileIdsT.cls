@IsTest
private class PlfMailFileIdsT {
    @IsTest static void run() { String came; try { came = PlfMailFileIds.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMailFileIds: ' + came); }
}
