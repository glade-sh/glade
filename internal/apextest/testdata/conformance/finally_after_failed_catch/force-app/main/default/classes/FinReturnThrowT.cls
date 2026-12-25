@IsTest
private class FinReturnThrowT {
    @IsTest static void finReturnThrow() { try { FinRun.add('returned ' + FinReturnThrow.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnThrow: ' + FinRun.trail); }
}
