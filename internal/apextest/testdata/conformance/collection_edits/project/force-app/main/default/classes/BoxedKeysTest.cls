@IsTest
private class BoxedKeysTest {
    @IsTest static void converted() { System.assert(false, 'got ' + BoxedKeys.converted()); }
    @IsTest static void swapped() { System.assert(false, 'got ' + BoxedKeys.swapped()); }
}
