@IsTest
private class Wc3RunAsTest {
    @IsTest static void runAsRunnerNLH() {
        String got;
        try {
            System.runAs(new User(Id = UserInfo.getUserId())) { got = Wc3Step.plainInsert('WorkCapacityLimit', 'NLH'); }
        } catch (Exception e) { got = 'EXC ' + e.getTypeName() + ': ' + e.getMessage().left(120); }
        System.assertEquals('inserted=3', got, 'OBS runAs');
    }
}
