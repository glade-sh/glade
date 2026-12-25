@IsTest
private class PlfChildrenT {
    @IsTest static void run() { String came; try { came = PlfChildren.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfChildren: ' + came); }
}
