@IsTest private class XfGroupTest {
    @IsTest static void cc() { XfGroupKit.check('Customer Community User'); }
    @IsTest static void ccp() { XfGroupKit.check('Customer Community Plus User'); }
    @IsTest static void pc() { XfGroupKit.check('Partner Community User'); }
    @IsTest static void gu() { XfGroupKit.check('Guest'); }
    @IsTest static void site() { XfGroupKit.site(); }
    @IsTest static void ccpChildren() { XfGroupKit.children('Customer Community Plus User'); }
    @IsTest static void pcChildren() { XfGroupKit.children('Partner Community User'); }
}
