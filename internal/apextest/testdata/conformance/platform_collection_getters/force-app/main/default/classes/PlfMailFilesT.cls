@IsTest
private class PlfMailFilesT {
    @IsTest static void run() { String came; try { came = PlfMailFiles.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMailFiles: ' + came); }
}
