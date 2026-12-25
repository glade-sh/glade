@IsTest
private class CstTextKeyAsObjectKeyT {
    @IsTest static void run() { String came; try { came = CstTextKeyAsObjectKey.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstTextKeyAsObjectKey: ' + came); }
}
