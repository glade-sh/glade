@IsTest
private class PlfRestContextT {
    @IsTest static void run() { String came; try { came = PlfRestContext.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRestContext: ' + came); }
}
