@IsTest
private class PtrCustomFieldLow {
    @IsTest static void probe() {
        System.assertEquals('ok;Shipped', PtrBodies.customField());
    }
}
