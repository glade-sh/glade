@IsTest
private class HfAssignTest {
    @IsTest static void targets() { System.assert(false, 'got ' + HfAssign.targets()); }
    @IsTest static void overloads() { System.assert(false, 'got ' + HfAssign.overloads()); }
}
