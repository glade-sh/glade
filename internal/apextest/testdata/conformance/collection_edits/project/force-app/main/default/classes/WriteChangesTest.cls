@IsTest
private class WriteChangesTest {
    @IsTest static void direct() { System.assert(false, 'got ' + WriteChanges.changes(0)); }
    @IsTest static void fromList() { System.assert(false, 'got ' + WriteChanges.changes(1)); }
    @IsTest static void fromMap() { System.assert(false, 'got ' + WriteChanges.changes(2)); }
    @IsTest static void objects() { System.assert(false, 'got ' + WriteChanges.objects()); }
}
