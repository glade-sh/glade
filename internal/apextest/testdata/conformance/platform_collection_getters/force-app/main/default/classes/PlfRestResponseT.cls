@IsTest
private class PlfRestResponseT {
    @IsTest static void run() { String came; try { came = PlfRestResponse.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfRestResponse: ' + came); }
}
