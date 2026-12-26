@IsTest private class XfGuBTest {
    @IsTest static void account() { XfKit.check('Guest', 'Account'); }
    @IsTest static void contact() { XfKit.check('Guest', 'Contact'); }
    @IsTest static void kin() { XfKit.kin('Guest'); }
}
