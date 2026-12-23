@IsTest private class TcrRunAsTest {
    @IsTest static void probe() {
        String value;
        System.runAs(new User(Id = UserInfo.getUserId())) { value = TcrHelper.obs(); }
        System.assertEquals('rly=2 other=1 two=1', value, 'OBS runAsSelf');
    }
}
