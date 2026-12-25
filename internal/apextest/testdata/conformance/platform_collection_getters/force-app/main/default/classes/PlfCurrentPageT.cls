@IsTest
private class PlfCurrentPageT {
    @IsTest static void run() { String came; try { came = PlfCurrentPage.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfCurrentPage: ' + came); }
}
