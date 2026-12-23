@IsTest
private class GpRunAsSelf {
    @IsTest static void probe() {
        String r; System.runAs(new User(Id = UserInfo.getUserId())) { r = GpMaker.make(2, true, false); } System.assertEquals('ok', r);
    }
}
