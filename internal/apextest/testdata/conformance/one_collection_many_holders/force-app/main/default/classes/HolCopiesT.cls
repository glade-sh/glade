@IsTest
private class HolCopiesT {
    @IsTest static void run() { String came; try { came = HolCopies.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolCopies: ' + came); }
}
