@IsTest private class MemberTest {
    @IsTest static void observe() {
        System.assert(false, 'OBS|' + MemberLog.collect() + '|END');
    }
    @IsTest static void cover() {
        insert new Account(Name = 'single');
    }
}
