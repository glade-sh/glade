@IsTest
private class PlfSetControllerSelectedT {
    @IsTest static void run() { String came; try { came = PlfSetControllerSelected.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfSetControllerSelected: ' + came); }
}
