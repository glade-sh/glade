@IsTest
private class PlfFieldsPutT {
    @IsTest static void run() { String came; try { came = PlfFieldsPut.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFieldsPut: ' + came); }
}
