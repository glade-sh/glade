@IsTest
private class FinReturnThrowEndT {
    @IsTest static void finReturnThrowEnd() { try { FinRun.add('returned ' + FinReturnThrowEnd.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnThrowEnd: ' + FinRun.trail); }
}
