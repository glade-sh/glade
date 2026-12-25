@IsTest
private class FinReturnTryEndT {
    @IsTest static void finReturnTryEnd() { try { FinRun.add('returned ' + FinReturnTryEnd.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnTryEnd: ' + FinRun.trail); }
}
