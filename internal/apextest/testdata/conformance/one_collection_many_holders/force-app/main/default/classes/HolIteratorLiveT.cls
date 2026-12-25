@IsTest
private class HolIteratorLiveT {
    @IsTest static void run() { String came; try { came = HolIteratorLive.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolIteratorLive: ' + came); }
}
