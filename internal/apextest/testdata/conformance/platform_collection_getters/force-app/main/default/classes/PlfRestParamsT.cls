@IsTest
private class PlfRestParamsT {
    @IsTest static void run() { String came; try { came = PlfRestParams.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRestParams: ' + came); }
}
