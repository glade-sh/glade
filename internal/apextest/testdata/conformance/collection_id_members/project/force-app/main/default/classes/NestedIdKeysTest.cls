@IsTest
private class NestedIdKeysTest {
    @IsTest static void lists() { System.assert(false, 'got ' + NestedIdKeys.lists()); }
    @IsTest static void nested() { System.assert(false, 'got ' + NestedIdKeys.nested()); }
    @IsTest static void sets() { System.assert(false, 'got ' + NestedIdKeys.sets()); }
    @IsTest static void boxed() { System.assert(false, 'got ' + NestedIdKeys.boxed()); }
}
