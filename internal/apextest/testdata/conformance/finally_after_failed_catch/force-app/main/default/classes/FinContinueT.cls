@IsTest
private class FinContinueT {
    @IsTest static void finContinue() { try { FinContinue.run(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } System.assert(false, 'ROWS\nFinContinue: ' + FinRun.trail); }
}
