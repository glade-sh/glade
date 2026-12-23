@IsTest private class EmTest {
  @IsTest static void a() { Zed__c z = new Zed__c(); insert z; System.assertEquals('a', z.Name); System.assertNotEquals(null, z.Id, 'm'); }
}
