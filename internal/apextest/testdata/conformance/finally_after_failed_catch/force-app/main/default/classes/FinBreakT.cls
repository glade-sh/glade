@IsTest
private class FinBreakT {
    @IsTest static void finBreak() { try { FinBreak.run(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinBreak: ' + FinRun.trail); }
}
