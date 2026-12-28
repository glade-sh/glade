@IsTest
private class FailureNamesTest {
    @IsTest static void onRead() { System.assert(false, 'got ' + FailureNames.probe('read')); }
    @IsTest static void onCopy() { System.assert(false, 'got ' + FailureNames.probe('copy')); }
    @IsTest static void onClear() { System.assert(false, 'got ' + FailureNames.probe('clear')); }
    @IsTest static void onAdd() { System.assert(false, 'got ' + FailureNames.probe('add')); }
    @IsTest static void onRemove() { System.assert(false, 'got ' + FailureNames.probe('remove')); }
    @IsTest static void onSet() { System.assert(false, 'got ' + FailureNames.probe('set')); }
    @IsTest static void onTokens() { System.assert(false, 'got ' + FailureNames.probe('tokens')); }
}
