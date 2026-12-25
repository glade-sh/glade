@IsTest
private class FinReturnTryT {
    @IsTest static void finReturnTry() { try { FinRun.add('returned ' + FinReturnTry.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnTry: ' + FinRun.trail); }
}
