@IsTest
private class PlfControllerT {
    @IsTest static void run() { String came; try { came = PlfController.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfController: ' + came); }
}
