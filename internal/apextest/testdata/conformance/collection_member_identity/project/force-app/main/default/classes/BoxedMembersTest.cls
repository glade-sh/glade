@IsTest
private class BoxedMembersTest {
    @IsTest static void boxedPairs() { System.assert(false, 'got ' + BoxedMembers.boxedPairs()); }
    @IsTest static void typedMembers() { System.assert(false, 'got ' + BoxedMembers.typedMembers()); }
}
