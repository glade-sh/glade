@IsTest
private class PlfParentRowT {
    @IsTest static void run() { String came; try { came = PlfParentRow.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfParentRow: ' + came); }
}
