@IsTest
private class PlfInboundT {
    @IsTest static void run() { String came; try { came = PlfInbound.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfInbound: ' + came); }
}
