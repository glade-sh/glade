@IsTest private class XfLoginTest {
    @IsTest static void cc() { XfKit.check('Customer Community Login User', 'XfWU__c'); }
    @IsTest static void ccp() { XfKit.check('Customer Community Plus Login User', 'XfWU__c'); }
    @IsTest static void pc() { XfKit.check('Partner Community Login User', 'XfWU__c'); }
    @IsTest static void hv() { XfKit.check('High Volume Customer Portal User', 'XfWU__c'); }
    @IsTest static void hvp() { XfKit.check('High Volume Customer Portal', 'XfWU__c'); }
    @IsTest static void apps() { XfKit.check('External Apps Login User', 'XfWU__c'); }
    @IsTest static void ident() { XfKit.check('External Identity User', 'XfWU__c'); }
    @IsTest static void gold() { XfKit.check('Gold Partner User', 'XfWU__c'); }
    @IsTest static void mgr() { XfKit.check('Customer Portal Manager Standard', 'XfWU__c'); }
}
