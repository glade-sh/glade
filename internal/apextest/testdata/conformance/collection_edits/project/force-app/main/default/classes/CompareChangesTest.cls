@IsTest
private class CompareChangesTest {
    @IsTest static void onTrue3Clear() { System.assert(false, 'got ' + CompareChanges.probe(true,3,'clear')); }
    @IsTest static void onFalse1Clear() { System.assert(false, 'got ' + CompareChanges.probe(false,1,'clear')); }
    @IsTest static void onFalse3Clear() { System.assert(false, 'got ' + CompareChanges.probe(false,3,'clear')); }
    @IsTest static void onTrue3Remove() { System.assert(false, 'got ' + CompareChanges.probe(true,3,'remove')); }
    @IsTest static void onFalse3Remove() { System.assert(false, 'got ' + CompareChanges.probe(false,3,'remove')); }
    @IsTest static void onTrue2Grow() { System.assert(false, 'got ' + CompareChanges.probe(true,2,'grow')); }
    @IsTest static void onFalse2Grow() { System.assert(false, 'got ' + CompareChanges.probe(false,2,'grow')); }
    @IsTest static void onTrue2Replace() { System.assert(false, 'got ' + CompareChanges.probe(true,2,'replace')); }
    @IsTest static void onFalse2Replace() { System.assert(false, 'got ' + CompareChanges.probe(false,2,'replace')); }
}
