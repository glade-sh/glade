@IsTest
private class HolInItselfT {
    @IsTest static void run() { String came; try { came = HolInItself.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolInItself: ' + came); }
}
