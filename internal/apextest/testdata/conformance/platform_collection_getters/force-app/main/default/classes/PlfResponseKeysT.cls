@IsTest
private class PlfResponseKeysT {
    @IsTest static void run() { String came; try { came = PlfResponseKeys.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfResponseKeys: ' + came); }
}
