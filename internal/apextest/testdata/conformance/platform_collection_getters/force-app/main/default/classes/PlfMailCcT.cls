@IsTest
private class PlfMailCcT {
    @IsTest static void run() { String came; try { came = PlfMailCc.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMailCc: ' + came); }
}
