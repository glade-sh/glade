@IsTest private class PswEdge66Test {
    static Map<String, String> expected = new Map<String, String>{'sameUserRunAs' => 'psg=ok|psa=1:INVALID_CROSS_REFERENCE_KEY:', 'triggerOrigin' => 'psg=ok|psa=INVALID_CROSS_REFERENCE_KEY::We can\'t save this assignment because th'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void sameUserRunAs() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) { out = PswEdgeUtil.both('S'); }
        check('sameUserRunAs', out);
    }
    @IsTest static void triggerOrigin() { check('triggerOrigin', PswEdgeUtil.fire()); }
}
