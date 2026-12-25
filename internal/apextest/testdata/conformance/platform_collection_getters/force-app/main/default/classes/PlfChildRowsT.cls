@IsTest
private class PlfChildRowsT {
    @IsTest static void run() { String came; try { came = PlfChildRows.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfChildRows: ' + came); }
}
