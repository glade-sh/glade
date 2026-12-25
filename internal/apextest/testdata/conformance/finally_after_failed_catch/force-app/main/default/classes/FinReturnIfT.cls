@IsTest
private class FinReturnIfT {
    @IsTest static void finReturnIf() { try { FinRun.add('returned ' + FinReturnIf.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnIf: ' + FinRun.trail); }
}
