@IsTest
private class PlfErrorsT {
    @IsTest static void run() { String came; try { came = PlfErrors.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfErrors: ' + came); }
}
