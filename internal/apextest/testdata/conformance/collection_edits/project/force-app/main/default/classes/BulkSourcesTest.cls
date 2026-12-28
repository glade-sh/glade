@IsTest
private class BulkSourcesTest {
    @IsTest static void checkNumbers() { System.assert(false, 'got ' + BulkSources.numbers()); }
    @IsTest static void checkOthers() { System.assert(false, 'got ' + BulkSources.others()); }
    @IsTest static void checkBadids() { System.assert(false, 'got ' + BulkSources.badIds()); }
    @IsTest static void checkReadnames() { System.assert(false, 'got ' + FailureNames.probe('read')); }
}
