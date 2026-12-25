@IsTest
private class PlfSetControllerGivenT {
    @IsTest static void run() { String came; try { came = PlfSetControllerGiven.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfSetControllerGiven: ' + came); }
}
