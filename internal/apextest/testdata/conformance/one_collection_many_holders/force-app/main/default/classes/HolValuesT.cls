@IsTest
private class HolValuesT {
    @IsTest static void run() { String came; try { came = HolValues.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolValues: ' + came); }
}
