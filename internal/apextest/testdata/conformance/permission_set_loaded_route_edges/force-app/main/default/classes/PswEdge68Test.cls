@IsTest private class PswEdge68Test {
    static Map<String, String> expected = new Map<String, String>{'otherUserRunAs' => 'psg=ok|psa=1:INVALID_CROSS_REFERENCE_KEY:', 'triggerOrigin' => 'psg=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status:Operation failed due to fields being ina|psa=INVALID_CROSS_REFERENCE_KEY::We can\'t save this assignment because th'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void otherUserRunAs() {
        User u = PswEdgeUtil.admin('O');
        String out;
        System.runAs(u) { out = PswEdgeUtil.both('O'); }
        check('otherUserRunAs', out);
    }
    @IsTest static void triggerOrigin() { check('triggerOrigin', PswEdgeUtil.fire()); }
}
