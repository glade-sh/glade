@IsTest
private class PlfKeySetAddT {
    @IsTest static void run() { String came; try { came = PlfKeySetAdd.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfKeySetAdd: ' + came); }
}
