@IsTest
private class PlfApprovalT {
    @IsTest static void run() { String came; try { came = PlfApproval.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfApproval: ' + came); }
}
