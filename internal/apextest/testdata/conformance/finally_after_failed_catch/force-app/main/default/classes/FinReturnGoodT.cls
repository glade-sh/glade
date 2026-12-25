@IsTest
private class FinReturnGoodT {
    @IsTest static void finReturnGood() { try { FinRun.add('returned ' + FinReturnGood.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnGood: ' + FinRun.trail); }
}
