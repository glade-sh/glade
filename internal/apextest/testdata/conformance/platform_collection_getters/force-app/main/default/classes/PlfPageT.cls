@IsTest
private class PlfPageT {
    @IsTest static void run() { String came; try { came = PlfPage.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfPage: ' + came); }
}
