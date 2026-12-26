@IsTest private class XfCcBTest {
    @IsTest static void account() { XfKit.check('Customer Community User', 'Account'); }
    @IsTest static void contact() { XfKit.check('Customer Community User', 'Contact'); }
    @IsTest static void case() { XfKit.check('Customer Community User', 'Case'); }
    @IsTest static void opportunity() { XfKit.check('Customer Community User', 'Opportunity'); }
    @IsTest static void kin() { XfKit.kin('Customer Community User'); }
}
