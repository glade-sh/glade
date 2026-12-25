@IsTest
private class PlfFieldsOverwriteT {
    @IsTest static void run() { String came; try { came = PlfFieldsOverwrite.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfFieldsOverwrite: ' + came); }
}
