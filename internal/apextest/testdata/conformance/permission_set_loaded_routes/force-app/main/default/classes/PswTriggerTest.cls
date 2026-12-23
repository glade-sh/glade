@IsTest private class PswTriggerTest {
    static Map<String, String> expected = new Map<String, String>{'triggerOrigin' => 'name=FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca|psg=ok'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    @IsTest static void triggerOrigin() {
        PswUtil.armed = true;
        update new User(Id = UserInfo.getUserId(), Title = 'PswTrig');
        check('triggerOrigin', PswUtil.trig);
    }
}
