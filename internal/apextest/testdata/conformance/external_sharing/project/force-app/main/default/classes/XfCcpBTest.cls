@IsTest private class XfCcpBTest {
    @IsTest static void account() { XfKit.check('Customer Community Plus User', 'Account'); }
    @IsTest static void contact() { XfKit.check('Customer Community Plus User', 'Contact'); }
    @IsTest static void case() { XfKit.check('Customer Community Plus User', 'Case'); }
    @IsTest static void opportunity() { XfKit.check('Customer Community Plus User', 'Opportunity'); }
    @IsTest static void kin() { XfKit.kin('Customer Community Plus User'); }
}
