@IsTest
private class HolListIdTypesT {
    @IsTest static void run() { String came; try { came = HolListIdTypes.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolListIdTypes: ' + came); }
}
