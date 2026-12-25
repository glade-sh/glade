@IsTest
private class HolRecordsBackT {
    @IsTest static void run() { String came; try { came = HolRecordsBack.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolRecordsBack: ' + came); }
}
