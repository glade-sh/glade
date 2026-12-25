@IsTest
private class PlfMailBccT {
    @IsTest static void run() { String came; try { came = PlfMailBcc.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMailBcc: ' + came); }
}
