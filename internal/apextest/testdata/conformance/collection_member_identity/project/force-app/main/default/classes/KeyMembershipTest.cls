@IsTest
private class KeyMembershipTest {
    @IsTest static void liveKeys() { System.assert(false, 'got ' + KeyMembership.check(true)); }
    @IsTest static void ownKeys() { System.assert(false, 'got ' + KeyMembership.check(false)); }
    @IsTest static void together() { System.assert(false, 'got ' + KeyMembership.together()); }
}
