@IsTest
private class NullMemberTest {
    @IsTest static void initial() { System.assert(false, 'got ' + NullMember.initial()); }
    @IsTest static void later() { System.assert(false, 'got ' + NullMember.later()); }
    @IsTest static void checkNull() { NullMember.checkNull(); }
}
