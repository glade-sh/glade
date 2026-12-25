@IsTest
private class FinReturnBothT {
    @IsTest static void finReturnBoth() { try { FinRun.add('returned ' + FinReturnBoth.run()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnBoth: ' + FinRun.trail); }
}
