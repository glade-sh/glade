@IsTest
private class ParentPathsTest {
    @IsTest static void throughBase() { System.assert(false, 'got ' + ParentPaths.throughBase()); }
    @IsTest static void direct() { System.assert(false, 'got ' + ParentPaths.direct()); }
    @IsTest static void choices() { System.assert(false, 'got ' + PathCalls.choices()); }
}
