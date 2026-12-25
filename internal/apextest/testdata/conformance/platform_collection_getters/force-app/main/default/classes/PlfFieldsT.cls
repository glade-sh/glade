@IsTest
private class PlfFieldsT {
    @IsTest static void run() { String came; try { came = PlfFields.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFields: ' + came); }
}
