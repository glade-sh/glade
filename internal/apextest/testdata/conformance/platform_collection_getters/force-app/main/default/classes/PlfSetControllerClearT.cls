@IsTest
private class PlfSetControllerClearT {
    @IsTest static void run() { String came; try { came = PlfSetControllerClear.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfSetControllerClear: ' + came); }
}
