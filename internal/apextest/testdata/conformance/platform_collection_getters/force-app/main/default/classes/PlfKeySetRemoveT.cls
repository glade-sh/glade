@IsTest
private class PlfKeySetRemoveT {
    @IsTest static void run() { String came; try { came = PlfKeySetRemove.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfKeySetRemove: ' + came); }
}
