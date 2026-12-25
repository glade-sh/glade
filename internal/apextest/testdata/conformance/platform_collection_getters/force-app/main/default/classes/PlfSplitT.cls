@IsTest
private class PlfSplitT {
    @IsTest static void run() { String came; try { came = PlfSplit.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfSplit: ' + came); }
}
