@IsTest
private class FinBreakThrowT {
    @IsTest static void finBreakThrow() { try { FinBreakThrow.run(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinBreakThrow: ' + FinRun.trail); }
}
