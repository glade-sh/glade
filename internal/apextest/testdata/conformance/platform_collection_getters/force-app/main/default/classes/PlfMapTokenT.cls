@IsTest
private class PlfMapTokenT {
    @IsTest static void run() { String came; try { came = PlfMapToken.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapToken: ' + came); }
}
