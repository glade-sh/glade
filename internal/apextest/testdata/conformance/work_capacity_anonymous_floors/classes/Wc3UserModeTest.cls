@IsTest
private class Wc3UserModeTest {
    @IsTest static void userModeNLH() {
        List<SObject> r = Wc3Step.rows('WorkCapacityLimit', 'NLH', Wc3Step.territories());
        String got;
        try { insert as user r; got = 'inserted'; } catch (Exception e) { got = 'EXC ' + e.getTypeName(); }
        System.assertEquals('inserted', got, 'OBS userMode');
    }
}
