@IsTest
private class FinContinueThrowT {
    @IsTest static void finContinueThrow() { try { FinContinueThrow.run(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinContinueThrow: ' + FinRun.trail); }
}
