@IsTest
private class PlfDmlFieldsT {
    @IsTest static void run() { String came; try { came = PlfDmlFields.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfDmlFields: ' + came); }
}
