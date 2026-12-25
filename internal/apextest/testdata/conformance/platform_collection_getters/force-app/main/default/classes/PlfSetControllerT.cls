@IsTest
private class PlfSetControllerT {
    @IsTest static void run() { String came; try { came = PlfSetController.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfSetController: ' + came); }
}
