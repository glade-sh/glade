@IsTest
private class HolSetIdTypesT {
    @IsTest static void run() { String came; try { came = HolSetIdTypes.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nHolSetIdTypes: ' + came); }
}
