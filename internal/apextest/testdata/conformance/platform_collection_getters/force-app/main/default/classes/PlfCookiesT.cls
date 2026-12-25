@IsTest
private class PlfCookiesT {
    @IsTest static void run() { String came; try { came = PlfCookies.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfCookies: ' + came); }
}
