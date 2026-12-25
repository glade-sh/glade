@IsTest
private class FinBreakReturnT {
    @IsTest static void finBreakReturn() { try { FinRun.add('returned ' + FinBreakReturn.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinBreakReturn: ' + FinRun.trail); }
}
