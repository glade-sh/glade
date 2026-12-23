@IsTest private class PswEdge67Test {
    static Map<String, String> expected = new Map<String, String>{'triggerOrigin' => 'psg=ok|psa=INVALID_CROSS_REFERENCE_KEY::We can\'t save this assignment because th'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void triggerOrigin() { check('triggerOrigin', PswEdgeUtil.fire()); }
}
