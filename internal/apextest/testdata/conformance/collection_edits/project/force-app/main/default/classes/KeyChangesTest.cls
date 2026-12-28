@IsTest
private class KeyChangesTest {
    @IsTest static void byId() { System.assert(false, 'got ' + KeyChanges.byId()); }
    @IsTest static void byText() { System.assert(false, 'got ' + KeyChanges.byText()); }
    @IsTest static void byString() { System.assert(false, 'got ' + KeyChanges.byString()); }
    @IsTest static void byObject() { System.assert(false, 'got ' + KeyChanges.byObject()); }
}
