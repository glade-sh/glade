@IsTest
private class FinReturnCallT {
    @IsTest static void finReturnCall() { try { FinRun.add('returned ' + FinReturnCall.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnCall: ' + FinRun.trail); }
}
