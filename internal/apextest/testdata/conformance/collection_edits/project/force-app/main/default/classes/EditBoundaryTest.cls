@IsTest
private class EditBoundaryTest {
    @IsTest static void checkKeys() { System.assert(false, 'got ' + EditBoundary.keys()); }
    @IsTest static void checkCopylist() { System.assert(false, 'got ' + EditBoundary.copyList()); }
    @IsTest static void checkCopymap() { System.assert(false, 'got ' + EditBoundary.copyMap()); }
    @IsTest static void checkSet() { System.assert(false, 'got ' + EditBoundary.fixed('set')); }
    @IsTest static void checkAddall() { System.assert(false, 'got ' + EditBoundary.fixed('addAll')); }
    @IsTest static void checkEmpty() { System.assert(false, 'got ' + EditBoundary.fixed('empty')); }
    @IsTest static void checkIndexed() { System.assert(false, 'got ' + EditBoundary.fixed('indexed')); }
    @IsTest static void checkSort() { System.assert(false, 'got ' + EditBoundary.fixed('sort')); }
    @IsTest static void checkBad() { System.assert(false, 'got ' + EditBoundary.fixed('bad')); }
}
