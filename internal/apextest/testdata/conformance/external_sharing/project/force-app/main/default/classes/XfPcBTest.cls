@IsTest private class XfPcBTest {
    @IsTest static void account() { XfKit.check('Partner Community User', 'Account'); }
    @IsTest static void contact() { XfKit.check('Partner Community User', 'Contact'); }
    @IsTest static void case() { XfKit.check('Partner Community User', 'Case'); }
    @IsTest static void opportunity() { XfKit.check('Partner Community User', 'Opportunity'); }
    @IsTest static void kin() { XfKit.kin('Partner Community User'); }
}
