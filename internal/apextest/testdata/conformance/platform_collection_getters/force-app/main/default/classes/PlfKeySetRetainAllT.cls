@IsTest
private class PlfKeySetRetainAllT {
    @IsTest static void run() { String came; try { came = PlfKeySetRetainAll.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfKeySetRetainAll: ' + came); }
}
