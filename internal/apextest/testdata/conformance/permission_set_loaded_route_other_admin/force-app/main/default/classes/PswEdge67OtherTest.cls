@IsTest private class PswEdge67OtherTest {
    static Map<String, String> expected = new Map<String, String>{'otherUserRunAs' => 'psg=1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status|psa=1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsRevoked,IsActive'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void otherUserRunAs() {
        User u = PswEdgeUtil.admin('O');
        String out;
        System.runAs(u) { out = PswEdgeUtil.both('O'); }
        check('otherUserRunAs', out);
    }
}
