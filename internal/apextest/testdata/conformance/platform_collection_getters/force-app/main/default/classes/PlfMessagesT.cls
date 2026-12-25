@IsTest
private class PlfMessagesT {
    @IsTest static void run() { String came; try { came = PlfMessages.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMessages: ' + came); }
}
