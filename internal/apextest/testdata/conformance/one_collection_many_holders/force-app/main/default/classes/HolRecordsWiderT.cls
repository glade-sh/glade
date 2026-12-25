@IsTest
private class HolRecordsWiderT {
    @IsTest static void run() { String came; try { came = HolRecordsWider.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolRecordsWider: ' + came); }
}
