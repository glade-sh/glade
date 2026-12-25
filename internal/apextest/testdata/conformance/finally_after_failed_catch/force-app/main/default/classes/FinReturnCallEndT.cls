@IsTest
private class FinReturnCallEndT {
    @IsTest static void finReturnCallEnd() { try { FinRun.add('returned ' + FinReturnCallEnd.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnCallEnd: ' + FinRun.trail); }
}
