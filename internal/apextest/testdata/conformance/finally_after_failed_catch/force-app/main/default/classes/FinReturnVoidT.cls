@IsTest
private class FinReturnVoidT {
    @IsTest static void finReturnVoid() { try { FinReturnVoid.run(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinReturnVoid: ' + FinRun.trail); }
}
