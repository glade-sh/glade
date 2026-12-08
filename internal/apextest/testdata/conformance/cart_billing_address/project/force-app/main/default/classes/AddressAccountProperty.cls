@IsTest
private class AddressAccountProperty {
    @IsTest static void observe() {
        Account buyer = new Account(Name = 'Sample Buyer', BillingStreet = '12 Sample Lane', BillingCity = 'Sample City');
        insert buyer;
        Account loaded = [SELECT BillingAddress FROM Account WHERE Id = :buyer.Id];
        System.Address a = loaded.BillingAddress;
        System.assertNotEquals(null, a);
        System.assertEquals('12 Sample Lane', a.Street);
    }
}
